# 05 - Environment Configuration

The application is configured using environment variables defined in the `.env` file.

---

| Variable | Default | Required | Description |
|---|---|---|---|
| `PORT` | `8080` | No | HTTP port the Fiber API binds to. |
| `ENV` | `development` | No | Environment mode. Use `development` for verbose log outputs or `production` for structured JSON logs. |
| `DATABASE_URL` | None | Yes | PostgreSQL connection string. Format: `postgres://user:pass@host:port/dbname?sslmode=disable`. |
| `REDIS_URL` | `localhost:6379` | Yes | Redis connection string. Format: `host:port`. Used for queue management and rate limiting. |
| `MAX_HTML_SIZE_MB` | `5` | No | Max allowed size in megabytes of raw input HTML strings. |
| `MAX_ZIP_SIZE_MB` | `50` | No | Max allowed upload size in megabytes for compressed ZIP projects containing assets. |
| `MAX_RENDER_TIME_SEC` | `15` | No | Maximum execution time in seconds allowed for a single Playwright render job. |
| `MAX_CONCURRENT_JOBS` | `8` | No | Maximum worker thread capacity processing concurrent tasks. |
| `BROWSER_POOL_SIZE` | `4` | No | Number of Chromium instances kept warm in memory to process rendering requests. |
| `STORAGE_TYPE` | `local` | No | Target storage adapter. Choose `local` (disk write) or `s3` (S3 compatible API). |
| `STORAGE_LOCAL_DIR` | `./storage` | No | Target folder path when `STORAGE_TYPE` is set to `local`. |
| `STORAGE_S3_BUCKET` | `document-pdfs` | No | S3 Bucket name where generated PDFs will be stored. |
| `STORAGE_S3_ENDPOINT` | `localhost:9000` | No | Endpoint URL of S3 storage (e.g. MinIO path, AWS, R2). |
| `STORAGE_S3_PUBLIC_ENDPOINT` | None | No | Publicly accessible URL/Endpoint used for rewriting internal S3 presigned URLs. |
| `STORAGE_S3_ACCESS_KEY` | None | Yes (if S3) | S3 storage Access Key. |
| `STORAGE_S3_SECRET_KEY` | None | Yes (if S3) | S3 storage Secret Key. |
| `STORAGE_S3_USE_SSL` | `false` | No | Enable SSL security on connection to S3 endpoint. |
| `ADMIN_SECRET_KEY` | None | Yes | Access key guarding `/admin/*` endpoints. Passed in `X-Admin-Secret` header. |
| `RAPIDAPI_PROXY_SECRET` | None | No | Secret proxy header value sent by RapidAPI. Enables RapidAPI auth bypass. |

