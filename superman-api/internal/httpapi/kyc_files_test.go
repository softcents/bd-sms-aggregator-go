package httpapi

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSanitizeRelativeKycPath(t *testing.T) {
	valid := map[string]string{
		"ids/01M4MY2N8.jpg":                                   "ids/01M4MY2N8.jpg",
		"trade_licenses/01M7PS5EWF4QMCR0JK5MMTW6YP.jpeg":      "trade_licenses/01M7PS5EWF4QMCR0JK5MMTW6YP.jpeg",
		"/storage/trade_licenses/01M7PS5EWF4QMCR0JK5MMTW6YP.jpeg": "trade_licenses/01M7PS5EWF4QMCR0JK5MMTW6YP.jpeg",
		"storage/app/private/live_photos/live_abc.jpg":        "live_photos/live_abc.jpg",
		"storage\\app\\public\\ids\\front.png":                "ids/front.png",
	}
	for input, expected := range valid {
		got, ok := sanitizeRelativeKycPath(input)
		if !ok || got != expected {
			t.Errorf("sanitizeRelativeKycPath(%q) = (%q, %v), want (%q, true)", input, got, ok, expected)
		}
	}

	invalid := []string{
		"",
		"../secret.key",
		"ids/../../etc/passwd",
		"..\\..\\windows\\win.ini",
		"C:\\secret.jpg",
		"ids/foo\x00bar.jpg",
		"https://evil.example/a.jpg",
	}
	for _, input := range invalid {
		if got, ok := sanitizeRelativeKycPath(input); ok {
			t.Errorf("sanitizeRelativeKycPath(%q) should fail, got (%q, true)", input, got)
		}
	}
}

func TestResolveKycFileOnDiskAndContainment(t *testing.T) {
	base := t.TempDir()
	privateRoot := filepath.Join(base, "storage", "app", "private")
	publicRoot := filepath.Join(base, "storage", "app", "public")
	siblingMalicious := filepath.Join(base, "storage", "app", "private-malicious")

	for _, dir := range []string{
		filepath.Join(privateRoot, "ids"),
		filepath.Join(publicRoot, "trade_licenses"),
		siblingMalicious,
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	// Minimal valid PNG header bytes + IEND
	pngBytes := []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
		0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
	}
	pdfBytes := []byte("%PDF-1.4\n%test trade license\n")
	htmlBytes := []byte("<html><script>alert(1)</script></html>")

	nidPath := filepath.Join(privateRoot, "ids", "front.png")
	tlPath := filepath.Join(publicRoot, "trade_licenses", "license.pdf")
	evilHTMLPath := filepath.Join(privateRoot, "ids", "evil.jpg")
	maliciousPath := filepath.Join(siblingMalicious, "secret.png")

	_ = os.WriteFile(nidPath, pngBytes, 0o644)
	_ = os.WriteFile(tlPath, pdfBytes, 0o644)
	_ = os.WriteFile(evilHTMLPath, htmlBytes, 0o644)
	_ = os.WriteFile(maliciousPath, pngBytes, 0o644)

	roots := []string{privateRoot, publicRoot}

	// 1. Resolves NID PNG from private root
	resolved, ok := resolveKycFileOnDisk("ids/front.png", roots)
	if !ok {
		t.Fatalf("expected ids/front.png to resolve")
	}
	data, mimeType, err := readAndValidateKycFile(resolved, false)
	if err != nil || mimeType != "image/png" || !bytes.Equal(data, pngBytes) {
		t.Fatalf("unexpected PNG validation result: mime=%q err=%v", mimeType, err)
	}

	// 2. Resolves Trade License PDF from sibling public root
	resolvedTL, ok := resolveKycFileOnDisk("trade_licenses/license.pdf", roots)
	if !ok {
		t.Fatalf("expected trade_licenses/license.pdf to resolve from public root")
	}
	if _, _, err := readAndValidateKycFile(resolvedTL, false); err == nil {
		t.Fatalf("expected PDF to be rejected when allowPDF=false")
	}
	tlData, tlMime, err := readAndValidateKycFile(resolvedTL, true)
	if err != nil || tlMime != "application/pdf" || !bytes.Equal(tlData, pdfBytes) {
		t.Fatalf("expected PDF to be accepted when allowPDF=true: mime=%q err=%v", tlMime, err)
	}

	// 3. Rejects disguised HTML file (XSS prevention)
	resolvedEvil, ok := resolveKycFileOnDisk("ids/evil.jpg", roots)
	if !ok {
		t.Fatalf("expected file to exist on disk")
	}
	if _, _, err := readAndValidateKycFile(resolvedEvil, true); err == nil {
		t.Fatalf("expected disguised HTML file to be rejected by magic-byte validation")
	}

	// 4. Rejects partial-prefix sibling directory bypass (/private-malicious vs /private)
	if isPathWithinRoot(privateRoot, maliciousPath) {
		t.Fatalf("partial prefix bypass should be rejected")
	}

	// 5. Rejects traversal
	if _, ok := resolveKycFileOnDisk("../private-malicious/secret.png", roots); ok {
		t.Fatalf("traversal path must not resolve")
	}
}

func TestDecodeAllowedKycDataURIAndFilename(t *testing.T) {
	jpegHeader := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00, 0x01}
	uri := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(jpegHeader)

	data, mimeType, err := decodeAllowedKycDataURI(uri, false)
	if err != nil || mimeType != "image/jpeg" || !bytes.Equal(data, jpegHeader) {
		t.Fatalf("expected valid JPEG data URI, got mime=%q err=%v", mimeType, err)
	}

	xssURI := "data:text/html;base64," + base64.StdEncoding.EncodeToString([]byte("<script>alert(1)</script>"))
	if _, _, err := decodeAllowedKycDataURI(xssURI, true); err == nil {
		t.Fatalf("expected HTML data URI to be rejected")
	}

	safeName := buildSafeKycFilename(110, "trade_license_file", "../../bad\"name;rm.jpeg", "image/jpeg")
	if strings.ContainsAny(safeName, `/\";`) {
		t.Fatalf("unsafe filename characters leaked: %q", safeName)
	}
	if !strings.HasSuffix(safeName, ".jpeg") {
		t.Fatalf("expected sanitized filename to preserve extension, got %q", safeName)
	}
}
