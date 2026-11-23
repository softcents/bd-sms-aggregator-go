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

const maxSPKycDocumentBytes = 15 << 20

var spSafeFilenameChars = regexp.MustCompile(`[^A-Za-z0-9._-]`)

// streamSPCustomerKycFile streams private KYC documents ONLY for customers
// owned by the authenticated SP reseller (sp_id = owner, created_by_sp = 1).
func (server *Server) streamSPCustomerKycFile(ctx fiber.Ctx) error {
	owner, _, _ := spActor(ctx)
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Customer not found."})
	}

	field := strings.TrimSpace(ctx.Params("field"))
	var query string
	var allowPDF bool
	switch field {
	case "front_nid":
		query = "SELECT front_nid FROM users WHERE id = ? AND sp_id = ? AND type = 'customer' AND created_by_sp = 1 AND deleted_at IS NULL"
	case "back_nid":
		query = "SELECT back_nid FROM users WHERE id = ? AND sp_id = ? AND type = 'customer' AND created_by_sp = 1 AND deleted_at IS NULL"
	case "live_photo":
		query = "SELECT live_photo FROM users WHERE id = ? AND sp_id = ? AND type = 'customer' AND created_by_sp = 1 AND deleted_at IS NULL"
	case "trade_license_file":
		query = "SELECT trade_license_file FROM users WHERE id = ? AND sp_id = ? AND type = 'customer' AND created_by_sp = 1 AND deleted_at IS NULL"
		allowPDF = true
	default:
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Document not found."})
	}

	var storedRef sql.NullString
	err = server.db.QueryRow(query, id, owner).Scan(&storedRef)
	if err == sql.ErrNoRows {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Customer not found."})
	}
	if err != nil {
		return databaseError(ctx, err)
	}

	rawRef := strings.TrimSpace(storedRef.String)
	var fileData []byte
	var mimeType string
	var downloadName string

	if strings.HasPrefix(strings.ToLower(rawRef), "data:") {
		if decoded, detectedMime, decErr := spDecodeAllowedKycDataURI(rawRef, allowPDF); decErr == nil {
			fileData = decoded
			mimeType = detectedMime
			downloadName = spBuildSafeKycFilename(id, field, "", mimeType)
		}
	}

	if len(fileData) == 0 && rawRef != "" && !strings.HasPrefix(strings.ToLower(rawRef), "data:") {
		if resolvedPath, ok := spResolveKycFileOnDisk(rawRef, server.spKycStorageRoots()); ok {
			if data, detectedMime, readErr := spReadAndValidateKycFile(resolvedPath, allowPDF); readErr == nil {
				fileData = data
				mimeType = detectedMime
				downloadName = spBuildSafeKycFilename(id, field, filepath.Base(resolvedPath), mimeType)
			}
		}
	}

	if len(fileData) == 0 {
		var blobFilename, blobMime, blobB64 string
		blobErr := server.db.QueryRow(
			"SELECT filename, mime_type, content_base64 FROM kyc_document_blobs WHERE user_id = ? AND field = ? LIMIT 1",
			id, field,
		).Scan(&blobFilename, &blobMime, &blobB64)
		if blobErr == nil && blobB64 != "" {
			if decoded, decErr := base64.StdEncoding.DecodeString(strings.TrimSpace(blobB64)); decErr == nil && len(decoded) > 0 && len(decoded) <= maxSPKycDocumentBytes {
				if detectedMime, ok := spDetectAllowedKycMime(decoded, allowPDF); ok {
					fileData = decoded
					mimeType = detectedMime
					downloadName = spBuildSafeKycFilename(id, field, blobFilename, mimeType)
				}
			}
		}
	}

	if len(fileData) == 0 {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{"message": "Document file not found."})
	}

	disposition := "inline"
	downloadQuery := strings.ToLower(strings.TrimSpace(ctx.Query("download")))
	if downloadQuery == "1" || downloadQuery == "true" {
		disposition = "attachment"
	}

	ctx.Set("Cache-Control", "private, no-store")
	ctx.Set("X-Content-Type-Options", "nosniff")
	ctx.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	ctx.Set("Content-Type", mimeType)
	ctx.Set("Content-Disposition", fmt.Sprintf(`%s; filename="%s"`, disposition, downloadName))

	return ctx.Status(http.StatusOK).Send(fileData)
}

func (server *Server) spKycStorageRoots() []string {
	candidates := []string{}
	add := func(dir string) {
		if dir = strings.TrimSpace(dir); dir != "" {
			candidates = append(candidates, dir)
		}
	}

	if server.config.StoragePath != "" {
		add(server.config.StoragePath)
		cleanCfg := filepath.Clean(server.config.StoragePath)
		parent := filepath.Dir(cleanCfg)
		if strings.ToLower(filepath.Base(cleanCfg)) == "private" {
			add(filepath.Join(parent, "public"))
			add(parent)
		}
	}
	add(os.Getenv("STORAGE_PATH"))
	add(os.Getenv("KYC_STORAGE_PATH"))
	for _, rel := range []string{
		"./storage/app/private",
		"./storage/app/public",
		"./storage",
		"../storage/app/private",
		"../storage/app/public",
		"../storage",
		"../customer-api/storage/app/private",
		"../customer-api/storage/app/public",
		"../public/storage",
	} {
		add(rel)
	}
	if exePath, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exePath)
		for _, sub := range []string{
			filepath.Join("storage", "app", "private"),
			filepath.Join("storage", "app", "public"),
			filepath.Join("..", "storage", "app", "private"),
			filepath.Join("..", "storage", "app", "public"),
			filepath.Join("..", "customer-api", "storage", "app", "private"),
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

func spSanitizeRelativeKycPath(raw string) (string, bool) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" || strings.ContainsRune(cleaned, '\x00') {
		return "", false
	}
	lower := strings.ToLower(cleaned)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		return "", false
	}
	cleaned = strings.ReplaceAll(cleaned, "\\", "/")
	for _, prefix := range []string{
		"/storage/app/private/", "storage/app/private/",
		"/storage/app/public/", "storage/app/public/",
		"/app/private/", "app/private/",
		"/app/public/", "app/public/",
		"/storage/", "storage/",
		"/public/", "public/",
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
	for _, p := range parts {
		if p == "" || p == "." {
			continue
		}
		if p == ".." {
			return "", false
		}
		safeParts = append(safeParts, p)
	}
	if len(safeParts) == 0 {
		return "", false
	}
	return strings.Join(safeParts, "/"), true
}

func spIsPathWithinRoot(root, target string) bool {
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

func spResolveKycFileOnDisk(rawRef string, roots []string) (string, bool) {
	relPath, ok := spSanitizeRelativeKycPath(rawRef)
	if !ok {
		return "", false
	}
	for _, root := range roots {
		candidate := filepath.Join(root, filepath.FromSlash(relPath))
		if !spIsPathWithinRoot(root, candidate) {
			continue
		}
		info, err := os.Stat(candidate)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		evalPath, err := filepath.EvalSymlinks(candidate)
		if err != nil || !spIsPathWithinRoot(root, evalPath) {
			continue
		}
		return evalPath, true
	}
	return "", false
}

func spReadAndValidateKycFile(path string, allowPDF bool) ([]byte, string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxSPKycDocumentBytes+1))
	if err != nil || len(data) == 0 || len(data) > maxSPKycDocumentBytes {
		return nil, "", fmt.Errorf("invalid file")
	}
	mimeType, ok := spDetectAllowedKycMime(data, allowPDF)
	if !ok {
		return nil, "", fmt.Errorf("disallowed type")
	}
	return data, mimeType, nil
}

func spDecodeAllowedKycDataURI(raw string, allowPDF bool) ([]byte, string, error) {
	comma := strings.Index(raw, ",")
	if comma < 0 || !strings.Contains(strings.ToLower(raw[:comma]), ";base64") {
		return nil, "", fmt.Errorf("invalid data URI")
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(raw[comma+1:]))
	if err != nil || len(decoded) == 0 || len(decoded) > maxSPKycDocumentBytes {
		return nil, "", fmt.Errorf("invalid base64")
	}
	mimeType, ok := spDetectAllowedKycMime(decoded, allowPDF)
	if !ok {
		return nil, "", fmt.Errorf("disallowed type")
	}
	return decoded, mimeType, nil
}

func spDetectAllowedKycMime(data []byte, allowPDF bool) (string, bool) {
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

func spBuildSafeKycFilename(userID int64, field, originalName, mimeType string) string {
	ext := ".bin"
	switch mimeType {
	case "image/jpeg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	case "image/webp":
		ext = ".webp"
	case "image/gif":
		ext = ".gif"
	case "image/bmp":
		ext = ".bmp"
	case "application/pdf":
		ext = ".pdf"
	}
	base := filepath.Base(strings.TrimSpace(originalName))
	if base == "." || base == "/" || base == `\` || base == "" {
		return fmt.Sprintf("customer-%d-%s%s", userID, field, ext)
	}
	cleaned := spSafeFilenameChars.ReplaceAllString(base, "_")
	cleaned = strings.TrimLeft(cleaned, ".")
	if cleaned == "" {
		return fmt.Sprintf("customer-%d-%s%s", userID, field, ext)
	}
	if filepath.Ext(cleaned) == "" {
		cleaned += ext
	}
	return cleaned
}
