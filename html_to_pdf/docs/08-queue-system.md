# 08 - Queue & Worker Architecture

Asynchronous rendering jobs are managed using Redis and the Asynq package.

---

## 1. Why Async Queues?
Heavy report conversions can take several seconds. Serving them synchronously can block connection pools and cause gateway timeouts.
By queuing jobs:
- Clients get an immediate `202 Accepted` response with a `job_id`.
- Workers pick up tasks asynchronously from Redis, smoothing load spikes.
- Server resource usage is capped via `MAX_CONCURRENT_JOBS`.

---

## 2. Queue Mechanics

### A. Task Producer
When a client requests asynchronous rendering, the UseCase inserts a database record with a `pending` state, schedules a job via `QueuePort.Enqueue(ctx, jobID)`, and responds to the client.

### B. Task Consumer (Background Worker)
A Go routine running the **Asynq Worker** daemon:
- Pulls job payloads from Redis.
- Updates database states to `processing`.
- Spawns Playwright Chromium to render the PDF.
- Uploads outputs to S3/MinIO and records the resulting URL.
- Posts results to the client `webhook_url` if defined.

---

## 3. Webhook Retry Logikasi
If the target webhook server fails to respond:
- The worker retries up to **3** times.
- Retries use an **Exponential Backoff** delay strategy (100ms -> 200ms -> 400ms).
