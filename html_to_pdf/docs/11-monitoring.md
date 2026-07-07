# 11 - Monitoring & Observability

We expose service health, throughput, and error rates using **Prometheus**.

---

## 1. Metrics Schema
Prometheus scrapes the `/metrics` endpoint every 5 seconds. The API exports these metrics:
- `pdf_render_duration_seconds` (Histogram): Total time elapsed rendering PDFs. Grouped by `mode` (sync/async) and `status` (success/failed).
- `pdf_active_renders` (Gauge): Current concurrent rendering tasks.
- `pdf_queued_jobs` (GaugeVec): Number of pending queue tasks grouped by API Key.
- `pdf_browser_pool_active` (Gauge): Occupied Chromium browser instances inside the pool.
- `pdf_render_errors_total` (CounterVec): Total error counts categorized by error code labels:
  - `ssrf_blocked_scheme`: Requests blocked due to forbidden protocols.
  - `ssrf_blocked_ip`: Requests blocked targeting local/private IPs.
  - `redirect_limit_exceeded`: Redirect count exceeding 5.
  - `font_domain_blocked`: Fonts requested from unapproved domains.
  - `svg_external_blocked`: Blocked external SVG asset references.
  - `asset_count_limit_exceeded`: Requests containing more than 20 assets.
  - `single_asset_size_limit_exceeded`: An asset size exceeding 10 MB.
  - `total_asset_size_limit_exceeded`: Cumulative asset downloads exceeding 50 MB.
  - `zip_bomb_error`: Invalid/dangerous archive signatures or layouts.
  - `workspace_prep_error`: Errors preparing sandbox/temp spaces.
  - `pdf_generation_error`: Failures inside the Playwright render context.

---

## 2. Sample Prometheus Queries
Scrape and analyze system load:
- Bandwidth of active contexts in the pool:
  ```promql
  pdf_browser_pool_active
  ```
- Average rendering time computed over a 5-minute window:
  ```promql
  rate(pdf_render_duration_seconds_sum[5m]) / rate(pdf_render_duration_seconds_count[5m])
  ```
