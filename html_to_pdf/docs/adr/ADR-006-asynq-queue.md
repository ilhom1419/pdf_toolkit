# ADR-006 - Redis Asynq Task Queue

## Context
Rendering complex HTML files takes time. Serving heavy documents synchronously can cause client HTTP timeout errors. We need an asynchronous task queue. Installing large brokers like RabbitMQ or Kafka is complex and resource-heavy for small-to-medium deployments.

## Decision
We adopted **Asynq**, a Go library backed by Redis. This handles pushing render payloads to Redis queues and scheduling them to run in background worker routines.

## Consequences
- Protects CPU cores from concurrency spikes since tasks are processed sequentially or at a capped concurrency level.
- High performance due to Redis in-memory storage.
- No need to deploy or manage heavy messaging clusters.
