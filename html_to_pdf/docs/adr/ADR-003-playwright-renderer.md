# ADR-003 - Playwright Chromium Renderer

## Context
Converting HTML layouts into PDF documents requires an engine. Alternatives like `wkhtmltopdf` (WebKit) are unmaintained and fail to render modern web assets, custom fonts, Flexbox, or grid designs. Other Go-native wrappers have limited HTML/CSS compatibility.

## Decision
We chose **Playwright Go (Chromium)** as our rendering engine. It runs the latest Google Chrome headless binary, assuring pixel-perfect document rendering.

## Consequences
- High-fidelity PDF output, executing modern styles, dynamic layouts, and web assets properly.
- Spawning Chromium is resource-heavy, demanding process containment strategies (like Browser Pooling).
