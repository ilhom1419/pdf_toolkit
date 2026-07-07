package local

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type LocalStorage struct {
	baseDir string
	baseURL string
}

func NewLocalStorage(baseDir string, baseURL string) (*LocalStorage, error) {
	err := os.MkdirAll(baseDir, 0700)
	if err != nil {
		return nil, fmt.Errorf("failed to create storage base directory: %w", err)
	}
	return &LocalStorage{
		baseDir: baseDir,
		baseURL: baseURL,
	}, nil
}

func (s *LocalStorage) Upload(ctx context.Context, key string, data []byte, contentType string) (string, error) {
	filePath := filepath.Join(s.baseDir, key)
	err := os.MkdirAll(filepath.Dir(filePath), 0700)
	if err != nil {
		return "", fmt.Errorf("failed to create target directories: %w", err)
	}

	err = os.WriteFile(filePath, data, 0600)
	if err != nil {
		return "", fmt.Errorf("failed to write local storage file: %w", err)
	}

	return filePath, nil
}

func (s *LocalStorage) GetPresignedURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	return fmt.Sprintf("%s/%s", s.baseURL, key), nil
}
