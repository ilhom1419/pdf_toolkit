# ADR-004 - Browser Pool Management

## Context
Launching a fresh Chromium browser process takes up to 2 seconds. When concurrent requests hit the server, spawning a Chromium instance per request quickly exhausts CPU and memory resources, causing response timeouts or OOM server crashes.

## Decision
We implemented a **Browser Pool**. On application startup, a fixed pool of Chromium browser instances is spawned and kept warm in memory. Incoming requests acquire an active browser instance and create a lightweight, isolated **Browser Context** to prevent cross-request cache leaks.

## Consequences
- Fast PDF generation because the warm browser pool eliminates launching latency.
- CPU and memory consumption are stabilized and capped by the configurable `BROWSER_POOL_SIZE`.
