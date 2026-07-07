package domain

import (
	"context"
	"time"
)

type Renderer interface {
	Render(ctx context.Context, job *PdfJob) ([]byte, error)
}

type StoragePort interface {
	Upload(ctx context.Context, key string, data []byte, contentType string) (string, error)
	GetPresignedURL(ctx context.Context, key string, ttl time.Duration) (string, error)
}

type JobRepository interface {
	Create(ctx context.Context, job *PdfJob) error
	GetByID(ctx context.Context, id string) (*PdfJob, error)
	Update(ctx context.Context, job *PdfJob) error
	GetActiveJobsCount(ctx context.Context, apiKey string) (int, error)
	GetQueuedJobsCount(ctx context.Context, apiKey string) (int, error)
}

type QueuePort interface {
	Enqueue(ctx context.Context, jobID string) error
}

type ApiKeyRepository interface {
	CreateKey(ctx context.Context, key *ApiKey) error
	ListKeys(ctx context.Context) ([]*ApiKey, error)
	UpdateKey(ctx context.Context, id string, tier string, status string, scopes string, expiresAt time.Time) error
	DeleteKey(ctx context.Context, id string) error
}
