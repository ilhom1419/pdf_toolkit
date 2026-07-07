package usecase

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"document-service/internal/modules/document/htmltopdf/domain"
)

type mockRepo struct {
	jobs map[string]*domain.PdfJob
}

func (m *mockRepo) Create(ctx context.Context, job *domain.PdfJob) error {
	m.jobs[job.ID] = job
	return nil
}

func (m *mockRepo) GetByID(ctx context.Context, id string) (*domain.PdfJob, error) {
	return m.jobs[id], nil
}

func (m *mockRepo) Update(ctx context.Context, job *domain.PdfJob) error {
	m.jobs[job.ID] = job
	return nil
}

func (m *mockRepo) GetActiveJobsCount(ctx context.Context, apiKey string) (int, error) {
	count := 0
	for _, j := range m.jobs {
		if j.APIKey == apiKey && j.Status == domain.StatusProcessing {
			count++
		}
	}
	return count, nil
}

func (m *mockRepo) GetQueuedJobsCount(ctx context.Context, apiKey string) (int, error) {
	count := 0
	for _, j := range m.jobs {
		if j.APIKey == apiKey && j.Status == domain.StatusPending {
			count++
		}
	}
	return count, nil
}

type mockRenderer struct{}

func (m *mockRenderer) Render(ctx context.Context, job *domain.PdfJob) ([]byte, error) {
	return []byte("%PDF-1.4 test content"), nil
}

type mockStorage struct{}

func (m *mockStorage) Upload(ctx context.Context, key string, data []byte, contentType string) (string, error) {
	return "mocked-path/" + key, nil
}

func (m *mockStorage) GetPresignedURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	return "http://mocked-url.com/" + key, nil
}

type mockQueue struct{}

func (m *mockQueue) Enqueue(ctx context.Context, jobID string) error {
	return nil
}

func TestInitiateJobSync(t *testing.T) {
	repo := &mockRepo{jobs: make(map[string]*domain.PdfJob)}
	renderer := &mockRenderer{}
	storage := &mockStorage{}
	queue := &mockQueue{}

	uc := NewRenderHtmlToPdfUseCase(repo, renderer, storage, queue, 15)

	job := &domain.PdfJob{
		SourceType:    domain.SourceHTMLString,
		SourceContent: []byte("<h1>Hello World</h1>"),
		Options: domain.RenderOptions{
			PageSize: "A4",
		},
	}

	result, err := uc.InitiateJob(context.Background(), job, true)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if result.ID == "" {
		t.Error("Expected generated Job ID")
	}

	if result.Status != domain.StatusCompleted {
		t.Errorf("Expected status Completed, got %s", result.Status)
	}

	expectedURL := "http://mocked-url.com/pdfs/" + result.ID + ".pdf"
	if result.OutputURL != expectedURL {
		t.Errorf("Unexpected output URL: %s, expected %s", result.OutputURL, expectedURL)
	}
}

func TestInitiateJobAsync(t *testing.T) {
	repo := &mockRepo{jobs: make(map[string]*domain.PdfJob)}
	renderer := &mockRenderer{}
	storage := &mockStorage{}
	queue := &mockQueue{}

	uc := NewRenderHtmlToPdfUseCase(repo, renderer, storage, queue, 15)

	job := &domain.PdfJob{
		SourceType:    domain.SourceHTMLString,
		SourceContent: []byte("<h1>Hello World</h1>"),
	}

	result, err := uc.InitiateJob(context.Background(), job, false)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if result.Status != domain.StatusPending {
		t.Errorf("Expected status Pending for async execution, got %s", result.Status)
	}
}

func TestCheckConcurrentAndQueueLimits(t *testing.T) {
	repo := &mockRepo{jobs: make(map[string]*domain.PdfJob)}
	
	// Seed some active and queued jobs for apiKey "test-api-key"
	repo.jobs["job-1"] = &domain.PdfJob{ID: "job-1", APIKey: "test-api-key", Status: domain.StatusProcessing}
	repo.jobs["job-2"] = &domain.PdfJob{ID: "job-2", APIKey: "test-api-key", Status: domain.StatusPending}

	uc := NewRenderHtmlToPdfUseCase(repo, &mockRenderer{}, &mockStorage{}, &mockQueue{}, 15)

	// Under limit: max active 2, max queue 2. Active = 1, Queued = 1.
	err := uc.CheckConcurrentAndQueueLimits(context.Background(), "test-api-key", 2, 2)
	if err != nil {
		t.Errorf("Expected no limit violation, got error: %v", err)
	}

	// Active limit violation: active 1, max active 1
	err = uc.CheckConcurrentAndQueueLimits(context.Background(), "test-api-key", 1, 2)
	if err == nil {
		t.Error("Expected concurrent limit violation error, got nil")
	}

	// Queue limit violation: queued 1, max queue 1
	err = uc.CheckConcurrentAndQueueLimits(context.Background(), "test-api-key", 2, 1)
	if err == nil {
		t.Error("Expected queue size limit violation error, got nil")
	}
}

type badRenderer struct{}

func (m *badRenderer) Render(ctx context.Context, job *domain.PdfJob) ([]byte, error) {
	return []byte("NOT-A-PDF content"), nil // Missing %PDF bytes
}

func TestPDFValidation(t *testing.T) {
	repo := &mockRepo{jobs: make(map[string]*domain.PdfJob)}
	renderer := &badRenderer{}
	storage := &mockStorage{}
	queue := &mockQueue{}

	uc := NewRenderHtmlToPdfUseCase(repo, renderer, storage, queue, 15)

	job := &domain.PdfJob{
		SourceType:    domain.SourceHTMLString,
		SourceContent: []byte("<h1>Testing invalid magic bytes</h1>"),
	}

	_, err := uc.InitiateJob(context.Background(), job, true)
	if err == nil {
		t.Error("Expected error due to invalid PDF magic bytes, got nil")
	}

	// Verify that the job was saved with failed status in repository
	for _, j := range repo.jobs {
		if j.Status != domain.StatusFailed {
			t.Errorf("Expected job status failed, got %s", j.Status)
		}
		if !strings.Contains(j.ErrorMessage, "magic bytes") {
			t.Errorf("Expected magic bytes in error message, got: %s", j.ErrorMessage)
		}
	}
}

func TestSendWebhookSuccess(t *testing.T) {
	repo := &mockRepo{jobs: make(map[string]*domain.PdfJob)}
	renderer := &mockRenderer{}
	storage := &mockStorage{}
	queue := &mockQueue{}

	uc := NewRenderHtmlToPdfUseCase(repo, renderer, storage, queue, 15)

	received := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received = true
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	job := &domain.PdfJob{
		ID:         "job-webhook-1",
		Status:     domain.StatusCompleted,
		OutputURL:  "http://download-link.com",
		WebhookURL: server.URL,
	}

	uc.sendWebhook(job)

	if !received {
		t.Error("Expected webhook to be received by test server")
	}
}

func TestSendWebhookRetry(t *testing.T) {
	repo := &mockRepo{jobs: make(map[string]*domain.PdfJob)}
	renderer := &mockRenderer{}
	storage := &mockStorage{}
	queue := &mockQueue{}

	uc := NewRenderHtmlToPdfUseCase(repo, renderer, storage, queue, 15)

	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		w.WriteHeader(http.StatusInternalServerError) // force retry
	}))
	defer server.Close()

	job := &domain.PdfJob{
		ID:         "job-webhook-2",
		Status:     domain.StatusCompleted,
		OutputURL:  "http://download-link.com",
		WebhookURL: server.URL,
	}

	uc.sendWebhook(job)

	// Since we retry 3 times, attempts should be exactly 3
	if attempts != 3 {
		t.Errorf("Expected 3 webhook attempts, got %d", attempts)
	}
}
