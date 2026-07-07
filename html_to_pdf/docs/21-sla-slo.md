# 21 - SLA / SLO Targets

This document outlines the Service Level Agreements (SLA) and Service Level Objectives (SLO) guaranteed for B2B API integrations.

---

## 1. Service Level Agreements (SLA)
Our contractual commitment to enterprise clients:
- **API Availability**: **99.9%** uptime per calendar month.
- **Service Credit**: If uptime falls below 99.9%, clients receive service credits proportional to the downtime period.

---

## 2. Service Level Objectives (SLO)
Internal technical targets optimized to guarantee SLA agreements:

| Metric | Service Level Indicator (SLI) | Target (SLO) | Description |
|---|---|---|---|
| **Availability** | Percentage of HTTP 2xx/3xx/4xx responses over total calls. | **>= 99.9%** | Excludes client-caused 4xx violations. |
| **Sync Latency (P95)** | Time elapsed for synchronous PDF renders. | **< 3.0 sec** | Standard 1-page reports. |
| **Sync Latency (P99)** | Time elapsed for synchronous PDF renders. | **< 8.0 sec** | Asset-heavy or multi-page documents. |
| **Queue Latency** | Time a task remains in Redis before processing starts. | **< 2.0 sec** | Measured under normal operating limits. |
| **PDF Timeout Limit** | Playwright render duration cutoff. | **15.0 sec** | Hard limit configured on workers. |
| **Webhook Retry Delivery**| Successful webhook push to client endpoints. | **99.5%** | Attempted over 3 retries. |
