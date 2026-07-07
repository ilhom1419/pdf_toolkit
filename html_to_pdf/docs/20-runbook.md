# 20 - Operations Runbook

This operations guide outlines immediate mitigation steps for production alerts and system failures.

---

## 1. Outage: Redis Cache Service Down
- **Symptom**: API returns HTTP 500 errors on authentication or rate limiting. Workers fail to pull asynchronous tasks.
- **Diagnostics**:
  ```bash
  docker-compose ps
  docker logs pdf_api_redis
  ```
- **Mitigation Steps**:
  1. Restart the Redis container:
     ```bash
     docker-compose restart redis
     ```
  2. If the memory footprint is 100%, flush transient rate limit keys:
     ```bash
     redis-cli FLUSHDB
     ```
  3. Verify connection status in API logs: `docker logs pdf_api_service`.

---

## 2. Outage: PostgreSQL Database Down
- **Symptom**: API fails to save jobs or authenticate API keys. Schema queries return connection failures.
- **Diagnostics**:
  ```bash
  docker logs pdf_api_db
  ```
- **Mitigation Steps**:
  1. Restart the database service:
     ```bash
     docker-compose restart db
     ```
  2. Check for lock contentions: Connect to DB and query active processes:
     ```sql
     SELECT pid, age(clock_timestamp(), query_start), query, state FROM pg_stat_activity WHERE state != 'idle';
     ```
  3. If database disk space is full, expand the mounted server volume size.

---

## 3. Incident: Asynq Background Worker Dead
- **Symptom**: Asynchronous jobs remain stuck in `pending` or `processing` states forever. Webhooks are not sent.
- **Diagnostics**:
  Check for active worker threads in application logs:
  ```bash
  docker logs pdf_api_service | grep "background worker"
  ```
- **Mitigation Steps**:
  1. Restart the API container to re-trigger the worker daemon:
     ```bash
     docker-compose restart api
     ```
  2. Ensure Redis queue structures are healthy: inspect queue length via Prometheus metrics (`pdf_queued_jobs`).

---

## 4. Incident: High CPU Load (>95%)
- **Symptom**: Response latency spikes. Requests trigger HTTP gateway timeouts.
- **Diagnostics**:
  Identify resource-heavy processes:
  ```bash
  docker stats
  ```
- **Mitigation Steps**:
  1. If Playwright processes are hung, check for zombie Chromium instances:
     ```bash
     docker exec -it pdf_api_service pkill -f chromium
     ```
  2. Reduce `BROWSER_POOL_SIZE` in the `.env` configuration file to free up memory cores, then restart the API.
  3. Scale up horizontally by deploying additional API nodes behind the load balancer.
