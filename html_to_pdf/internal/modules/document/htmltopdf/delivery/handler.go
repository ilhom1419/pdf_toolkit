package delivery

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofiber/fiber/v2"
	"document-service/internal/core/errors"
	"document-service/internal/core/metrics"
	"document-service/internal/modules/document/htmltopdf/domain"
	"document-service/internal/modules/document/htmltopdf/usecase"
)

type HtmlToPdfHandler struct {
	useCase     *usecase.RenderHtmlToPdfUseCase
	maxHtmlSize int // in bytes
	maxZipSize  int // in bytes
}

func NewHtmlToPdfHandler(
	useCase *usecase.RenderHtmlToPdfUseCase,
	maxHtmlSizeMB int,
	maxZipSizeMB int,
) *HtmlToPdfHandler {
	return &HtmlToPdfHandler{
		useCase:     useCase,
		maxHtmlSize: maxHtmlSizeMB * 1024 * 1024,
		maxZipSize:  maxZipSizeMB * 1024 * 1024,
	}
}

func (h *HtmlToPdfHandler) RegisterRoutes(app *fiber.App, authMiddleware fiber.Handler) {
	app.Get("/metrics", metrics.FiberHandler())

	api := app.Group("/v1")
	api.Post("/pdf/html-to-pdf", authMiddleware, h.CreatePdf)
	api.Get("/jobs/:job_id", h.GetJobStatus)
}

type CreatePdfRequest struct {
	Html            string  `json:"html"`
	Css             string  `json:"css"`
	PageSize        string  `json:"page_size"`
	Orientation     string  `json:"orientation"`
	MarginTop       string  `json:"margin_top"`
	MarginBottom    string  `json:"margin_bottom"`
	MarginLeft      string  `json:"margin_left"`
	MarginRight     string  `json:"margin_right"`
	PrintBackground bool    `json:"print_background"`
	Scale           float64 `json:"scale"`
	HeaderTemplate  string  `json:"header_template"`
	FooterTemplate  string  `json:"footer_template"`
	WebhookURL      string  `json:"webhook_url"`
}

func (h *HtmlToPdfHandler) CreatePdf(c *fiber.Ctx) error {
	startTime := time.Now()
	isSync := true
	if strings.ToLower(c.Get("X-Execution-Mode")) == "async" {
		isSync = false
	}

	// Retrieve API key and limits injected by ApiKeyAuth middleware
	apiKey, okKey := c.Locals("api_key").(string)
	tier, okTier := c.Locals("tier").(TierLimit)

	if !okKey || !okTier {
		return errors.SendProblemDetails(c, fiber.StatusUnauthorized, "https://api.domain.com/errors/unauthorized", "Unauthorized", "Missing API key metadata.")
	}

	// Enforce concurrent jobs and queue limits
	errLimit := h.useCase.CheckConcurrentAndQueueLimits(c.UserContext(), apiKey, tier.MaxConcurrent, tier.MaxQueueSize)
	if errLimit != nil {
		maskedKey := apiKey
		if len(apiKey) > 8 {
			maskedKey = apiKey[:8] + "..."
		}
		slog.Info("Audit Log",
			"request_id", c.Locals("requestid"),
			"job_id", "",
			"api_key_id", maskedKey,
			"client_ip", c.IP(),
			"duration_ms", time.Since(startTime).Milliseconds(),
			"status", "limit_exceeded",
		)
		return errors.SendProblemDetails(c, fiber.StatusTooManyRequests, "https://api.domain.com/errors/limit-exceeded", "Limit Exceeded", errLimit.Error())
	}

	var sourceContent []byte
	var sourceType domain.SourceType
	var opts domain.RenderOptions
	var webhookURL string

	contentType := c.Get("Content-Type")
	if strings.HasPrefix(contentType, "application/json") {
		var req CreatePdfRequest
		if err := c.BodyParser(&req); err != nil {
			return errors.SendProblemDetails(c, fiber.StatusBadRequest, "https://api.domain.com/errors/invalid-json", "Bad Request", "Invalid JSON format")
		}

		if req.Html == "" {
			return errors.SendProblemDetails(c, fiber.StatusBadRequest, "https://api.domain.com/errors/missing-html", "Bad Request", "HTML string is required")
		}

		if len(req.Html) > h.maxHtmlSize {
			return errors.SendProblemDetails(c, fiber.StatusRequestEntityTooLarge, "https://api.domain.com/errors/payload-too-large", "Payload Too Large", "HTML content size exceeds limit")
		}

		htmlContent := req.Html
		if req.Css != "" {
			htmlContent = fmt.Sprintf("<style>%s</style>\n%s", req.Css, req.Html)
		}

		sourceContent = []byte(htmlContent)
		sourceType = domain.SourceHTMLString
		opts = domain.RenderOptions{
			PageSize:        req.PageSize,
			Orientation:     req.Orientation,
			MarginTop:       req.MarginTop,
			MarginBottom:    req.MarginBottom,
			MarginLeft:      req.MarginLeft,
			MarginRight:     req.MarginRight,
			PrintBackground: req.PrintBackground,
			Scale:           req.Scale,
			HeaderTemplate:  req.HeaderTemplate,
			FooterTemplate:  req.FooterTemplate,
		}
		webhookURL = req.WebhookURL
	} else if strings.HasPrefix(contentType, "multipart/form-data") {
		fileHeader, err := c.FormFile("file")
		if err != nil {
			return errors.SendProblemDetails(c, fiber.StatusBadRequest, "https://api.domain.com/errors/missing-file", "Bad Request", "Multipart form 'file' is required")
		}

		file, err := fileHeader.Open()
		if err != nil {
			return errors.SendProblemDetails(c, fiber.StatusInternalServerError, "https://api.domain.com/errors/internal-error", "Internal Error", "Failed to open file")
		}
		defer file.Close()

		sourceContent, err = io.ReadAll(file)
		if err != nil {
			return errors.SendProblemDetails(c, fiber.StatusInternalServerError, "https://api.domain.com/errors/internal-error", "Internal Error", "Failed to read file")
		}

		fileName := strings.ToLower(fileHeader.Filename)
		if strings.HasSuffix(fileName, ".zip") {
			sourceType = domain.SourceZIPProject
			if len(sourceContent) > h.maxZipSize {
				return errors.SendProblemDetails(c, fiber.StatusRequestEntityTooLarge, "https://api.domain.com/errors/payload-too-large", "Payload Too Large", "ZIP file size exceeds limit")
			}
			// Robust ZIP Validation: Attempt to open using Go standard library zip reader
			_, errZip := zip.NewReader(bytes.NewReader(sourceContent), int64(len(sourceContent)))
			if errZip != nil {
				return errors.SendProblemDetails(c, fiber.StatusBadRequest, "https://api.domain.com/errors/invalid-zip", "Bad Request", "Invalid ZIP file (decompression validation failed)")
			}
		} else if strings.HasSuffix(fileName, ".html") || strings.HasSuffix(fileName, ".htm") {
			sourceType = domain.SourceHTMLFile
			if len(sourceContent) > h.maxHtmlSize {
				return errors.SendProblemDetails(c, fiber.StatusRequestEntityTooLarge, "https://api.domain.com/errors/payload-too-large", "Payload Too Large", "HTML file size exceeds limit")
			}
			// HTML Encoding Validation (Verifies text encoding is valid UTF-8)
			if !utf8.Valid(sourceContent) {
				return errors.SendProblemDetails(c, fiber.StatusBadRequest, "https://api.domain.com/errors/invalid-encoding", "Bad Request", "Invalid HTML encoding (not a valid UTF-8 text file)")
			}
		} else {
			return errors.SendProblemDetails(c, fiber.StatusBadRequest, "https://api.domain.com/errors/unsupported-media", "Bad Request", "Unsupported file format. Only .html and .zip files are allowed.")
		}

		opts = domain.RenderOptions{
			PageSize:        c.FormValue("page_size", "A4"),
			Orientation:     c.FormValue("orientation", "portrait"),
			MarginTop:       c.FormValue("margin_top", ""),
			MarginBottom:    c.FormValue("margin_bottom", ""),
			MarginLeft:      c.FormValue("margin_left", ""),
			MarginRight:     c.FormValue("margin_right", ""),
			PrintBackground: c.FormValue("print_background") == "true",
			HeaderTemplate:  c.FormValue("header_template", ""),
			FooterTemplate:  c.FormValue("footer_template", ""),
		}
		if scaleStr := c.FormValue("scale"); scaleStr != "" {
			if scale, err := strconv.ParseFloat(scaleStr, 64); err == nil {
				opts.Scale = scale
			}
		}
		webhookURL = c.FormValue("webhook_url", "")
	} else {
		return errors.SendProblemDetails(c, fiber.StatusUnsupportedMediaType, "https://api.domain.com/errors/unsupported-media", "Unsupported Media Type", "Unsupported Content-Type")
	}

	if opts.PageSize == "" {
		opts.PageSize = "A4"
	}
	if opts.Orientation != "portrait" && opts.Orientation != "landscape" {
		opts.Orientation = "portrait"
	}
	if opts.Scale <= 0 {
		opts.Scale = 1.0
	}

	job := &domain.PdfJob{
		SourceType:    sourceType,
		SourceContent: sourceContent,
		Options:       opts,
		APIKey:        apiKey,
		WebhookURL:    webhookURL,
	}

	maskedKey := apiKey
	if len(apiKey) > 8 {
		maskedKey = apiKey[:8] + "..."
	}

	result, err := h.useCase.InitiateJob(c.UserContext(), job, isSync)
	if err != nil {
		slog.Info("Audit Log",
			"request_id", c.Locals("requestid"),
			"job_id", "",
			"api_key_id", maskedKey,
			"client_ip", c.IP(),
			"duration_ms", time.Since(startTime).Milliseconds(),
			"status", "failed",
		)
		return errors.SendProblemDetails(c, fiber.StatusInternalServerError, "https://api.domain.com/errors/internal-error", "Internal Error", err.Error())
	}

	slog.Info("Audit Log",
		"request_id", c.Locals("requestid"),
		"job_id", result.ID,
		"api_key_id", maskedKey,
		"client_ip", c.IP(),
		"duration_ms", time.Since(startTime).Milliseconds(),
		"status", result.Status,
	)

	if isSync {
		if result.Status == domain.StatusFailed {
			return errors.SendProblemDetails(c, fiber.StatusUnprocessableEntity, "https://api.domain.com/errors/unprocessable-entity", "Unprocessable Entity", result.ErrorMessage)
		}
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"status":       result.Status,
			"job_id":       result.ID,
			"download_url": result.OutputURL,
			"expires_in":   3600,
		})
	}

	statusURL := fmt.Sprintf("%s/v1/jobs/%s", c.BaseURL(), result.ID)
	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"status":     result.Status,
		"job_id":     result.ID,
		"status_url": statusURL,
	})
}

func (h *HtmlToPdfHandler) GetJobStatus(c *fiber.Ctx) error {
	jobID := c.Params("job_id")
	if jobID == "" {
		return errors.SendProblemDetails(c, fiber.StatusBadRequest, "https://api.domain.com/errors/missing-job-id", "Bad Request", "Job ID is required")
	}

	job, err := h.useCase.GetJobByID(c.UserContext(), jobID)
	if err != nil {
		return errors.SendProblemDetails(c, fiber.StatusNotFound, "https://api.domain.com/errors/job-not-found", "Not Found", "Job not found")
	}

	response := fiber.Map{
		"job_id": job.ID,
		"status": job.Status,
	}

	if job.Status == domain.StatusCompleted {
		response["download_url"] = job.OutputURL
		response["expires_in"] = 3600
	} else if job.Status == domain.StatusFailed {
		response["error"] = job.ErrorMessage
	}

	return c.JSON(response)
}
