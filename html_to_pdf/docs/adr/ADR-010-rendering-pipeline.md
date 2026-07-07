# ADR-010 - Rendering Pipeline Orchestration

## Context
Compiling HTML inputs to target PDFs involves sequential stages: validation, workspace mapping, archive unpacking, target load tracking, network filters, and serializing outputs. Orchestrating these stages is critical to avoid resource leaks.

## Decision
We implemented a rigid **Rendering Pipeline**:
1. **Validation & Preparation**: Restricts file sizes and mounts clean temp workspaces.
2. **Context Isolation**: Spawns isolated browser contexts and pages from the browser pool.
3. **Network Interception**: Analyzes assets and enforces security rules (SSRF, size bounds).
4. **Rendering**: Monitors document loads until `Networkidle` and outputs the PDF byte stream.
5. **Clean up**: Erases temp workspaces and closes active contexts using robust defer blocks.

## Consequences
- Clean execution pathways, isolating failures.
- Guaranteed cleanup of temp folders and browser context pools even if steps fail midway.
