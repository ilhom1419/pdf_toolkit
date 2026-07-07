# 01 - System Architecture

## 1. Architectural Design
The project is built on **Clean Architecture** principles and structured as a **Modular Monolith**. This keeps the core business logic completely independent of external frameworks, databases, and delivery protocols.

### Architecture diagram (Layered View)
```mermaid
graph TD
    API[Client API Request / HTTP Fiber] --> Delivery[Delivery Layer: Handler / Middleware]
    Delivery --> UseCase[UseCase Layer: Business Logic]
    UseCase --> Domain[Domain Layer: Types / Ports]
    UseCase --> Infra[Infrastructure Layer: S3 Storage / Playwright / Asynq]
    Infra --> DB[(PostgreSQL)]
    Infra --> Redis[(Redis Queue)]
```

## 2. Layers

### A. Domain Layer (`/internal/modules/document/htmltopdf/domain`)
The innermost layer defining entity structures and core interfaces:
- `types.go`: Core models (`PdfJob`, `ApiKey`, `RenderOptions`).
- `ports.go`: Repository and service interface definitions (`JobRepository`, `Renderer`, `StoragePort`, `QueuePort`).
*Free from any framework imports.*

### B. UseCase Layer (`/internal/modules/document/htmltopdf/usecase`)
Implements business rules and orchestrates data flow:
- `usecase.go`: Managing PDF render state machine, async scheduling, and limits.
- `admin_usecase.go`: API key administration CRUD and hashing.

### C. Delivery Layer (`/internal/modules/document/htmltopdf/delivery`)
Handles incoming transport protocols (HTTP Fiber, Middlewares):
- `handler.go` & `admin_handler.go`: Request validation, parsing, and routing to UseCases.
- `middleware.go`: Dynamic API key validation, rate-limiting, and admin auth check.

### D. Infrastructure Layer (`/internal/infrastructure`)
Implements concrete adapters for Domain interfaces:
- `storage/s3`: AWS SDK v2 client uploading to S3 buckets.
- `renderer/playwright`: Headless Chromium context manager for PDF rendering.

---

## 3. Sequence Diagram (Execution Flow)
The sequence diagram below visualizes the end-to-end execution flow of an asynchronous PDF generation request, from the initial client request to the webhook delivery:

```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant Fiber as Fiber HTTP (Delivery)
    participant Auth as Auth Middleware (Delivery)
    participant UseCase as Document UseCase (UseCase)
    participant DB as PostgreSQL (Infrastructure)
    participant Queue as Redis Queue (Infrastructure)
    participant Worker as Background Worker (Infrastructure)
    participant Browser as Playwright Browser Pool (Infrastructure)
    participant S3 as S3/MinIO Storage (Infrastructure)
    actor Webhook as Client Webhook Endpoint

    Client->>Fiber: POST /v1/pdf/html-to-pdf (X-Execution-Mode: async)
    Fiber->>Auth: Validate API Key
    Auth->>DB: Query API Key Hash
    DB-->>Auth: API Key Active & Valid
    Auth-->>Fiber: Request Authenticated
    Fiber->>UseCase: InitiateJob(html, options)
    UseCase->>DB: Save Job (status: pending)
    DB-->>UseCase: Job Saved
    UseCase->>Queue: EnqueueTask(job_id)
    Queue-->>UseCase: Task Queued
    UseCase-->>Fiber: Return job_id (status: pending)
    Fiber-->>Client: HTTP 202 Accepted (job_id)

    note over Worker: Asynq Background Worker Daemon
    Queue->>Worker: Consume Task
    Worker->>DB: Update Job (status: processing)
    Worker->>Browser: Acquire Context (Browser Pool)
    Browser-->>Worker: Browser Context Active
    Worker->>Browser: Render page.pdf()
    Browser-->>Worker: PDF Bytes
    Worker->>Browser: Release Context
    Worker->>S3: Upload PDF (PutObject)
    S3-->>Worker: Upload Success
    Worker->>UseCase: GetPresignedURL()
    UseCase->>S3: PresignGetObject()
    S3-->>UseCase: Pre-Signed URL
    Worker->>DB: Update Job (status: completed, url)
    Worker->>Webhook: POST Webhook Request (pre-signed URL)
    Webhook-->>Worker: HTTP 200 OK
```

---

## 4. Database Schema & ER Diagram
The system uses PostgreSQL for persistence. Below is the Entity-Relationship (ER) diagram representing the table structures:

```mermaid
erDiagram
    api_keys {
        uuid id PK
        string key_hash UK
        string name
        string tier
        string status
        timestamp expires_at
        string scopes
        timestamp created_at
        timestamp updated_at
        timestamp last_used_at
    }

    pdf_jobs {
        uuid id PK
        string status
        string storage_path
        string webhook_url
        string error_message
        timestamp created_at
        timestamp updated_at
        timestamp completed_at
    }
```

