# 02 - REST API Specification

All requests use **JSON** format. Validation errors and server faults conform to the **RFC 7807 Problem Details** standard.

---

## 1. PDF Render API

### A. Render HTML to PDF
- **Method**: `POST`
- **Route**: `/v1/pdf/html-to-pdf`
- **Header**: `X-API-Key: <your_api_key>`
- **Synchronous Request Body:**
  ```json
  {
    "html": "<h1>Hello World!</h1>",
    "options": {
      "page_size": "A4",
      "orientation": "portrait",
      "print_background": true
    }
  }
  ```
- **Asynchronous Request Body (with Webhook):**
  ```json
  {
    "html": "<h1>Async Report</h1>",
    "webhook_url": "https://client-server.com/webhook"
  }
  ```
- **Sync Response (Completed):**
  ```json
  {
    "job_id": "fc59667b-9f1e-478d-b0c6-377b3433a5ed",
    "status": "completed",
    "download_url": "http://localhost:9000/document-pdfs/pdfs/fc59667b.pdf?...",
    "expires_in": 3600
  }
  ```
- **Async Response (Pending):**
  ```json
  {
    "job_id": "fc59667b-9f1e-478d-b0c6-377b3433a5ed",
    "status": "pending"
  }
  ```

### B. Get Asynchronous Job Status (Polling)
- **Method**: `GET`
- **Route**: `/v1/jobs/:job_id`
- **Header**: `X-API-Key: <your_api_key>`
- **Response:**
  ```json
  {
    "id": "fc59667b-9f1e-478d-b0c6-377b3433a5ed",
    "status": "completed",
    "output_url": "http://localhost:9000/document-pdfs/...",
    "created_at": "2026-07-06T10:53:10Z"
  }
  ```

---

## 2. Admin API (Key Management)
All endpoints require the secret key passed in the headers.
- **Header**: `X-Admin-Secret: <admin_secret_key>`

### A. Create API Key
- **Method**: `POST`
- **Route**: `/admin/api-keys`
- **Request Body:**
  ```json
  {
    "name": "Customer Name",
    "tier": "pro",
    "scopes": "render",
    "expires_in_days": 30
  }
  ```
- **Response:**
  ```json
  {
    "id": "5140dc5c-23aa-4550-8160-4ff023c9e495",
    "name": "Customer Name",
    "tier": "pro",
    "status": "active",
    "expires_at": "2026-08-05T10:46:45Z",
    "scopes": "render",
    "api_key": "key_live_8946a666-0e41-48d7-8d12-a5ef5da95065"
  }
  ```

### B. List All API Keys
- **Method**: `GET`
- **Route**: `/admin/api-keys`

### C. Update API Key
- **Method**: `PATCH`
- **Route**: `/admin/api-keys/:id`
- **Body:** `{ "status": "revoked" }` (or change tier / expiry)

### D. Delete API Key
- **Method**: `DELETE`
- **Route**: `/admin/api-keys/:id`
