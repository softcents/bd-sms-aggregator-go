package httpapi

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
)

const maxKycDocumentBytes = 15 << 20 // 15 MB safety ceiling

var safeFilenameChars = regexp.MustCompile(`[^A-Za-z0-9._-]`)

// ensureKycDocumentBlobsTable creates the fallback DB storage table for newly
// uploaded KYC documents so files remain viewable across directories/services.
// DDL adapts to MySQL (LONGTEXT) vs PostgreSQL (TEXT).
func (server *Server) ensureKycDocumentBlobsTable() {
	if server.db == nil {
		return
	}
	blobColType := "LONGTEXT"
	if server.config.DBDriver == "pg_compat" {
		blobColType = "TEXT"
	}
	_, _ = server.db.Exec(fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS kyc_document_blobs (
			user_id BIGINT NOT NULL,
			field VARCHAR(50) NOT NULL,
			filename VARCHAR(255) NOT NULL DEFAULT '',
			mime_type VARCHAR(100) NOT NULL DEFAULT '',
			content_base64 %s NOT NULL,
			created_at TIMESTAMP NULL,
			updated_at TIMESTAMP NULL,
			PRIMARY KEY (user_id, field)
		)
	`, blobColType))
}

// streamCustomerKycFile serves private KYC verification documents (Front NID,
// Back NID, Live Selfie, Trade License) to authenticated Superman admins.
//
// Security notes:
// - Protected by Superman JWT authentication middleware (server.authenticate).
// - Field names are strictly allow-listed via hardcoded SQL queries.
// - Disk paths undergo traversal sanitization, symlink resolution, and strict
//   directory boundary verification before reading.
// - Magic-byte content sniffing restricts served MIME types to images + PDF
//   (never HTML/SVG/scripts).
// - TODO(security): Integrate external malware/AV scanning and PDF active-content
//   CDR stripping on upload when a dedicated scanning service is available.
func (server *Server) streamCustomerKycFile(context fiber.Ctx) error {
	id, err := strconv.ParseInt(context.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Customer not found."})
	}

	field := strings.TrimSpace(context.Params("field"))
	var query string
	var allowPDF bool
	switch field {
	case "front_nid":
		query = "SELECT front_nid FROM users WHERE id = ? AND deleted_at IS NULL"
	case "back_nid":
		query = "SELECT back_nid FROM users WHERE id = ? AND deleted_at IS NULL"
	case "live_photo":
		query = "SELECT live_photo FROM users WHERE id = ? AND deleted_at IS NULL"
	case "trade_license_file":
		query = "SELECT trade_license_file FROM users WHERE id = ? AND deleted_at IS NULL"
		allowPDF = true
	default:
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Document not found."})
	}

	var storedRef sql.NullString
	err = server.db.QueryRow(query, id).Scan(&storedRef)
	if err == sql.ErrNoRows {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Customer not found."})
	}
	if err != nil {
		return databaseError(context, err)
	}

	rawRef := strings.TrimSpace(storedRef.String)

	var fileData []byte
	var mimeType string
	var downloadName string

	// 1) Inline data URI stored directly in users.<field>
	if strings.HasPrefix(strings.ToLower(rawRef), "data:") {
		decoded, detectedMime, decErr := decodeAllowedKycDataURI(rawRef, allowPDF)
		if decErr == nil {
			fileData = decoded
			mimeType = detectedMime
			downloadName = buildSafeKycFilename(id, field, "", mimeType)
		}
	}

	// 2) File on disk under configured/fallback storage roots
	if len(fileData) == 0 && rawRef != "" && !strings.HasPrefix(strings.ToLower(rawRef), "data:") {
		if resolvedPath, ok := resolveKycFileOnDisk(rawRef, server.kycStorageRoots()); ok {
			data, detectedMime, readErr := readAndValidateKycFile(resolvedPath, allowPDF)
			if readErr == nil {
				fileData = data
				mimeType = detectedMime
				downloadName = buildSafeKycFilename(id, field, filepath.Base(resolvedPath), mimeType)
			}
		}
	}

	// 3) Fallback to database kyc_document_blobs table
	if len(fileData) == 0 {
		var blobFilename, blobMime, blobB64 string
		blobErr := server.db.QueryRow(
			"SELECT filename, mime_type, content_base64 FROM kyc_document_blobs WHERE user_id = ? AND field = ? LIMIT 1",
			id, field,
		).Scan(&blobFilename, &blobMime, &blobB64)
		if blobErr == nil && blobB64 != "" {
			if decoded, decErr := base64.StdEncoding.DecodeString(strings.TrimSpace(blobB64)); decErr == nil && len(decoded) > 0 && len(decoded) <= maxKycDocumentBytes {
				if detectedMime, ok := detectAllowedKycMime(decoded, allowPDF); ok {
					fileData = decoded
					mimeType = detectedMime
					downloadName = buildSafeKycFilename(id, field, blobFilename, mimeType)
				}
			}
		}
	}

	if len(fileData) == 0 {
		return context.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Document file not found."})
	}

	disposition := "inline"
	downloadQuery := strings.ToLower(strings.TrimSpace(context.Query("download")))
	if downloadQuery == "1" || downloadQuery == "true" {
		disposition = "attachment"
	}

	context.Set("Cache-Control", "private, no-store")
	context.Set("X-Content-Type-Options", "nosniff")
	context.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	context.Set("Content-Type", mimeType)
	context.Set("Content-Disposition", fmt.Sprintf(`%s; filename="%s"`, disposition, downloadName))

	return context.Status(http.StatusOK).Send(fileData)
}

func (server *Server) kycStorageRoots() []string {
	candidates := []string{}
	add := func(dir string) {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			return
		}
		candidates = append(candidates, dir)
	}

	if server.config.StoragePath != "" {
		add(server.config.StoragePath)
		cleanCfg := filepath.Clean(server.config.StoragePath)
		base := strings.ToLower(filepath.Base(cleanCfg))
		parent := filepath.Dir(cleanCfg)
		if base == "private" {
			add(filepath.Join(parent, "public"))
			add(parent)
			add(filepath.Dir(parent))
		} else if base == "public" {
			add(filepath.Join(parent, "private"))
			add(parent)
		}
	}
	if envPath := os.Getenv("STORAGE_PATH"); envPath != "" {
		add(envPath)
	}
	if envPath := os.Getenv("KYC_STORAGE_PATH"); envPath != "" {
		add(envPath)
	}

	relDirs := []string{
		"./storage/app/private",
		"./storage/app/public",
		"./storage",
		"../storage/app/private",
		"../storage/app/public",
		"../storage",
		"../customer-api/storage/app/private",
		"../customer-api/storage/app/public",
		"../public/storage",
	}
	for _, rel := range relDirs {
		add(rel)
	}

	if exePath, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exePath)
		for _, sub := range []string{
			filepath.Join("storage", "app", "private"),
			filepath.Join("storage", "app", "public"),
			"storage",
			filepath.Join("..", "storage", "app", "private"),
			filepath.Join("..", "storage", "app", "public"),
			filepath.Join("..", "customer-api", "storage", "app", "private"),
			filepath.Join("..", "customer-api", "storage", "app", "public"),
		} {
			add(filepath.Join(exeDir, sub))
		}
	}

	seen := map[string]bool{}
	roots := make([]string, 0, len(candidates))
	for _, dir := range candidates {
		abs, err := filepath.Abs(dir)
		if err != nil {
			continue
		}
		abs = filepath.Clean(abs)
		key := abs
		if runtime.GOOS == "windows" {
			key = strings.ToLower(abs)
		}
		if seen[key] {
			continue
		}
		if info, err := os.Stat(abs); err == nil && info.IsDir() {
			seen[key] = true
			roots = append(roots, abs)
		}
	}
	return roots
}

func sanitizeRelativeKycPath(raw string) (string, bool) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return "", false
	}
	if strings.ContainsRune(cleaned, '\x00') {
		return "", false
	}
	if strings.HasPrefix(strings.ToLower(cleaned), "http://") || strings.HasPrefix(strings.ToLower(cleaned), "https://") {
		return "", false
	}

	cleaned = strings.ReplaceAll(cleaned, "\\", "/")
	for _, prefix := range []string{
		"/storage/app/private/",
		"storage/app/private/",
		"/storage/app/public/",
		"storage/app/public/",
		"/app/private/",
		"app/private/",
		"/app/public/",
		"app/public/",
		"/storage/",
		"storage/",
		"/public/",
		"public/",
	} {
		if strings.HasPrefix(cleaned, prefix) {
			cleaned = strings.TrimPrefix(cleaned, prefix)
			break
		}
	}
	cleaned = strings.TrimLeft(cleaned, "/")
	if cleaned == "" || strings.Contains(cleaned, ":") {
		return "", false
	}

	parts := strings.Split(cleaned, "/")
	safeParts := make([]string, 0, len(parts))
	for _, part := range parts {
		if part == "" || part == "." {
			continue
		}
		if part == ".." {
			return "", false
		}
		safeParts = append(safeParts, part)
	}
	if len(safeParts) == 0 {
		return "", false
	}

	return strings.Join(safeParts, "/"), true
}

func isPathWithinRoot(root, target string) bool {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return false
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return false
	}
	if evalRoot, err := filepath.EvalSymlinks(absRoot); err == nil {
		absRoot = evalRoot
	}
	if evalTarget, err := filepath.EvalSymlinks(absTarget); err == nil {
		absTarget = evalTarget
	}

	absRoot = filepath.Clean(absRoot)
	absTarget = filepath.Clean(absTarget)

	rel, err := filepath.Rel(absRoot, absTarget)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
		return false
	}

	rootPrefix := absRoot
	if !strings.HasSuffix(rootPrefix, string(os.PathSeparator)) {
		rootPrefix += string(os.PathSeparator)
	}
	if runtime.GOOS == "windows" {
		return strings.HasPrefix(strings.ToLower(absTarget), strings.ToLower(rootPrefix))
	}
	return strings.HasPrefix(absTarget, rootPrefix)
}

func resolveKycFileOnDisk(rawRef string, roots []string) (string, bool) {
	relPath, ok := sanitizeRelativeKycPath(rawRef)
	if !ok {
		return "", false
	}

	for _, root := range roots {
		candidate := filepath.Join(root, filepath.FromSlash(relPath))
		if !isPathWithinRoot(root, candidate) {
			continue
		}
		info, err := os.Stat(candidate)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		// Re-verify containment after symlink evaluation on the existing file.
		evalPath, err := filepath.EvalSymlinks(candidate)
		if err != nil {
			continue
		}
		if !isPathWithinRoot(root, evalPath) {
			continue
		}
		return evalPath, true
	}

	return "", false
}

func readAndValidateKycFile(path string, allowPDF bool) ([]byte, string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, "", err
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, maxKycDocumentBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) == 0 || len(data) > maxKycDocumentBytes {
		return nil, "", fmt.Errorf("invalid document size")
	}

	mimeType, ok := detectAllowedKycMime(data, allowPDF)
	if !ok {
		return nil, "", fmt.Errorf("unsupported document content type")
	}

	return data, mimeType, nil
}

func decodeAllowedKycDataURI(raw string, allowPDF bool) ([]byte, string, error) {
	comma := strings.Index(raw, ",")
	if comma < 0 || !strings.Contains(strings.ToLower(raw[:comma]), ";base64") {
		return nil, "", fmt.Errorf("invalid data URI")
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(raw[comma+1:]))
	if err != nil || len(decoded) == 0 || len(decoded) > maxKycDocumentBytes {
		return nil, "", fmt.Errorf("invalid base64 payload")
	}
	mimeType, ok := detectAllowedKycMime(decoded, allowPDF)
	if !ok {
		return nil, "", fmt.Errorf("disallowed content type")
	}
	return decoded, mimeType, nil
}

func detectAllowedKycMime(data []byte, allowPDF bool) (string, bool) {
	if len(data) == 0 {
		return "", false
	}
	if allowPDF && bytes.HasPrefix(data, []byte("%PDF-")) {
		return "application/pdf", true
	}
	detected := http.DetectContentType(data)
	switch detected {
	case "image/jpeg", "image/png", "image/webp", "image/gif", "image/bmp":
		return detected, true
	case "application/pdf":
		if allowPDF {
			return "application/pdf", true
		}
	}
	return "", false
}

func extForKycMime(mimeType string) string {
	switch mimeType {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	case "image/bmp":
		return ".bmp"
	case "application/pdf":
		return ".pdf"
	default:
		return ".bin"
	}
}

func buildSafeKycFilename(userID int64, field, originalName, mimeType string) string {
	base := filepath.Base(strings.TrimSpace(originalName))
	if base == "." || base == "/" || base == `\` || base == "" {
		return fmt.Sprintf("customer-%d-%s%s", userID, field, extForKycMime(mimeType))
	}
	cleaned := safeFilenameChars.ReplaceAllString(base, "_")
	cleaned = strings.TrimLeft(cleaned, ".")
	if cleaned == "" {
		return fmt.Sprintf("customer-%d-%s%s", userID, field, extForKycMime(mimeType))
	}
	if filepath.Ext(cleaned) == "" {
		cleaned += extForKycMime(mimeType)
	}
	return cleaned
}
