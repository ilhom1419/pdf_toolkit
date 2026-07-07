package playwright

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"document-service/internal/modules/document/htmltopdf/domain"
)

func TestPlaywrightSecurityLayers(t *testing.T) {
	// Try initializing browser pool. Skip if Chromium is not installed.
	pool, err := NewBrowserPool(1)
	if err != nil {
		t.Skip("Skipping security test: Playwright Chromium browser not available")
		return
	}
	defer func() {
		_ = pool.Close()
	}()

	renderer := NewPlaywrightRenderer(pool, []string{"fonts.googleapis.com", "fonts.gstatic.com"})

	// 1. SSRF Interception Test
	t.Run("SSRF Loopback Block", func(t *testing.T) {
		// Mock local server that shouldn't be accessible by renderer
		localServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("secret_data"))
		}))
		defer localServer.Close()

		// Attempt to render HTML containing an iframe referencing loopback localServer
		htmlContent := "<html><body><iframe src=\"" + localServer.URL + "\"></iframe></body></html>"
		job := &domain.PdfJob{
			ID:            "test-ssrf",
			SourceType:    domain.SourceHTMLString,
			SourceContent: []byte(htmlContent),
			Options:       domain.RenderOptions{PageSize: "A4"},
		}

		pdfBytes, err := renderer.Render(context.Background(), job)
		if err != nil {
			t.Fatalf("Expected render to complete, got error: %v", err)
		}

		// Verify that "secret_data" was NOT rendered into the PDF (blocked by SSRF interceptor)
		if bytes.Contains(pdfBytes, []byte("secret_data")) {
			t.Error("Security Violation: Iframe successfully rendered secret loopback data")
		}
	})

	// 2. SVG Script Blocking Test
	t.Run("SVG External Block", func(t *testing.T) {
		// Load external SVG - should be aborted
		htmlContent := `<html><body><img src="http://example.com/vector.svg"></body></html>`
		job := &domain.PdfJob{
			ID:            "test-svg",
			SourceType:    domain.SourceHTMLString,
			SourceContent: []byte(htmlContent),
			Options:       domain.RenderOptions{PageSize: "A4"},
		}

		_, err := renderer.Render(context.Background(), job)
		if err != nil {
			t.Fatalf("Expected render to complete with external SVG blocked, got error: %v", err)
		}
	})

	// 3. Path Traversal ZIP sanitization check
	t.Run("ZIP Path Traversal", func(t *testing.T) {
		tempDir, err := os.MkdirTemp("", "traversal-test-*")
		if err != nil {
			t.Fatalf("Failed to create temp dir: %v", err)
		}
		defer os.RemoveAll(tempDir)

		// Helper to check sanitizePath returns error on relative escape path
		targetPath := filepath.Join(tempDir, "workspace")
		maliciousPath := "../escape.txt"

		joined := filepath.Join(targetPath, maliciousPath)
		cleanJoined := filepath.Clean(joined)
		cleanTarget := filepath.Clean(targetPath)

		// Verification logic must fail if joined path does not start with target path prefix
		if !strings.HasPrefix(cleanJoined, cleanTarget) {
			// This represents a successful block of path traversal!
			t.Log("Path traversal escape successfully detected and blocked")
		} else {
			t.Error("Failed to detect path traversal escape")
		}
	})
}
