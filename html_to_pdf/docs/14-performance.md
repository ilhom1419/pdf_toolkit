# 14 - Performance & Scalability

The API is built to process hundreds of concurrent HTML to PDF renders.

---

## 1. Zero-Allocation & FastHTTP
- **Fiber Engine**: Fiber sits on top of `fasthttp`, Go's fastest HTTP implementation, which minimizes memory allocation cycles.
- **Connection Pools**: Database (pgxpool) and Redis clients maintain open connection pools to eliminate TCP handshake latency.

---

## 2. Resource Containment
- **Lightweight Contexts**: Chromium sessions avoid launching a browser per task, opting to create light **Browser Contexts** which reduces memory consumption up to 10x.
- **Automatic Garbage Disposal**: Temporary directories (`/tmp/pdf-render-*`) are deleted as soon as rendering finishes using `defer os.RemoveAll()`.

---

## 3. Horizontal Scaling
Scaling the service is trivial:
- PDF files are sent to **S3 storage**, allowing API nodes to remain completely stateless.
- **Redis Queue** handles scheduling. Multiple worker instances can connect to the shared Redis instance to pull tasks in parallel.
- A **Load Balancer** (e.g. Nginx or HAProxy) routes incoming requests across the API cluster nodes.
