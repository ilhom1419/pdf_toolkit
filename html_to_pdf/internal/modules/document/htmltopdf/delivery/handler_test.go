package delivery

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"document-service/internal/core/errors"
	"document-service/internal/modules/document/htmltopdf/domain"
	"document-service/internal/modules/document/htmltopdf/usecase"
)

// Mock objects for usecase integration testing
type testRepo struct {
	jobs map[string]*domain.PdfJob
}

func (t *testRepo) Create(ctx context.Context, job *domain.PdfJob) error {
	t.jobs[job.ID] = job
	return nil
}

func (t *testRepo) GetByID(ctx context.Context, id string) (*domain.PdfJob, error) {
	return t.jobs[id], nil
}

func (t *testRepo) Update(ctx context.Context, job *domain.PdfJob) error {
	t.jobs[job.ID] = job
	return nil
}

func (t *testRepo) GetActiveJobsCount(ctx context.Context, apiKey string) (int, error) {
	return 0, nil
}

func (t *testRepo) GetQueuedJobsCount(ctx context.Context, apiKey string) (int, error) {
	return 0, nil
}

type testRenderer struct{}

func (t *testRenderer) Render(ctx context.Context, job *domain.PdfJob) ([]byte, error) {
	return []byte("%PDF-1.4 mock content"), nil
}

type testStorage struct{}

func (t *testStorage) Upload(ctx context.Context, key string, data []byte, contentType string) (string, error) {
	return "mocked/" + key, nil
}

func (t *testStorage) GetPresignedURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	return "http://localhost/mocked/" + key, nil
}

type testQueue struct{}

func (t *testQueue) Enqueue(ctx context.Context, jobID string) error {
	return nil
}

func TestHandlerIntegration(t *testing.T) {
	// 1. Try to connect to real local PostgreSQL & Redis for integration. If not available, skip gracefully.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	dbURL := "postgres://postgres:postgres@localhost:5432/document_db"
	dbPool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Skip("Skipping handler integration test: local PostgreSQL not running")
		return
	}
	defer dbPool.Close()

	if err := dbPool.Ping(ctx); err != nil {
		t.Skip("Skipping handler integration test: local PostgreSQL ping failed")
		return
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	defer redisClient.Close()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		t.Skip("Skipping handler integration test: local Redis ping failed")
		return
	}

	// Clean up and prepare schema
	_, _ = dbPool.Exec(ctx, "DROP TABLE IF EXISTS pdf_jobs; DROP TABLE IF EXISTS api_keys;")
	
	// Create tables & seed keys
	queryKeys := `
	CREATE TABLE api_keys (
		id VARCHAR(36) PRIMARY KEY,
		key_hash VARCHAR(64) NOT NULL UNIQUE,
		tier VARCHAR(20) NOT NULL,
		status VARCHAR(20) NOT NULL,
		expires_at TIMESTAMP NOT NULL,
		scopes TEXT NOT NULL,
		last_used_at TIMESTAMP
	);`
	_, err = dbPool.Exec(ctx, queryKeys)
	if err != nil {
		t.Fatalf("Failed to create api_keys table: %v", err)
	}

	queryJobs := `
	CREATE TABLE pdf_jobs (
		id VARCHAR(36) PRIMARY KEY,
		api_key VARCHAR(255) NOT NULL,
		status VARCHAR(20) NOT NULL,
		source_type VARCHAR(20) NOT NULL,
		source_content BYTEA,
		page_size VARCHAR(20),
		orientation VARCHAR(20),
		margin_top VARCHAR(20),
		margin_bottom VARCHAR(20),
		margin_left VARCHAR(20),
		margin_right VARCHAR(20),
		print_background BOOLEAN,
		scale DOUBLE PRECISION,
		header_template TEXT,
		footer_template TEXT,
		output_url TEXT,
		error_message TEXT,
		created_at TIMESTAMP NOT NULL,
		updated_at TIMESTAMP NOT NULL
	);`
	_, err = dbPool.Exec(ctx, queryJobs)
	if err != nil {
		t.Fatalf("Failed to create pdf_jobs table: %v", err)
	}

	// Seed key: "test-integration-key"
	// SHA-256 of "test-integration-key" is "b153b6fa0fbfcf4e723528b7e28a58b5fa21d9b3bcbc2d04423d2426815cf1b3"
	// Wait, let's hash it dynamically to ensure correct hex
	hasher := sha256.New()
	hasher.Write([]byte("test-integration-key"))
	hashedHex := hex.EncodeToString(hasher.Sum(nil))

	seedQuery := `
	INSERT INTO api_keys (id, key_hash, tier, status, expires_at, scopes)
	VALUES ('integration-id', $1, 'free', 'active', '2030-01-01 00:00:00', 'render');`
	_, err = dbPool.Exec(ctx, seedQuery, hashedHex)
	if err != nil {
		t.Fatalf("Failed to seed integration key: %v", err)
	}

	// 2. Initialize Fiber App and routes
	app := fiber.New()
	
	repo := &testRepo{jobs: make(map[string]*domain.PdfJob)} // using memory mocks inside handler for safety, but middleware hits DB
	useCase := usecase.NewRenderHtmlToPdfUseCase(repo, &testRenderer{}, &testStorage{}, &testQueue{}, 15)
	handler := NewHtmlToPdfHandler(useCase, 5, 50)

	authMiddleware := ApiKeyAuth(dbPool, redisClient, "test-rapidapi-secret")
	handler.RegisterRoutes(app, authMiddleware)

	// 3. Test Case 1: Missing API Key Header (RFC 7807)
	req1 := httptest.NewRequest(http.MethodPost, "/v1/pdf/html-to-pdf", bytes.NewReader([]byte(`{"html":"<h1>Test</h1>"}`)))
	req1.Header.Set("Content-Type", "application/json")
	resp1, err := app.Test(req1, 3000)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	if resp1.StatusCode != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", resp1.StatusCode)
	}
	var prob1 errors.ProblemDetails
	_ = json.NewDecoder(resp1.Body).Decode(&prob1)
	if prob1.Title != "Unauthorized" || !strings.Contains(prob1.Detail, "header is required") {
		t.Errorf("Unexpected RFC 7807 body: %+v", prob1)
	}

	// 4. Test Case 2: Invalid API Key (RFC 7807)
	req2 := httptest.NewRequest(http.MethodPost, "/v1/pdf/html-to-pdf", bytes.NewReader([]byte(`{"html":"<h1>Test</h1>"}`)))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("X-API-Key", "invalid-key-abc")
	resp2, err := app.Test(req2, 3000)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	if resp2.StatusCode != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", resp2.StatusCode)
	}

	// 5. Test Case 3: Successful Sync PDF Request (Standard Flow)
	req3 := httptest.NewRequest(http.MethodPost, "/v1/pdf/html-to-pdf", bytes.NewReader([]byte(`{"html":"<h1>Test</h1>"}`)))
	req3.Header.Set("Content-Type", "application/json")
	req3.Header.Set("X-API-Key", "test-integration-key")
	resp3, err := app.Test(req3, 3000)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	if resp3.StatusCode != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", resp3.StatusCode)
	}

	// 6. Test Case 4: Successful Sync PDF Request (RapidAPI Flow with valid secret)
	req4 := httptest.NewRequest(http.MethodPost, "/v1/pdf/html-to-pdf", bytes.NewReader([]byte(`{"html":"<h1>RapidAPI Test</h1>"}`)))
	req4.Header.Set("Content-Type", "application/json")
	req4.Header.Set("X-RapidAPI-Proxy-Secret", "test-rapidapi-secret")
	req4.Header.Set("X-RapidAPI-User", "rapidapi-customer-xyz")
	req4.Header.Set("X-RapidAPI-Subscription", "Pro-Subscription")
	resp4, err := app.Test(req4, 3000)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	if resp4.StatusCode != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", resp4.StatusCode)
	}

	// 7. Test Case 5: Rejected Request (RapidAPI Flow with invalid secret)
	req5 := httptest.NewRequest(http.MethodPost, "/v1/pdf/html-to-pdf", bytes.NewReader([]byte(`{"html":"<h1>RapidAPI Test</h1>"}`)))
	req5.Header.Set("Content-Type", "application/json")
	req5.Header.Set("X-RapidAPI-Proxy-Secret", "wrong-secret")
	resp5, err := app.Test(req5, 3000)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	if resp5.StatusCode != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", resp5.StatusCode)
	}
}
