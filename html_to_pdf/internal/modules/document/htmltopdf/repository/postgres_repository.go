package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"document-service/internal/modules/document/htmltopdf/domain"
)

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) AutoMigrate(ctx context.Context) error {
	queryJobs := `
	CREATE TABLE IF NOT EXISTS pdf_jobs (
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
	_, err := r.db.Exec(ctx, queryJobs)
	if err != nil {
		return fmt.Errorf("failed to auto migrate pdf_jobs table: %w", err)
	}

	// Add api_key column if it is an existing DB migration step
	_, _ = r.db.Exec(ctx, "ALTER TABLE pdf_jobs ADD COLUMN IF NOT EXISTS api_key VARCHAR(255) NOT NULL DEFAULT '';")

	// Add webhook_url column if it is an existing DB migration step
	_, _ = r.db.Exec(ctx, "ALTER TABLE pdf_jobs ADD COLUMN IF NOT EXISTS webhook_url VARCHAR(1000) DEFAULT '';")

	queryKeys := `
	CREATE TABLE IF NOT EXISTS api_keys (
		id VARCHAR(36) PRIMARY KEY,
		key_hash VARCHAR(64) NOT NULL UNIQUE,
		tier VARCHAR(20) NOT NULL,
		status VARCHAR(20) NOT NULL,
		expires_at TIMESTAMP NOT NULL,
		scopes TEXT NOT NULL,
		last_used_at TIMESTAMP
	);`
	_, err = r.db.Exec(ctx, queryKeys)
	if err != nil {
		return fmt.Errorf("failed to auto migrate api_keys table: %w", err)
	}

	// Add name column to api_keys if it doesn't exist
	_, _ = r.db.Exec(ctx, "ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS name VARCHAR(255) NOT NULL DEFAULT '';")

	seedQuery := `
	INSERT INTO api_keys (id, name, key_hash, tier, status, expires_at, scopes)
	VALUES 
		('free-id', 'Free Client', 'ea39d5800282edc408ac2d51b38c669e22230cf45d3f8f5ad4e8c81e26b5babd', 'free', 'active', '2030-01-01 00:00:00', 'render'),
		('pro-id', 'Pro Client', 'c31ab6f47fba3609c45ed848b4ff42e243bae660439214c623cff43bd991f0b6', 'pro', 'active', '2030-01-01 00:00:00', 'render'),
		('ent-id', 'Enterprise Client', '51e768cb3ea6cedd21bafd5596b06ff383b3f993a2837c99ae9dff366a697f16', 'enterprise', 'active', '2030-01-01 00:00:00', 'render')
	ON CONFLICT (key_hash) DO NOTHING;`
	_, _ = r.db.Exec(ctx, seedQuery)

	return nil
}

func (r *PostgresRepository) Create(ctx context.Context, job *domain.PdfJob) error {
	query := `
	INSERT INTO pdf_jobs (
		id, api_key, status, source_type, source_content,
		page_size, orientation, margin_top, margin_bottom, margin_left, margin_right,
		print_background, scale, header_template, footer_template,
		output_url, error_message, webhook_url, created_at, updated_at
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20);`

	_, err := r.db.Exec(ctx, query,
		job.ID, job.APIKey, job.Status, job.SourceType, job.SourceContent,
		job.Options.PageSize, job.Options.Orientation, job.Options.MarginTop, job.Options.MarginBottom, job.Options.MarginLeft, job.Options.MarginRight,
		job.Options.PrintBackground, job.Options.Scale, job.Options.HeaderTemplate, job.Options.FooterTemplate,
		job.OutputURL, job.ErrorMessage, job.WebhookURL, job.CreatedAt, job.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert pdf job: %w", err)
	}
	return nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id string) (*domain.PdfJob, error) {
	query := `
	SELECT 
		id, api_key, status, source_type, source_content,
		page_size, orientation, margin_top, margin_bottom, margin_left, margin_right,
		print_background, scale, header_template, footer_template,
		output_url, error_message, webhook_url, created_at, updated_at
	FROM pdf_jobs WHERE id = $1;`

	var job domain.PdfJob
	err := r.db.QueryRow(ctx, query, id).Scan(
		&job.ID, &job.APIKey, &job.Status, &job.SourceType, &job.SourceContent,
		&job.Options.PageSize, &job.Options.Orientation, &job.Options.MarginTop, &job.Options.MarginBottom, &job.Options.MarginLeft, &job.Options.MarginRight,
		&job.Options.PrintBackground, &job.Options.Scale, &job.Options.HeaderTemplate, &job.Options.FooterTemplate,
		&job.OutputURL, &job.ErrorMessage, &job.WebhookURL, &job.CreatedAt, &job.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get pdf job by id: %w", err)
	}
	return &job, nil
}

func (r *PostgresRepository) Update(ctx context.Context, job *domain.PdfJob) error {
	job.UpdatedAt = time.Now()
	query := `
	UPDATE pdf_jobs SET 
		status = $2,
		output_url = $3,
		error_message = $4,
		updated_at = $5
	WHERE id = $1;`

	_, err := r.db.Exec(ctx, query, job.ID, job.Status, job.OutputURL, job.ErrorMessage, job.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to update pdf job: %w", err)
	}
	return nil
}

func (r *PostgresRepository) GetActiveJobsCount(ctx context.Context, apiKey string) (int, error) {
	var count int
	query := "SELECT COUNT(*) FROM pdf_jobs WHERE api_key = $1 AND status = 'processing';"
	err := r.db.QueryRow(ctx, query, apiKey).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count active jobs: %w", err)
	}
	return count, nil
}

func (r *PostgresRepository) GetQueuedJobsCount(ctx context.Context, apiKey string) (int, error) {
	var count int
	query := "SELECT COUNT(*) FROM pdf_jobs WHERE api_key = $1 AND status = 'pending';"
	err := r.db.QueryRow(ctx, query, apiKey).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count queued jobs: %w", err)
	}
	return count, nil
}

func (r *PostgresRepository) CreateKey(ctx context.Context, key *domain.ApiKey) error {
	query := `
	INSERT INTO api_keys (id, name, key_hash, tier, status, expires_at, scopes)
	VALUES ($1, $2, $3, $4, $5, $6, $7);`
	_, err := r.db.Exec(ctx, query, key.ID, key.Name, key.KeyHash, key.Tier, key.Status, key.ExpiresAt, key.Scopes)
	if err != nil {
		return fmt.Errorf("failed to create api key: %w", err)
	}
	return nil
}

func (r *PostgresRepository) ListKeys(ctx context.Context) ([]*domain.ApiKey, error) {
	query := `SELECT id, name, key_hash, tier, status, expires_at, scopes, last_used_at FROM api_keys ORDER BY expires_at DESC;`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list api keys: %w", err)
	}
	defer rows.Close()

	var keys []*domain.ApiKey
	for rows.Next() {
		var key domain.ApiKey
		err := rows.Scan(&key.ID, &key.Name, &key.KeyHash, &key.Tier, &key.Status, &key.ExpiresAt, &key.Scopes, &key.LastUsedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan api key: %w", err)
		}
		keys = append(keys, &key)
	}
	return keys, nil
}

func (r *PostgresRepository) UpdateKey(ctx context.Context, id string, tier string, status string, scopes string, expiresAt time.Time) error {
	query := `
	UPDATE api_keys SET
		tier = $2,
		status = $3,
		scopes = $4,
		expires_at = $5
	WHERE id = $1;`
	_, err := r.db.Exec(ctx, query, id, tier, status, scopes, expiresAt)
	if err != nil {
		return fmt.Errorf("failed to update api key: %w", err)
	}
	return nil
}

func (r *PostgresRepository) DeleteKey(ctx context.Context, id string) error {
	query := `DELETE FROM api_keys WHERE id = $1;`
	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete api key: %w", err)
	}
	return nil
}
