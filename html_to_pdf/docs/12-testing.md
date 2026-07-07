# 12 - Testing Strategy

We run three tiers of testing to ensure service reliability, framework speed, and vulnerability mitigation.

---

## 1. Unit Tests
Verifies standalone utility and configuration layers.
- `s3_storage_test.go`: Mocks S3 actions to test uploads and pre-signed output mappings.
- `metrics_test.go`: Ensures routes register with Prometheus registries.
- **Run command**:
  ```bash
  go test -v ./internal/core/metrics/...
  ```

---

## 2. Integration Tests
Ensures proper integration between adapters and external systems (Postgres, Redis, Playwright).
- `security_test.go`: Attempts SSRF, SVG block, and path traversal requests, verifying correct handler interception.
- `admin_handler_test.go`: Exercises CRUD operations on API keys using a live test database.
- **Run command**:
  ```bash
  go test -v ./internal/modules/document/htmltopdf/delivery/...
  ```

---

## 3. End-to-End & Load Tests
Validates system behaviors under high-load scenarios.
- `load_test.js`: Uses K6 script templates to simulate 100+ concurrent clients, tracking memory curves and response latencies.
- **Run All Tests**:
  ```bash
  go test -v ./...
  ```
