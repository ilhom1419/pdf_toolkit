package delivery

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"document-service/internal/modules/document/htmltopdf/domain"
	"document-service/internal/modules/document/htmltopdf/repository"
	"document-service/internal/modules/document/htmltopdf/usecase"
)

func TestAdminHandlerIntegration(t *testing.T) {
	ctx := context.Background()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/document_db?sslmode=disable"
	}

	dbPool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Skip("Skipping admin integration test: local Postgres database ping failed")
		return
	}
	defer dbPool.Close()

	if err := dbPool.Ping(ctx); err != nil {
		t.Skip("Skipping admin integration test: local Postgres database ping failed")
		return
	}

	// Clean up database tables
	_, _ = dbPool.Exec(ctx, "DROP TABLE IF EXISTS pdf_jobs; DROP TABLE IF EXISTS api_keys;")

	// Initialize repo and run AutoMigrate (which creates api_keys table with name column!)
	repo := repository.NewPostgresRepository(dbPool)
	err = repo.AutoMigrate(ctx)
	if err != nil {
		t.Fatalf("Failed to run AutoMigrate: %v", err)
	}

	// Initialize usecase and handler
	adminSecret := "admin-secret-789"
	adminUseCase := usecase.NewAdminApiKeyUseCase(repo)
	adminHandler := NewAdminApiKeyHandler(adminUseCase)

	app := fiber.New()
	adminAuthMiddleware := AdminAuth(adminSecret)
	adminHandler.RegisterRoutes(app, adminAuthMiddleware)

	// 1. Test Unauthorized Access (missing header)
	req := httptest.NewRequest(http.MethodGet, "/admin/api-keys", nil)
	resp, err := app.Test(req, 2000)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, resp.StatusCode)
	}

	// 2. Test Unauthorized Access (invalid secret)
	req = httptest.NewRequest(http.MethodGet, "/admin/api-keys", nil)
	req.Header.Set("X-Admin-Secret", "wrong-secret")
	resp, err = app.Test(req, 2000)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, resp.StatusCode)
	}

	// 3. Test Create Key
	createReq := CreateKeyRequest{
		Name:          "Test Client",
		Tier:          "pro",
		Scopes:        "render",
		ExpiresInDays: 10,
	}
	bodyBytes, _ := json.Marshal(createReq)
	req = httptest.NewRequest(http.MethodPost, "/admin/api-keys", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Admin-Secret", adminSecret)
	resp, err = app.Test(req, 2000)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Expected status %d, got %d. Body: %s", http.StatusCreated, resp.StatusCode, string(body))
	}

	var createResp struct {
		ID        string    `json:"id"`
		Name      string    `json:"name"`
		Tier      string    `json:"tier"`
		Status    string    `json:"status"`
		ExpiresAt time.Time `json:"expires_at"`
		Scopes    string    `json:"scopes"`
		RawKey    string    `json:"api_key"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&createResp)

	if createResp.ID == "" {
		t.Error("Expected ID to be populated in create response")
	}
	if !strings.HasPrefix(createResp.RawKey, "key_live_") {
		t.Errorf("Expected RawKey to start with 'key_live_', got: %s", createResp.RawKey)
	}

	// Verify the key hash actually exists in database
	hasher := sha256.New()
	hasher.Write([]byte(createResp.RawKey))
	hashedHex := hex.EncodeToString(hasher.Sum(nil))

	var count int
	err = dbPool.QueryRow(ctx, "SELECT COUNT(*) FROM api_keys WHERE key_hash = $1", hashedHex).Scan(&count)
	if err != nil || count != 1 {
		t.Errorf("Expected key hash %s to exist in database, count: %d, err: %v", hashedHex, count, err)
	}

	// 4. Test List Keys
	req = httptest.NewRequest(http.MethodGet, "/admin/api-keys", nil)
	req.Header.Set("X-Admin-Secret", adminSecret)
	resp, err = app.Test(req, 2000)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var listResp []*domain.ApiKey
	_ = json.NewDecoder(resp.Body).Decode(&listResp)

	found := false
	for _, k := range listResp {
		if k.ID == createResp.ID {
			found = true
			if k.Name != "Test Client" {
				t.Errorf("Expected name 'Test Client', got: %s", k.Name)
			}
			break
		}
	}
	if !found {
		t.Errorf("Expected to find key ID %s in key list", createResp.ID)
	}

	// 5. Test Update Key (Revoke)
	updateReq := UpdateKeyRequest{
		Tier:   "enterprise",
		Status: "revoked",
	}
	bodyBytes, _ = json.Marshal(updateReq)
	req = httptest.NewRequest(http.MethodPatch, "/admin/api-keys/"+createResp.ID, bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Admin-Secret", adminSecret)
	resp, err = app.Test(req, 2000)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("Expected status %d, got %d", http.StatusNoContent, resp.StatusCode)
	}

	// Verify database was updated
	var updatedStatus string
	var updatedTier string
	err = dbPool.QueryRow(ctx, "SELECT status, tier FROM api_keys WHERE id = $1", createResp.ID).Scan(&updatedStatus, &updatedTier)
	if err != nil {
		t.Fatalf("Failed to query updated key: %v", err)
	}
	if updatedStatus != "revoked" || updatedTier != "enterprise" {
		t.Errorf("Expected status 'revoked' and tier 'enterprise', got status: %s, tier: %s", updatedStatus, updatedTier)
	}

	// 6. Test Delete Key
	req = httptest.NewRequest(http.MethodDelete, "/admin/api-keys/"+createResp.ID, nil)
	req.Header.Set("X-Admin-Secret", adminSecret)
	resp, err = app.Test(req, 2000)
	if err != nil {
		t.Fatalf("Failed to execute request: %v", err)
	}
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("Expected status %d, got %d", http.StatusNoContent, resp.StatusCode)
	}

	// Verify key no longer exists
	err = dbPool.QueryRow(ctx, "SELECT COUNT(*) FROM api_keys WHERE id = $1", createResp.ID).Scan(&count)
	if err != nil || count != 0 {
		t.Errorf("Expected key %s to be deleted, count: %d, err: %v", createResp.ID, count, err)
	}
}
