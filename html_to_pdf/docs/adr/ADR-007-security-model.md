# ADR-007 - Security Hardening Model

## Context
Rendering HTML structures submitted by external clients introduces risks. If the input HTML points to private network services (e.g. metadata paths, loopback) or attempts to download massive files, attackers can mount SSRF or DoS attacks.

## Decision
We implemented a strict **Security Model** on the Playwright network interception layer:
- Force-limit schemas to `http://` and `https://` only.
- Resolve target hostnames and block private IP address spaces.
- Enforce size limits (10 MB per file, 50 MB total) and a file count limit (max 20 assets per render).

## Consequences
- Total mitigation against SSRF, server footprint scans, and asset-based OOM crashes.
- May require configuring explicit allowlists in private developer networks.
