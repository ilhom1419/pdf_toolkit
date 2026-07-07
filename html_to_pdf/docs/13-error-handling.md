# 13 - Error Handling

All client and server errors are returned in a standardized format.

---

## 1. RFC 7807 Problem Details
The API adheres to the **RFC 7807 (Problem Details for HTTP APIs)** specification. This format provides standardized keys to describe errors:

Example error payload:
```json
{
  "type": "https://api.domain.com/errors/invalid-json",
  "title": "Bad Request",
  "status": 400,
  "detail": "Invalid JSON format",
  "instance": "/v1/pdf/html-to-pdf"
}
```

---

## 2. Error Catalog

- **`400 Bad Request`**:
  - `https://api.domain.com/errors/invalid-json`: Incorrect payload format or parsing exception.
  - `https://api.domain.com/errors/validation-error`: Missing fields (e.g. empty `html` string).
  - `https://api.domain.com/errors/file-too-large`: Input files exceeding `MAX_HTML_SIZE_MB` or `MAX_ZIP_SIZE_MB`.

- **`401 Unauthorized`**:
  - `https://api.domain.com/errors/unauthorized`: Missing, invalid, or expired API Key / Admin Secret.

- **`429 Too Many Requests`**:
  - `https://api.domain.com/errors/rate-limit-exceeded`: Client exceeding minute rate limits.
  - `https://api.domain.com/errors/temporary-ban`: Client blocked under active flood ban rules.

- **`500 Internal Server Error`**:
  - `https://api.domain.com/errors/internal-error`: Unhandled server faults, database connection drops, or rendering timeout exceptions.
