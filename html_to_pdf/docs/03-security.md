# 03 - Security Architecture

The project utilizes a Defense-in-Depth security model to protect system components from vulnerabilities introduced during dynamic document rendering.

---

## 1. SSRF Hardening
Playwright Chromium must fetch assets (CSS, images, fonts) defined in external HTML code. The following protections are enforced on the network layer:
- **Allowed Schemes**: Only `http://` and `https://` schemas are allowed. All other schemas (such as `ftp://`, `gopher://`, `file://`) are blocked. *A temporary local workspace path is explicitly whitelisted for `file://` scheme.*
- **IP Range Validation**: Before resolving a request, DNS lookup matches the IP address.
  - Local addresses (`127.0.0.1`), private ranges (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`), Cloud Metadata (`169.254.169.254`), and link-local IPv6 addresses are blocked.
  - DNS resolution occurs on every redirect step to prevent **DNS Rebinding** attacks.

---

## 2. Redirect Protection
- **Max Redirects**: Followed redirects are capped at **5**. Any redirects exceeding this limit will abort the rendering pipeline.
- **Redirect Loops**: Loop paths are detected dynamically and blocked instantly.

---

## 3. Asset Download Limits
To prevent CPU lockups and Out-Of-Memory (OOM) situations (DoS attacks):
- **Max Asset Size**: A single external file (e.g. image, stylesheet) must not exceed **10 MB**.
- **Max Cumulative Size**: Total size of downloaded assets is capped at **50 MB**.
- **Max File Count**: A maximum of **20** external resources can be downloaded per page render.

---

## 4. SVG and Font Policies
- **SVG Blocking**: External SVG resources are fully blocked. SVG elements can run malicious inline scripts under the browser context (XSS), hence they are restricted.
- **Font Restriction**: Only assets originating from an approved list of Google Fonts domains (`fonts.googleapis.com` and `fonts.gstatic.com`) are allowed. Other fonts are blocked.

---

## 5. ZIP Archive Security (ZIP Bomb Prevention)
- **Signature Check**: Uploaded archives are inspected against common ZIP magic signatures (`PK\x03\x04`, `PK\x05\x06`, etc.).
- **Path Traversal Avoidance**: Extracted files must resolve inside the workspace directory. File names containing path segments like `../` or absolute links are blocked.
- **Decompression Bounds**: Decompression aborts if any file exceeds **10 MB**, the total unzipped size exceeds **50 MB**, or the file count exceeds **100**.
- **Compression Ratio**: Ratio of uncompressed to compressed size is capped at 100x (preventing highly compressed sparse file attacks).
