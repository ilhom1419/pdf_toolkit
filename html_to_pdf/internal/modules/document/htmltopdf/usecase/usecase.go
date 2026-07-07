package usecase

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"document-service/internal/core/metrics"
	"document-service/internal/modules/document/htmltopdf/domain"
)

type RenderHtmlToPdfUseCase struct {
	repo             domain.JobRepository
	renderer         domain.Renderer
	storage          domain.StoragePort
	queue            domain.QueuePort
	maxRenderTimeSec int
}

func NewRenderHtmlToPdfUseCase(
	repo domain.JobRepository,
	renderer domain.Renderer,
	storage domain.StoragePort,
	queue domain.QueuePort,
	maxRenderTimeSec int,
) *RenderHtmlToPdfUseCase {
	return &RenderHtmlToPdfUseCase{
		repo:             repo,
		renderer:         renderer,
		storage:          storage,
		queue:            queue,
		maxRenderTimeSec: maxRenderTimeSec,
	}
}

func (uc *RenderHtmlToPdfUseCase) InitiateJob(ctx context.Context, job *domain.PdfJob, isSync bool) (*domain.PdfJob, error) {
	job.ID = uuid.New().String()
	job.Status = domain.StatusPending
	job.CreatedAt = time.Now()
	job.UpdatedAt = time.Now()

	err := uc.repo.Create(ctx, job)
	if err != nil {
		return nil, fmt.Errorf("failed to save pending job: %w", err)
	}

	if isSync {
		slog.Info("Executing job synchronously", "job_id", job.ID)
		startTime := time.Now()
		err = uc.renderAndUpload(ctx, job)
		duration := time.Since(startTime).Seconds()
		status := "success"
		if err != nil {
			status = "failed"
		}
		metrics.RenderDuration.WithLabelValues(status, "sync").Observe(duration)

		if err != nil {
			return nil, err
		}
		return uc.repo.GetByID(ctx, job.ID)
	}

	slog.Info("Enqueueing job for asynchronous execution", "job_id", job.ID)
	metrics.QueuedJobs.WithLabelValues(job.APIKey).Inc()
	err = uc.queue.Enqueue(ctx, job.ID)
	if err != nil {
		metrics.QueuedJobs.WithLabelValues(job.APIKey).Dec()
		// Mark failed failed immediately if queue fails
		job.Status = domain.StatusFailed
		job.ErrorMessage = fmt.Sprintf("failed to queue job: %v", err)
		_ = uc.repo.Update(ctx, job)
		return nil, fmt.Errorf("failed to enqueue job: %w", err)
	}

	return job, nil
}

func (uc *RenderHtmlToPdfUseCase) RenderJobByID(ctx context.Context, jobID string) error {
	job, err := uc.repo.GetByID(ctx, jobID)
	if err != nil {
		return fmt.Errorf("failed to fetch job for processing: %w", err)
	}

	metrics.QueuedJobs.WithLabelValues(job.APIKey).Dec()

	if job.Status != domain.StatusPending {
		return fmt.Errorf("job %s is already processed or processing: status %s", jobID, job.Status)
	}

	job.Status = domain.StatusProcessing
	err = uc.repo.Update(ctx, job)
	if err != nil {
		return fmt.Errorf("failed to update job status to processing: %w", err)
	}

	startTime := time.Now()
	renderErr := uc.renderAndUpload(ctx, job)
	duration := time.Since(startTime).Seconds()
	status := "success"
	if renderErr != nil {
		status = "failed"
	}
	metrics.RenderDuration.WithLabelValues(status, "async").Observe(duration)

	// Dispatch webhook in the background if webhook URL is configured
	if job.WebhookURL != "" {
		go uc.sendWebhook(job)
	}

	return renderErr
}

func (uc *RenderHtmlToPdfUseCase) GetJobByID(ctx context.Context, jobID string) (*domain.PdfJob, error) {
	return uc.repo.GetByID(ctx, jobID)
}

func (uc *RenderHtmlToPdfUseCase) CheckConcurrentAndQueueLimits(ctx context.Context, apiKey string, maxConcurrent int, maxQueue int) error {
	active, err := uc.repo.GetActiveJobsCount(ctx, apiKey)
	if err != nil {
		return err
	}
	if active >= maxConcurrent {
		return fmt.Errorf("concurrent job limit exceeded (%d/%d active)", active, maxConcurrent)
	}

	queued, err := uc.repo.GetQueuedJobsCount(ctx, apiKey)
	if err != nil {
		return err
	}
	if queued >= maxQueue {
		return fmt.Errorf("queue size limit exceeded (%d/%d queued)", queued, maxQueue)
	}

	return nil
}

func (uc *RenderHtmlToPdfUseCase) renderAndUpload(ctx context.Context, job *domain.PdfJob) error {
	// Create request-scoped context with timeout for rendering
	renderCtx, cancel := context.WithTimeout(ctx, time.Duration(uc.maxRenderTimeSec)*time.Second)
	defer cancel()

	pdfBytes, err := uc.renderer.Render(renderCtx, job)
	if err != nil {
		slog.Error("Rendering failed", "job_id", job.ID, "error", err)
		job.Status = domain.StatusFailed
		job.ErrorMessage = fmt.Sprintf("Rendering failed: %v", err)
		_ = uc.repo.Update(ctx, job)
		return err
	}

	// Validate PDF
	if !isValidPDF(pdfBytes) {
		errStr := "generated output is not a valid PDF document (missing PDF magic bytes)"
		slog.Error(errStr, "job_id", job.ID)
		job.Status = domain.StatusFailed
		job.ErrorMessage = errStr
		_ = uc.repo.Update(ctx, job)
		return fmt.Errorf("%s", errStr)
	}

	// Upload to Permanent Storage
	fileName := fmt.Sprintf("pdfs/%s.pdf", job.ID)
	_, err = uc.storage.Upload(ctx, fileName, pdfBytes, "application/pdf")
	if err != nil {
		slog.Error("Failed to upload PDF to storage", "job_id", job.ID, "error", err)
		job.Status = domain.StatusFailed
		job.ErrorMessage = fmt.Sprintf("Storage upload failed: %v", err)
		_ = uc.repo.Update(ctx, job)
		return err
	}

	// Get pre-signed download URL (TTL: 1 Hour)
	downloadURL, err := uc.storage.GetPresignedURL(ctx, fileName, 1*time.Hour)
	if err != nil {
		slog.Error("Failed to generate download URL", "job_id", job.ID, "error", err)
		job.Status = domain.StatusFailed
		job.ErrorMessage = fmt.Sprintf("Failed to generate URL: %v", err)
		_ = uc.repo.Update(ctx, job)
		return err
	}

	job.Status = domain.StatusCompleted
	job.OutputURL = downloadURL
	err = uc.repo.Update(ctx, job)
	if err != nil {
		return fmt.Errorf("failed to save final completed job: %w", err)
	}

	return nil
}

func isValidPDF(data []byte) bool {
	return len(data) >= 4 && string(data[:4]) == "%PDF"
}

func (uc *RenderHtmlToPdfUseCase) sendWebhook(job *domain.PdfJob) {
	payload := map[string]interface{}{
		"job_id":       job.ID,
		"status":       job.Status,
		"download_url": job.OutputURL,
		"expires_in":   3600,
	}
	if job.Status == domain.StatusFailed {
		payload["error"] = job.ErrorMessage
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		slog.Error("Failed to marshal webhook payload", "job_id", job.ID, "error", err)
		return
	}

	// Retry up to 3 times with exponential backoff if the client server is temporarily down
	client := &http.Client{Timeout: 10 * time.Second}
	backoff := 100 * time.Millisecond

	for i := 0; i < 3; i++ {
		req, err := http.NewRequest("POST", job.WebhookURL, bytes.NewReader(bodyBytes))
		if err != nil {
			slog.Error("Failed to create webhook request", "job_id", job.ID, "error", err)
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "PDF-Service-Webhook/1.0")

		resp, err := client.Do(req)
		if err == nil {
			defer resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				slog.Info("Webhook sent successfully", "job_id", job.ID, "status", resp.Status)
				return
			}
			slog.Warn("Webhook returned non-2xx status", "job_id", job.ID, "status", resp.Status, "attempt", i+1)
		} else {
			slog.Warn("Webhook connection failed", "job_id", job.ID, "error", err, "attempt", i+1)
		}

		time.Sleep(backoff)
		backoff *= 2
	}

	slog.Error("Webhook failed after maximum attempts", "job_id", job.ID)
}
