# ADR-005 - Storage Layer Abstraction

## Context
Writing generated PDF documents to the local disk is simple but restricts scalability. When running the API behind a load balancer on multiple servers, local file storage prevents clients from downloading PDFs saved on other nodes. We need cloud S3 storage, but requiring S3 credentials complicates local developer setups.

## Decision
We introduced a **StoragePort** interface to abstract file uploads and URL generation. The application resolves the concrete storage adapter at startup using the `STORAGE_TYPE` environment variable, binding to either local storage or an AWS S3/MinIO backend.

## Consequences
- Developers can run the service locally using the `local` driver without configure credentials.
- Production environments switch to the `s3` driver, uploading PDFs to S3 and returning secure pre-signed download URLs.
