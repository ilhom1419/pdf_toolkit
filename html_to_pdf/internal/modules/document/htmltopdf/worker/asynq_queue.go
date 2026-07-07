package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/hibiken/asynq"
)

const TaskPdfRender = "pdf:render"

type AsynqQueue struct {
	client *asynq.Client
}

func NewAsynqQueue(redisAddr string) *AsynqQueue {
	client := asynq.NewClient(asynq.RedisClientOpt{Addr: redisAddr})
	return &AsynqQueue{client: client}
}

func (q *AsynqQueue) Close() error {
	return q.client.Close()
}

type PdfRenderPayload struct {
	JobID string `json:"job_id"`
}

func (q *AsynqQueue) Enqueue(ctx context.Context, jobID string) error {
	payload, err := json.Marshal(PdfRenderPayload{JobID: jobID})
	if err != nil {
		return fmt.Errorf("failed to marshal task payload: %w", err)
	}

	task := asynq.NewTask(TaskPdfRender, payload)
	info, err := q.client.EnqueueContext(ctx, task)
	if err != nil {
		return fmt.Errorf("failed to enqueue task: %w", err)
	}

	slog.Info("Enqueued PDF rendering job", "job_id", jobID, "task_id", info.ID)
	return nil
}

type RenderUseCase interface {
	RenderJobByID(ctx context.Context, jobID string) error
}

type AsynqWorker struct {
	server  *asynq.Server
	useCase RenderUseCase
}

func NewAsynqWorker(redisAddr string, concurrency int, useCase RenderUseCase) *AsynqWorker {
	server := asynq.NewServer(
		asynq.RedisClientOpt{Addr: redisAddr},
		asynq.Config{
			Concurrency: concurrency,
			Queues: map[string]int{
				"default": 1,
			},
		},
	)
	return &AsynqWorker{
		server:  server,
		useCase: useCase,
	}
}

func (w *AsynqWorker) Start() error {
	mux := asynq.NewServeMux()
	mux.HandleFunc(TaskPdfRender, w.handlePdfRenderTask)
	return w.server.Run(mux)
}

func (w *AsynqWorker) Shutdown() {
	w.server.Shutdown()
}

func (w *AsynqWorker) handlePdfRenderTask(ctx context.Context, t *asynq.Task) error {
	var payload PdfRenderPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to parse task payload: %w", err)
	}

	slog.Info("Starting background PDF rendering task", "job_id", payload.JobID)
	err := w.useCase.RenderJobByID(ctx, payload.JobID)
	if err != nil {
		slog.Error("Background PDF rendering task failed", "job_id", payload.JobID, "error", err)
		return err
	}

	slog.Info("Background PDF rendering task completed successfully", "job_id", payload.JobID)
	return nil
}
