# 16 - Contribution Guide

We welcome contributions to improve the document engine.

---

## 1. Coding Standards
- **Go Syntax**: Code must pass `go fmt` and `go vet` checks.
- **Architecture Integrity**: Keep layers isolated. The domain and usecase layers must remain free of framework dependencies.
- **Link Integrity**: All files or code references mentioned in comments or markdown files should use standard github-style links (e.g. `[types.go](file:///...)`).

---

## 2. Pull Request Workflow
1. Fork the project and create a new feature branch:
   ```bash
   git checkout -b feature/cool-new-feature
   ```
2. Commit your changes and run the test suite:
   ```bash
   go test -v ./...
   ```
3. Commit and push your changes:
   ```bash
   git commit -m "feat: add cool feature with tests"
   git push origin feature/cool-new-feature
   ```
4. Open a Pull Request against the main repository.

---

## 3. Linters & Hooks
All Pull Requests trigger automated CI/CD checks:
- GolangCI-Lint checks.
- Unit and Integration tests.
- Docker image building validation.
