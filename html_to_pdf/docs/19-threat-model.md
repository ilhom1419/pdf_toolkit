# 19 - Threat Model (STRIDE Framework)

This document maps potential system threats, risk scores, impact, likelihood, mitigation techniques, and residual risk based on the Microsoft STRIDE threat modeling framework and OWASP ASVS rules.

---

| Threat Category (STRIDE) | Threat Description | Risk Score | Impact | Likelihood | Mitigation Strategy | Residual Risk |
|---|---|---|---|---|---|---|
| **Spoofing** | Adversary accesses client accounts by guessing or intercepting active plaintext API keys. | **Medium** | High | Low | Plaintext API keys are never stored. The database only persists one-way SHA-256 hashes of keys. | **Low** |
| **Tampering** | Adversary intercepts or alters PDF bytes during download or uploads unauthorized code inside ZIP files. | **High** | High | Medium | ZIP archives are extracted within isolated workspaces. Absolute path checking blocks Path Traversal attacks. Storage uses SSL. | **Low** |
| **Repudiation** | Adversary denies making high-volume requests that resulted in service costs. | **Low** | Medium | Low | Audit traces track `last_used_at` updates. Real-time rate limiting acts as a system validator. | **Low** |
| **Information Disclosure** | Adversary performs an SSRF attack, forcing Playwright to extract data from loopback services or cloud metadata. | **Critical** | Critical | High | Network layer interception resolves hostnames to verify IPs. Private/internal ranges and loopback paths are blocked. | **Low** |
| **Denial of Service** | Adversary uploads a nested ZIP archive (ZIP Bomb) or loads very large SVG/font assets to exhaust memory. | **High** | High | High | Strict decompressed file limits (10MB per file, 50MB total, max 100 files, ratio < 100x). External SVGs are blocked. | **Low** |
| **Elevation of Privilege** | Adversary accesses administrative endpoints (`/admin/*`) without permission to generate API keys. | **Critical** | Critical | Low | All admin endpoints are protected by `X-Admin-Secret` tokens verified via strict constant-time string comparisons. | **Low** |
