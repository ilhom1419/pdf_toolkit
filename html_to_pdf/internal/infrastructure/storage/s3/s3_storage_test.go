package s3

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestS3Storage(t *testing.T) {
	// Start a mock S3 server
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Mock PutObject / CreateBucket request
		if r.Method == http.MethodPut {
			w.Header().Set("ETag", `"mock-etag"`)
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer mockServer.Close()

	// Initialize S3Storage pointing to our mock server
	storage, err := NewS3Storage("test-bucket", "us-east-1", mockServer.URL, "", "accesskey", "secretkey", false)
	if err != nil {
		t.Fatalf("Failed to create S3 storage: %v", err)
	}

	// 1. Test Upload
	key, err := storage.Upload(context.Background(), "test.pdf", []byte("pdf-data"), "application/pdf")
	if err != nil {
		t.Fatalf("Failed to upload object: %v", err)
	}
	if key != "test.pdf" {
		t.Errorf("Expected key 'test.pdf', got '%s'", key)
	}

	// 2. Test Presigned URL
	url, err := storage.GetPresignedURL(context.Background(), "test.pdf", 1*time.Hour)
	if err != nil {
		t.Fatalf("Failed to get presigned URL: %v", err)
	}
	if !strings.Contains(url, "test-bucket") || !strings.Contains(url, "test.pdf") {
		t.Errorf("Generated URL '%s' does not look like a presigned S3 URL", url)
	}
}
