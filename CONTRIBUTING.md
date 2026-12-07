# Contributing to Synkgo

Thank you for your interest in contributing to **Synkgo**! We welcome bug reports, feature suggestions, documentation improvements, and pull requests from the community.

## Code of Conduct

By participating in this project, you agree to abide by our [Code of Conduct](./CODE_OF_CONDUCT.md).

---

## How to Contribute

### Reporting Bugs

Before opening a bug report, please search existing [issues](https://github.com/EnnioSimoes/synkgo/issues) to avoid duplicates. When filing a new report, use the **Bug Report** template and include:

- Synkgo version (`synkgo --version`)
- Go version and OS/architecture
- MySQL version (source and destination)
- Steps to reproduce and expected vs. actual behavior

### Suggesting Features

Open an issue using the **Feature Request** template describing the use case, proposed CLI UX or configuration changes, and why it benefits Synkgo users.

---

## Development Setup

### Prerequisites

- **Go 1.24+**
- **Docker & Docker Compose** (optional, required for running MySQL integration tests locally)

### Clone & Build

```bash
git clone https://github.com/EnnioSimoes/synkgo.git
cd synkgo
go build -o synkgo .
```

### Running Tests

```bash
# Static analysis
go vet ./...

# Unit tests with race detector
go test -race -v ./...

# Integration tests against MySQL 8
docker compose up -d
go test -tags=integration -race -v ./internal/engine
```

---

## Pull Request Process

1. Fork the repository and create a feature branch from `main`:
   ```bash
   git checkout -b feat/your-feature-name
   ```
2. Follow standard Go formatting (`gofmt -s -w .`) and keep changes focused and well-tested.
3. Ensure `go vet ./...` and `go test -race ./...` pass locally.
4. Update `README.md` or relevant documentation if you add or change flags, commands, or masking rules.
5. Follow [Conventional Commits](https://www.conventionalcommits.org/) for commit messages (e.g., `feat:`, `fix:`, `docs:`, `test:`, `refactor:`).
6. Open a Pull Request against `main` using the PR template and link any related issues.

Thank you for helping make Synkgo better!
