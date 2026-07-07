# 04 - Deployment Guide

The API service is completely dockerized, and we provide a standard Docker Compose stack.

---

## 1. Local / Development Deployment
To spin up the stack locally, use the following simple command:
```bash
docker-compose up -d --build
```
This runs the following services:
- `pdf_api_service`: The Go REST API.
- `pdf_api_db`: PostgreSQL Database.
- `pdf_api_redis`: Redis instance for queue management and rate limiting.
- `pdf_api_minio`: S3-compatible local Object Storage.
- `pdf_api_prometheus`: Prometheus metrics scraper.

---

## 2. Production Deployment
Perform the following steps to deploy the API to a production virtual machine:

### A. Environment Configuration
Create a `.env` file containing secure credentials and settings:
- `ENV=production`
- Strong custom secrets for `ADMIN_SECRET_KEY` and `STORAGE_S3_SECRET_KEY`.
- Correct connection strings for `DATABASE_URL` and `REDIS_URL`.

### B. Directory Permissions
Ensure you configure correct user permissions on directories mounted as docker volumes:
- `postgres_data`
- `minio_data`
- `storage_data`

### C. Run Command
Bring up the containers in detached mode:
```bash
docker-compose -f docker-compose.yml up -d --build --force-recreate
```

### D. Reverse Proxy (Nginx)
Set up Nginx as a reverse proxy to route external traffic to Fiber (`8080`) and SSL configuration (Let's Encrypt):
```nginx
server {
    listen 8443 ssl;
    server_name api.yourcompany.com;

    ssl_certificate /etc/letsencrypt/live/api.yourcompany.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/api.yourcompany.com/privkey.pem;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```
