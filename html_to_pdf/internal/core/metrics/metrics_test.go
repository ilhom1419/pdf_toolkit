package metrics

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestMetricsEndpoint(t *testing.T) {
	app := fiber.New()
	app.Get("/metrics", FiberHandler())

	// Increment a metric to verify it is present in output
	RenderErrors.WithLabelValues("test_error").Inc()

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	resp, err := app.Test(req, 1000)
	if err != nil {
		t.Fatalf("Failed to test metrics request: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status code 200, got %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Failed to read response body: %v", err)
	}

	bodyStr := string(body)
	if !strings.Contains(bodyStr, "pdf_render_errors_total") {
		t.Error("Expected metric 'pdf_render_errors_total' in output, but it was missing")
	}
	if !strings.Contains(bodyStr, `error_type="test_error"`) {
		t.Error("Expected labeled metric 'error_type=\"test_error\"' in output, but it was missing")
	}
}
