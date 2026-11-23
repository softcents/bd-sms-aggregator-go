package httpapi

import (
	"encoding/base64"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

const (
	maxNIDImageBytes       = 4 << 20 // 4 MB, matches Filament maxSize(4096)
	maxTradeLicenseBytes   = 5 << 20 // 5 MB, matches Filament maxSize(5120)
	maxLivePhotoBytes      = 5 << 20
	livePhotoDataURIPrefix = "data:image/"
)

var errFileTooLarge = fmt.Errorf("file is larger than the allowed size")

func (server *Server) storageRoot() string {
	candidates := []string{}
	if server.kycService != nil && server.kycService.StorageRoot() != "" {
		candidates = append(candidates, server.kycService.StorageRoot())
	}
	if root := os.Getenv("STORAGE_PATH"); root != "" {
		candidates = append(candidates, root)
	}
	if root := os.Getenv("KYC_STORAGE_PATH"); root != "" {
		candidates = append(candidates, root)
	}
	// Prefer shared workspace storage if sibling services exist
	if info, err := os.Stat("../superman-api"); err == nil && info.IsDir() {
		candidates = append(candidates, "../storage/app/private")
	}
	candidates = append(candidates, "./storage/app/private")

	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
		if err := os.MkdirAll(candidate, 0o750); err == nil {
			return candidate
		}
	}

	return "./storage/app/private"
}

// ensureKycDocumentBlobsTable creates the database table used to mirror uploaded
// KYC documents alongside disk storage so previews remain reliably available
// across services and working directories.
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

// persistKycDocumentBlob stores a database copy of a freshly uploaded KYC
// document so superman-api and sp-api can always preview and download it even
// when services run from separate directories or hosts sharing the database.
func (server *Server) persistKycDocumentBlob(userID int64, field, relPath string) {
	if server.db == nil || userID < 1 || strings.TrimSpace(relPath) == "" {
		return
	}
	switch field {
	case "front_nid", "back_nid", "live_photo", "trade_license_file":
	default:
		return
	}

	fullPath := filepath.Join(server.storageRoot(), filepath.FromSlash(relPath))
	data, err := os.ReadFile(fullPath)
	if err != nil || len(data) == 0 {
		return
	}

	mimeType := http.DetectContentType(data)
	if field == "trade_license_file" && len(data) >= 5 && string(data[:5]) == "%PDF-" {
		mimeType = "application/pdf"
	}
	encoded := base64.StdEncoding.EncodeToString(data)
	filename := filepath.Base(relPath)

	_, _ = server.db.Exec("DELETE FROM kyc_document_blobs WHERE user_id = ? AND field = ?", userID, field)
	_, _ = server.db.Exec(`
		INSERT INTO kyc_document_blobs (user_id, field, filename, mime_type, content_base64, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, NOW(), NOW())
	`, userID, field, filename, mimeType, encoded)
}

func imageExtensionFor(contentType string) (string, bool) {
	switch contentType {
	case "image/jpeg":
		return ".jpg", true
	case "image/png":
		return ".png", true
	case "image/webp":
		return ".webp", true
	case "image/gif":
		return ".gif", true
	case "image/bmp":
		return ".bmp", true
	}

	return "", false
}

// saveUploadedFile stores an uploaded image (or PDF for trade licences) on the
// private disk, mirroring Filament FileUpload with directory(...) + visibility('private').
// It returns the relative path stored in the users table.
func (server *Server) saveUploadedFile(header *multipart.FileHeader, dir string, maxBytes int64, allowPDF bool) (string, error) {
	if header == nil {
		return "", fmt.Errorf("file is required")
	}

	src, err := header.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	data, err := io.ReadAll(io.LimitReader(src, maxBytes+1))
	if err != nil {
		return "", err
	}
	if int64(len(data)) > maxBytes {
		return "", errFileTooLarge
	}

	contentType := http.DetectContentType(data)
	ext, ok := imageExtensionFor(contentType)
	if allowPDF && contentType == "application/pdf" {
		ext, ok = ".pdf", true
	}
	if !ok {
		if allowPDF {
			return "", fmt.Errorf("file must be a JPG, PNG, WEBP, GIF, BMP or PDF")
		}

		return "", fmt.Errorf("file must be a JPG, PNG, WEBP, GIF or BMP image")
	}

	name := uuid.NewString() + ext
	targetDir := filepath.Join(server.storageRoot(), dir)
	if err := os.MkdirAll(targetDir, 0o750); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(targetDir, name), data, 0o640); err != nil {
		return "", err
	}

	return dir + "/" + name, nil
}

// saveLivePhoto decodes the base64 data URL produced by the browser camera and
// stores it exactly like the old LivePhotoCapture component (live_photos/live_<uuid>.jpg).
func (server *Server) saveLivePhoto(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("live photo is required")
	}
	if !strings.HasPrefix(strings.ToLower(raw), livePhotoDataURIPrefix) {
		return "", fmt.Errorf("live photo must be captured with the device camera")
	}

	comma := strings.Index(raw, ",")
	if comma < 0 || !strings.Contains(strings.ToLower(raw[:comma]), ";base64") {
		return "", fmt.Errorf("live photo data is invalid")
	}

	data, err := base64.StdEncoding.DecodeString(raw[comma+1:])
	if err != nil {
		return "", fmt.Errorf("live photo data is invalid")
	}
	if len(data) == 0 {
		return "", fmt.Errorf("live photo is empty")
	}
	if len(data) > maxLivePhotoBytes {
		return "", errFileTooLarge
	}

	contentType := http.DetectContentType(data)
	ext, ok := imageExtensionFor(contentType)
	if !ok {
		return "", fmt.Errorf("live photo must be a JPG, PNG, WEBP, GIF or BMP image")
	}

	name := "live_" + uuid.NewString() + ext
	targetDir := filepath.Join(server.storageRoot(), "live_photos")
	if err := os.MkdirAll(targetDir, 0o750); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(targetDir, name), data, 0o640); err != nil {
		return "", err
	}

	return "live_photos/" + name, nil
}

// removeStoredFiles is used to roll back uploads when the database write fails.
func (server *Server) removeStoredFiles(paths ...string) {
	root := server.storageRoot()
	for _, rel := range paths {
		if rel == "" {
			continue
		}
		_ = os.Remove(filepath.Join(root, filepath.FromSlash(rel)))
	}
}
