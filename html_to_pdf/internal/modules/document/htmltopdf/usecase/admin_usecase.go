package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
	"document-service/internal/modules/document/htmltopdf/domain"
)

type AdminApiKeyUseCase struct {
	repo domain.ApiKeyRepository
}

func NewAdminApiKeyUseCase(repo domain.ApiKeyRepository) *AdminApiKeyUseCase {
	return &AdminApiKeyUseCase{
		repo: repo,
	}
}

func (uc *AdminApiKeyUseCase) CreateKey(ctx context.Context, name string, tier string, scopes string, expiresDays int) (string, *domain.ApiKey, error) {
	// Generate plaintext api key: key_live_[uuid]
	rawKey := fmt.Sprintf("key_live_%s", uuid.New().String())

	// Hash the raw key using SHA-256
	hasher := sha256.New()
	hasher.Write([]byte(rawKey))
	keyHash := hex.EncodeToString(hasher.Sum(nil))

	id := uuid.New().String()
	expiresAt := time.Now().AddDate(0, 0, expiresDays)

	key := &domain.ApiKey{
		ID:        id,
		Name:      name,
		KeyHash:   keyHash,
		Tier:      tier,
		Status:    "active",
		ExpiresAt: expiresAt,
		Scopes:    scopes,
	}

	err := uc.repo.CreateKey(ctx, key)
	if err != nil {
		return "", nil, fmt.Errorf("failed to save api key: %w", err)
	}

	return rawKey, key, nil
}

func (uc *AdminApiKeyUseCase) ListKeys(ctx context.Context) ([]*domain.ApiKey, error) {
	return uc.repo.ListKeys(ctx)
}

func (uc *AdminApiKeyUseCase) UpdateKey(ctx context.Context, id string, tier string, status string, scopes string, expiresAt time.Time) error {
	return uc.repo.UpdateKey(ctx, id, tier, status, scopes, expiresAt)
}

func (uc *AdminApiKeyUseCase) DeleteKey(ctx context.Context, id string) error {
	return uc.repo.DeleteKey(ctx, id)
}
