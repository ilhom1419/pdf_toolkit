# 07 - HTML → PDF Rendering Engine

Dynamic document rendering uses **Playwright Chromium** under the hood.

---

## 1. Why Playwright?
Traditional solutions like `wkhtmltopdf` (WebKit) are deprecated, unmaintained, and cannot execute modern CSS layouts (Grid, Flexbox), custom web fonts, or reactive JavaScript. Playwright spins up Chrome instances, assuring pixel-perfect output matching user expectations.

---

## 2. Browser Pool Management
Spawning a fresh Chromium process per render (cold start) is computationally expensive, taking 1.5 to 2.5 seconds, and can easily overwhelm the host machine.
To optimize runtime, we implement a **Browser Pool**:
- During startup, `BROWSER_POOL_SIZE` Chromium processes are spun up and kept warm in memory.
- Incoming render requests acquire a browser via a Round-Robin pattern.
- The worker creates a lightweight, isolated **Browser Context** (`browser.NewContext()`). This prevents cookie, cache, or state leaks between jobs.
- Once rendered, the context closes, and the browser process is recycled.

---

## 3. Rendering Pipeline
1. **Workspace Setup**: Creates a dedicated temporary directory (`/tmp/pdf-render-*`) and extracts raw HTML or ZIP archives.
2. **Navigation**: Directs Playwright page object to the local file URL: `page.Goto("file:///...")`.
3. **Wait Hook**: Block-waits until `WaitUntilStateNetworkidle` triggers, ensuring web assets, scripts, and fonts load.
4. **PDF Output**: Serializes the page layout (margins, orientations, dimensions) into binary PDF streams.
