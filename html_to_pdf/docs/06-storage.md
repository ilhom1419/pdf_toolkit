# 06 - Storage Architecture

The service abstracts the file storage layer to allow switching between local and cloud-native backends seamlessly.

---

## 1. Storage Abstraction (StoragePort)
Adhering to Clean Architecture principles, the business UseCase layer does not know how files are written. It interacts solely with the `domain.StoragePort` interface:
```go
type StoragePort interface {
	Upload(ctx context.Context, filename string, content []byte) (string, error)
	GetPresignedURL(ctx context.Context, filename string, ttl time.Duration) (string, error)
}
```

---

## 2. Implementations (Adapters)

### A. Local Storage Adapter (`/storage/local`)
Saves PDF files inside a directory on the server's local disk.
- `Upload`: Writes bytes directly to the file path (e.g. `./storage`).
- `GetPresignedURL`: Emulates S3 pre-signed link generation by returning a static HTTP download route pointing back to the server.
*Best for: Local testing and single-node setups.*

### B. S3 Storage Adapter (`/storage/s3`)
Uses AWS SDK for Go v2 to communicate with S3-compatible APIs such as AWS S3, MinIO, Cloudflare R2, or Backblaze B2.
- `Upload`: Uploads bytes using `PutObject`.
- `GetPresignedURL`: Generates signed links using `PresignGetObject` (default: 3600 seconds TTL). The access token expires automatically, blocking further downloads.
*Best for: Production multi-node (horizontally scaled) instances.*
