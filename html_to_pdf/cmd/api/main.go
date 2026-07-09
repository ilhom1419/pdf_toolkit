package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"document-service/internal/core/config"
	"document-service/internal/core/logger"
	"document-service/internal/infrastructure/renderer/playwright"
	"document-service/internal/infrastructure/storage/local"
	"document-service/internal/infrastructure/storage/s3"
	"document-service/internal/modules/document/htmltopdf/delivery"
	"document-service/internal/modules/document/htmltopdf/domain"
	"document-service/internal/modules/document/htmltopdf/repository"
	"document-service/internal/modules/document/htmltopdf/usecase"
	"document-service/internal/modules/document/htmltopdf/worker"
)

func main() {
	// 1. Load config
	cfg := config.LoadConfig()

	// 2. Init Logger
	logger.InitLogger(cfg.Env)
	slog.Info("Starting HTML to PDF API service...")

	// 3. Connect to Database (Postgres)
	ctx := context.Background()

	dbPool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("Failed to connect to database, retrying in 3 seconds...", "error", err)
		time.Sleep(3 * time.Second)
		dbPool, err = pgxpool.New(ctx, cfg.DatabaseURL)
		if err != nil {
			slog.Error("Failed to connect to database on retry", "error", err)
			os.Exit(1)
		}
	}
	defer dbPool.Close()

	// 4. Init Postgres Repository and run migration
	repo := repository.NewPostgresRepository(dbPool)
	if err := repo.AutoMigrate(ctx); err != nil {
		slog.Error("Database auto-migration failed", "error", err)
		os.Exit(1)
	}
	slog.Info("Database migrations completed successfully")

	// 5. Connect to Redis for Rate Limiter
	redisClient := redis.NewClient(&redis.Options{
		Addr: cfg.RedisURL,
	})
	defer redisClient.Close()
	slog.Info("Connected to Redis for Rate Limiter and Queue")

	// 6. Init Playwright Browser Pool and Renderer
	slog.Info("Initializing Playwright Browser Pool...", "pool_size", cfg.BrowserPoolSize)
	browserPool, err := playwright.NewBrowserPool(cfg.BrowserPoolSize)
	if err != nil {
		slog.Error("Failed to initialize Playwright Browser Pool", "error", err)
		os.Exit(1)
	}
	defer func() {
		slog.Info("Shutting down Browser Pool...")
		if err := browserPool.Close(); err != nil {
			slog.Error("Error closing Browser Pool", "error", err)
		}
	}()
	pwRenderer := playwright.NewPlaywrightRenderer(browserPool, []string{"fonts.googleapis.com", "fonts.gstatic.com"})

	// 7. Init Storage
	var store domain.StoragePort
	if cfg.StorageType == "s3" {
		slog.Info("Initializing S3/MinIO Storage...", "bucket", cfg.StorageS3Bucket, "endpoint", cfg.StorageS3Endpoint)
		s3Store, err := s3.NewS3Storage(
			cfg.StorageS3Bucket,
			"us-east-1", // default region
			cfg.StorageS3Endpoint,
			cfg.StorageS3PublicEndpoint,
			cfg.StorageS3AccessKey,
			cfg.StorageS3SecretKey,
			cfg.StorageS3UseSSL,
		)
		if err != nil {
			slog.Error("Failed to initialize S3 Storage", "error", err)
			os.Exit(1)
		}
		store = s3Store
	} else {
		slog.Info("Initializing Local Storage...", "dir", cfg.StorageLocalDir)
		baseURL := fmt.Sprintf("http://localhost:%s/storage", cfg.Port)
		localStore, err := local.NewLocalStorage(cfg.StorageLocalDir, baseURL)
		if err != nil {
			slog.Error("Failed to initialize Local Storage", "error", err)
			os.Exit(1)
		}
		store = localStore
	}

	// 8. Init Asynq Queue & Worker
	queue := worker.NewAsynqQueue(cfg.RedisURL)
	defer queue.Close()

	// 9. Init UseCase
	useCase := usecase.NewRenderHtmlToPdfUseCase(repo, pwRenderer, store, queue, cfg.MaxRenderTimeSec)
	adminUseCase := usecase.NewAdminApiKeyUseCase(repo)

	// 10. Init and Start Asynq Worker
	asynqWorker := worker.NewAsynqWorker(cfg.RedisURL, cfg.MaxConcurrentJobs, useCase)
	go func() {
		slog.Info("Starting Asynq background worker...", "concurrency", cfg.MaxConcurrentJobs)
		if err := asynqWorker.Start(); err != nil {
			slog.Error("Asynq worker exited with error", "error", err)
		}
	}()
	defer func() {
		slog.Info("Stopping Asynq background worker...")
		asynqWorker.Shutdown()
	}()

	// 11. Init Fiber HTTP App
	app := fiber.New(fiber.Config{
		DisableStartupMessage: false,
	})

	// Add Request ID Middleware for observability
	app.Use(requestid.New())

	// Serve generated PDFs
	app.Static("/storage", cfg.StorageLocalDir)

	// Register Routes with Auth Middleware
	authMiddleware := delivery.ApiKeyAuth(dbPool, redisClient, cfg.RapidAPIProxySecret)
	handler := delivery.NewHtmlToPdfHandler(useCase, cfg.MaxHtmlSizeMB, cfg.MaxZipSizeMB)
	handler.RegisterRoutes(app, authMiddleware)

	adminAuthMiddleware := delivery.AdminAuth(cfg.AdminSecretKey)
	adminHandler := delivery.NewAdminApiKeyHandler(adminUseCase)
	adminHandler.RegisterRoutes(app, adminAuthMiddleware)

	// Liveness & Readiness checks
	app.Get("/health/live", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "UP"})
	})
	app.Get("/health/ready", func(c *fiber.Ctx) error {
		if err := dbPool.Ping(c.UserContext()); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "DOWN", "reason": "database unreachable"})
		}
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "UP"})
	})

	// Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		slog.Info("Starting Fiber HTTP server...", "port", cfg.Port)
		if err := app.Listen(":" + cfg.Port); err != nil {
			slog.Error("Fiber HTTP server error", "error", err)
		}
	}()

	<-stop
	slog.Info("Shutting down Fiber HTTP server gracefully...")
	if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
		slog.Error("Fiber HTTP server shutdown error", "error", err)
	}
	slog.Info("Service stopped successfully.")
}
