# 18 - FAQ (Frequently Asked Questions)

## 1. Why does the pre-signed URL with `minio` fail to load in my browser?
`minio` is a container-specific hostname inside the Docker network. To access it from your local machine, add `127.0.0.1 minio` to your system `hosts` file. In a production environment, S3/MinIO is configured with a public FQDN, so this local routing step is not required.

## 2. What security benefits does API key hashing provide?
If the database is leaked, attackers cannot recover the raw API keys because we store only their SHA-256 hashes. Hashing is a one-way function, preventing plaintext credential extraction.

## 3. Does Chromium consume excessive memory?
No. The application implements a **Browser Pool** managing a static count of Chromium processes. Rather than spawning a heavy browser instance per request, workers spin up lightweight, isolated browser contexts, recycling them immediately.

## 4. How does the asynchronous queue work?
If a job is heavy or specifies a `webhook_url`, it is dispatched to Redis. A pool of background workers pulls pending jobs, renders the PDF, uploads the file to S3, and notifies the client server via webhook.
