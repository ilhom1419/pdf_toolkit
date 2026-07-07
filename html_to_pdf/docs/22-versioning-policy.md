# 22 - API Versioning Policy

This document outlines the versioning model, deprecation policies, and backward compatibility rules for our APIs.

---

## 1. Versioning Model
The API exposes version endpoints directly in the URL structure:
- **Current Version**: `http://localhost:8080/v1`

A minor change (such as adding optional fields to request bodies or return objects) is released without updating the URL prefix. Major breaking changes (such as modifying required properties or deleting endpoints) require launching a new prefix tier (e.g. `/v2`).

---

## 2. Deprecation & Sunset Lifecycle
When a breaking change requires deploying a new API version:
1. **Deprecation Phase (6 Months)**:
   - The old API path remains fully operational.
   - The server appends a `Deprecation: true` and `Link: <canonical_url>` header to responses.
   - B2B clients receive formal email deprecation notices.
2. **Sunset Phase (3 Months)**:
   - Old API endpoint starts introducing artificial latency (brownouts) to warn developers.
   - HTTP header `Sunset: <date>` is appended to all responses.
3. **Shutdown Phase**:
   - The endpoint is removed. All incoming requests to the old path return `410 Gone`.

---

## 3. Backward Compatibility Checklist
A change is backward-compatible if it:
- Adds optional properties to request bodies.
- Adds new optional fields to response objects.
- Adds new HTTP routes.

A change is breaking if it:
- Renames existing fields in request/response bodies.
- Changes database constraints making optional fields required.
- Alters validation formats (such as string patterns).
