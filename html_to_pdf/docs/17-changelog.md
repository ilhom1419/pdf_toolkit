# 17 - Release History (Changelog)

This project adheres to Semantic Versioning (SemVer).

---

## [v1.0.0] - 2026-07-06
### Added
- **S3 Storage Support**: Added AWS SDK v2 driver and integrated MinIO into docker-compose.
- **Prometheus Metrics**: Exposes metrics endpoint on `/metrics`.
- **Admin API Key Management**: CRUD administrative routes to manage clients.
- **Asynchronous Webhooks**: Handles webhooks with a 3-step exponential retry backoff.
- **Playwright Hardening**: Implemented SSRF block, Redirect limit checks, Asset constraints, and ZIP Bomb protections.

### Changed
- Added a `name` column to the `api_keys` database schema.

---

## [v0.9.0] - 2026-06-15
### Added
- Initial HTML → PDF rendering pipeline using Playwright.
- Fiber HTTP web framework.
- Local Storage adapter.
- PostgreSQL database migrations (pgx) and Redis Asynq task queues.
