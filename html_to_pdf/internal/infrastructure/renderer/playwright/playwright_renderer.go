package playwright

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/mxschmitt/playwright-go"
	"document-service/internal/core/metrics"
	"document-service/internal/modules/document/htmltopdf/domain"
)

type PlaywrightRenderer struct {
	pool               *BrowserPool
	allowedFontDomains []string
}

func NewPlaywrightRenderer(pool *BrowserPool, allowedFontDomains []string) *PlaywrightRenderer {
	if len(allowedFontDomains) == 0 {
		allowedFontDomains = []string{"fonts.googleapis.com", "fonts.gstatic.com"}
	}
	return &PlaywrightRenderer{
		pool:               pool,
		allowedFontDomains: allowedFontDomains,
	}
}

func (r *PlaywrightRenderer) Render(ctx context.Context, job *domain.PdfJob) ([]byte, error) {
	metrics.ActiveRenders.Inc()
	defer metrics.ActiveRenders.Dec()

	// Create isolated workspace
	tempDir, err := os.MkdirTemp("", "pdf-render-*")
	if err != nil {
		metrics.RenderErrors.WithLabelValues("workspace_create_error").Inc()
		return nil, fmt.Errorf("failed to create workspace: %w", err)
	}
	defer os.RemoveAll(tempDir)

	// Prepare files in workspace
	entryPoint, err := r.prepareWorkspace(tempDir, job)
	if err != nil {
		if strings.Contains(err.Error(), "zip bomb") || strings.Contains(err.Error(), "limit") {
			metrics.RenderErrors.WithLabelValues("zip_bomb_error").Inc()
		} else {
			metrics.RenderErrors.WithLabelValues("workspace_prep_error").Inc()
		}
		return nil, fmt.Errorf("failed to prepare workspace: %w", err)
	}

	// Get a browser from pool
	browser := r.pool.GetBrowser()

	// Create an isolated context
	browserCtx, err := browser.NewContext(playwright.BrowserNewContextOptions{
		BypassCSP: playwright.Bool(true),
	})
	if err != nil {
		metrics.RenderErrors.WithLabelValues("browser_context_error").Inc()
		return nil, fmt.Errorf("failed to create browser context: %w", err)
	}
	metrics.BrowserPoolActive.Inc()
	defer func() {
		metrics.BrowserPoolActive.Dec()
		browserCtx.Close()
	}()

	// Track asset size and counts
	type AssetTracker struct {
		mu         sync.Mutex
		totalBytes int64
		assetCount int
	}
	tracker := &AssetTracker{}

	// Apply SSRF and Asset limit network interception
	err = browserCtx.Route("**/*", func(route playwright.Route) {
		req := route.Request()
		u, err := url.Parse(req.URL())
		if err != nil {
			_ = route.Abort("failed")
			return
		}

		// Allow local file system access for the prepared workspace
		if u.Scheme == "file" {
			_ = route.Continue()
			return
		}

		// 1. SSRF Hardening: Allow only http and https
		if u.Scheme != "http" && u.Scheme != "https" {
			metrics.RenderErrors.WithLabelValues("ssrf_blocked_scheme").Inc()
			_ = route.Abort("blockedbyclient")
			return
		}

		// 2. Redirect Protection: Verify redirect chain length (max 5 redirects)
		redirectCount := 0
		for parent := req.RedirectedFrom(); parent != nil; parent = parent.RedirectedFrom() {
			redirectCount++
		}
		if redirectCount > 5 {
			metrics.RenderErrors.WithLabelValues("redirect_limit_exceeded").Inc()
			_ = route.Abort("blockedbyclient")
			return
		}

		// 3. Font Security: Limit external font loading to allowlisted sites
		host := u.Hostname()
		if req.ResourceType() == "font" {
			allowed := false
			for _, domain := range r.allowedFontDomains {
				if host == domain {
					allowed = true
					break
				}
			}
			if !allowed {
				metrics.RenderErrors.WithLabelValues("font_domain_blocked").Inc()
				_ = route.Abort("blockedbyclient")
				return
			}
		}

		// 4. SVG Security: Treat SVG as active content and block if external
		if strings.HasSuffix(strings.ToLower(u.Path), ".svg") {
			// External SVGs are entirely blocked to prevent script/XSS execution
			metrics.RenderErrors.WithLabelValues("svg_external_blocked").Inc()
			_ = route.Abort("blockedbyclient")
			return
		}

		// 5. Asset Count Limit (Max 20 external assets)
		tracker.mu.Lock()
		tracker.assetCount++
		if tracker.assetCount > 20 {
			tracker.mu.Unlock()
			metrics.RenderErrors.WithLabelValues("asset_count_limit_exceeded").Inc()
			_ = route.Abort("blockedbyclient")
			return
		}
		tracker.mu.Unlock()

		// 6. SSRF IP Verification (Re-resolves DNS on every request/redirect)
		ips, err := net.LookupIP(host)
		if err != nil {
			metrics.RenderErrors.WithLabelValues("dns_resolve_error").Inc()
			_ = route.Abort("name_not_resolved")
			return
		}

		for _, ip := range ips {
			// Block IPv4/IPv6 private ranges, localhost, and link-local ranges
			if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || isPrivateIP(ip) {
				metrics.RenderErrors.WithLabelValues("ssrf_blocked_ip").Inc()
				_ = route.Abort("accessdenied")
				return
			}
		}

		_ = route.Continue()
	})
	if err != nil {
		return nil, fmt.Errorf("failed to configure network routing: %w", err)
	}

	page, err := browserCtx.NewPage()
	if err != nil {
		return nil, fmt.Errorf("failed to create browser page: %w", err)
	}
	defer page.Close()

	// 7. Track response sizes (Max 10MB per asset, Max 50MB total download size)
	var cancelMutex sync.Mutex
	isCancelled := false
	page.On("response", func(res playwright.Response) {
		headers := res.Headers()
		if clStr, ok := headers["content-length"]; ok {
			if cl, err := strconv.ParseInt(clStr, 10, 64); err == nil {
				// Single asset limit (Max 10MB)
				if cl > 10*1024*1024 {
					metrics.RenderErrors.WithLabelValues("single_asset_size_limit_exceeded").Inc()
					cancelMutex.Lock()
					if !isCancelled {
						isCancelled = true
						_ = page.Close()
					}
					cancelMutex.Unlock()
					return
				}

				tracker.mu.Lock()
				tracker.totalBytes += cl
				// Total download size limit (Max 50MB)
				if tracker.totalBytes > 50*1024*1024 {
					metrics.RenderErrors.WithLabelValues("total_asset_size_limit_exceeded").Inc()
					cancelMutex.Lock()
					if !isCancelled {
						isCancelled = true
						_ = page.Close()
					}
					cancelMutex.Unlock()
				}
				tracker.mu.Unlock()
			}
		}
	})

	// Navigate to the file
	fileURL := "file:///" + filepath.ToSlash(entryPoint)
	_, err = page.Goto(fileURL, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateNetworkidle,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to navigate to workspace: %w", err)
	}

	// Prepare PDF options
	pdfOpts := playwright.PagePdfOptions{}
	if job.Options.Orientation != "" {
		pdfOpts.Landscape = playwright.Bool(job.Options.Orientation == "landscape")
	}
	if job.Options.PrintBackground {
		pdfOpts.PrintBackground = playwright.Bool(true)
	}
	if job.Options.Scale > 0 {
		pdfOpts.Scale = playwright.Float(job.Options.Scale)
	}
	if job.Options.PageSize != "" {
		pdfOpts.Format = playwright.String(job.Options.PageSize)
	}
	if job.Options.MarginTop != "" || job.Options.MarginBottom != "" || job.Options.MarginLeft != "" || job.Options.MarginRight != "" {
		pdfOpts.Margin = &playwright.Margin{
			Top:    playwright.String(job.Options.MarginTop),
			Bottom: playwright.String(job.Options.MarginBottom),
			Left:   playwright.String(job.Options.MarginLeft),
			Right:  playwright.String(job.Options.MarginRight),
		}
	}
	if job.Options.HeaderTemplate != "" || job.Options.FooterTemplate != "" {
		pdfOpts.DisplayHeaderFooter = playwright.Bool(true)
		pdfOpts.HeaderTemplate = playwright.String(job.Options.HeaderTemplate)
		pdfOpts.FooterTemplate = playwright.String(job.Options.FooterTemplate)
	}

	pdfBytes, err := page.PDF(pdfOpts)
	if err != nil {
		metrics.RenderErrors.WithLabelValues("pdf_generation_error").Inc()
		return nil, fmt.Errorf("failed to generate PDF: %w", err)
	}

	return pdfBytes, nil
}

func (r *PlaywrightRenderer) prepareWorkspace(tempDir string, job *domain.PdfJob) (string, error) {
	switch job.SourceType {
	case domain.SourceHTMLString:
		entryPoint := filepath.Join(tempDir, "index.html")
		err := os.WriteFile(entryPoint, job.SourceContent, 0600)
		if err != nil {
			return "", err
		}
		return entryPoint, nil

	case domain.SourceHTMLFile:
		entryPoint := filepath.Join(tempDir, "index.html")
		err := os.WriteFile(entryPoint, job.SourceContent, 0600)
		if err != nil {
			return "", err
		}
		return entryPoint, nil

	case domain.SourceZIPProject:
		err := r.extractZipSafely(tempDir, job.SourceContent)
		if err != nil {
			return "", err
		}
		entryPoint := filepath.Join(tempDir, "index.html")
		if _, err := os.Stat(entryPoint); os.IsNotExist(err) {
			return "", fmt.Errorf("ZIP archive must contain index.html at root level")
		}
		return entryPoint, nil

	default:
		return "", fmt.Errorf("unsupported source type: %s", job.SourceType)
	}
}

func (r *PlaywrightRenderer) extractZipSafely(destDir string, zipContent []byte) error {
	reader, err := zip.NewReader(bytes.NewReader(zipContent), int64(len(zipContent)))
	if err != nil {
		return fmt.Errorf("invalid zip file: %w", err)
	}

	const maxUncompressedSize = 50 * 1024 * 1024 // 50MB Zip Bomb Protection
	var totalSize int64

	for _, file := range reader.File {
		totalSize += int64(file.UncompressedSize64)
		if totalSize > maxUncompressedSize {
			return fmt.Errorf("uncompressed zip size exceeds limit (50MB)")
		}

		path, err := sanitizePath(destDir, file.Name)
		if err != nil {
			return err
		}

		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(path, 0700); err != nil {
				return err
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}

		destFile, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
		if err != nil {
			return err
		}

		srcFile, err := file.Open()
		if err != nil {
			destFile.Close()
			return err
		}

		_, err = io.Copy(destFile, srcFile)
		srcFile.Close()
		destFile.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func sanitizePath(dest, target string) (string, error) {
	joined := filepath.Join(dest, target)
	if !strings.HasPrefix(joined, filepath.Clean(dest)+string(filepath.Separator)) && joined != filepath.Clean(dest) {
		return "", fmt.Errorf("illegal file path in zip: %s", target)
	}
	return joined, nil
}

func isPrivateIP(ip net.IP) bool {
	if ip.To4() != nil {
		privateBlocks := []string{
			"10.0.0.0/8",
			"172.16.0.0/12",
			"192.168.0.0/16",
		}
		for _, block := range privateBlocks {
			_, subnet, _ := net.ParseCIDR(block)
			if subnet.Contains(ip) {
				return true
			}
		}
	} else if ip.To16() != nil {
		_, subnet, _ := net.ParseCIDR("fc00::/7")
		if subnet.Contains(ip) {
			return true
		}
	}
	return false
}
