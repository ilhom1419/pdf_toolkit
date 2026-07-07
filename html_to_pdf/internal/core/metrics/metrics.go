package metrics

import (
	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/valyala/fasthttp/fasthttpadaptor"
)

var (
	RenderDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "pdf_render_duration_seconds",
		Help:    "Duration of HTML to PDF render jobs in seconds",
		Buckets: prometheus.DefBuckets,
	}, []string{"status", "mode"}) // status: success/failed, mode: sync/async

	ActiveRenders = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "pdf_active_renders",
		Help: "Number of PDF jobs currently rendering in Playwright",
	})

	QueuedJobs = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "pdf_queued_jobs",
		Help: "Number of PDF jobs currently pending in the queue",
	}, []string{"api_key_id"})

	BrowserPoolActive = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "pdf_browser_pool_active",
		Help: "Number of active chromium browser contexts currently allocated in browser pool",
	})

	RenderErrors = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "pdf_render_errors_total",
		Help: "Total number of PDF render errors",
	}, []string{"error_type"}) // e.g. ssrf, timeout, zip_bomb, invalid_pdf
)

func FiberHandler() fiber.Handler {
	promHandler := promhttp.Handler()
	return func(c *fiber.Ctx) error {
		fasthttpadaptor.NewFastHTTPHandler(promHandler)(c.Context())
		return nil
	}
}
