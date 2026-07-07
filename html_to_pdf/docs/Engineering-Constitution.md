# Engineering Constitution

This constitution outlines the non-negotiable architectural principles, design patterns, and engineering standards governing all service operations and future feature developments.

---

## 1. Architectural Integrity
- **Clean Architecture is Mandatory**: All modules must maintain isolation between Domain, UseCase, Delivery, and Infrastructure qatlamlari. Business logic must remain purely decoupled from web delivery and DB engines.
- **The Dependency Rule is Immutable**: Dependencies must point strictly inward. Domain models must never import from outer layers (no database packages, no HTTP contexts).
- **Modular Monolith Principles**: New features (such as PDF Merge, Split, Watermark, or OCR) must be implemented as distinct domain packages with private repositories, ports, and delivery configurations. Do not interlace database queries across boundaries.

---

## 2. Security-by-Design
- **Defense in Depth**: Every input channel (Multipart forms, JSON objects, URLs) must undergo syntax validation, boundary checks, and size verification before processing.
- **SSRF Mitigation**: Direct browser loads must utilize network interception. Any external resource requests must pass local IP and protocol screening.
- **Credential Storage**: Raw secrets and API keys must never be persisted in PostgreSQL. Hashing (SHA-256) is mandatory.

---

## 3. Quality & Testing Standards
- **Zero Tests, Zero Main Commits**: No feature merges are permitted without associated unit tests and system-level integrations verifying standard execution paths and validation limits.
- **Semantic Versioning**: All release lifecycles follow SemVer version boundaries (Major.Minor.Patch). Breaking changes must follow Deprecation cycles.

---

## 4. Observability & Errors
- **Metric Tracking**: Any rendering action or runtime exception must increment associated Prometheus gauges or counters.
- **RFC 7807 Standard**: HTTP errors must utilize the RFC 7807 Problem Details serialization. Plain string error responses are forbidden.
