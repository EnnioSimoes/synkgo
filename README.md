<div align="center">

# Synkgo

![Synkgo Logo](./synkgo-logo-2.png)

**Fast, concurrent MySQL table synchronization CLI with built-in PII anonymization.**

[![CI & Release](https://github.com/EnnioSimoes/synkgo/actions/workflows/ci.yml/badge.svg)](https://github.com/EnnioSimoes/synkgo/actions/workflows/ci.yml)
[![Latest Release](https://img.shields.io/github/v/release/EnnioSimoes/synkgo)](https://github.com/EnnioSimoes/synkgo/releases)
[![Go Version](https://img.shields.io/github/go-mod/go-version/EnnioSimoes/synkgo)](https://go.dev/)
[![Go Report Card](https://goreportcard.com/badge/github.com/EnnioSimoes/synkgo)](https://goreportcard.com/report/github.com/EnnioSimoes/synkgo)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)

</div>

---

**Synkgo** is a command-line tool written in Go to copy and synchronize tables between two MySQL databases that share the same schema. It is designed to safely bring realistic datasets from **production** into **staging or development** environments with high throughput, reliability, and on-the-fly data anonymization (LGPD / GDPR friendly).

## Why Synkgo?

- **Concurrent Worker Pool:** Synchronize multiple tables in parallel using configurable goroutines (`--workers`) with live progress bars.
- **Built-in Data Masking (LGPD / GDPR):** Anonymize sensitive columns (`name`, `company`, `email`, `cpf`, `cnpj`) in memory before writing to the destination — preserving `SQL NULL` values and original formatting.
- **Safe by Default:** Supports `--dry-run` previews, read-only source credentials, environment variable passwords, `0600` config permissions, explicit `TRUNCATE` confirmation prompts (`y/N`), and graceful cancellation on `Ctrl+C`.
- **High-Throughput Batch Writes:** Uses dedicated per-table connections (isolating `SET FOREIGN_KEY_CHECKS` per session) and configurable multi-row `INSERT` batches (`--batch-size`) that respect MySQL placeholder limits.
- **Resilient Execution:** Automatic retries with exponential backoff (`--retries`) for transient database or network errors.
- **Multi-Environment Ready:** Manage `synkgo-dev.json`, `synkgo-hml.json`, or custom config files effortlessly with auto-discovery and interactive selection.

---

## How It Works

![Synkgo Pipeline](./docs/synkgo-pipeline.jpg)

1. **Validation & Safety:** Loads `synkgo.json` (with optional password injection via environment variables), validates table names and masking rules, and displays an explicit warning with confirmation (`y/N`) before truncating any destination table.
2. **Dry-Run Preview (`--dry-run`):** Simulates the sync by counting rows in both source and destination databases and listing columns to be masked, without modifying any data.
3. **Concurrent Execution (Worker Pool):** Copies multiple tables concurrently via a configurable worker pool (`--workers`), displaying real-time progress and automatically retrying transient failures with exponential backoff (`--retries`).
4. **In-Memory Anonymization:** Replaces sensitive data (`name`, `company`, `email`, `cpf`, `cnpj`) in memory prior to insertion, generating mathematically valid Brazilian **CPF** and **CNPJ** numbers while preserving `NULL` values and punctuation.
5. **Optimized Batch Writes:** Acquires a dedicated connection per table (scoping `SET FOREIGN_KEY_CHECKS = 0` safely to that session) and writes rows in configurable batches (`--batch-size`).

---

## Installation

### Download Pre-Built Binaries (Recommended)

Download the latest binary for **Linux**, **macOS**, or **Windows** (`amd64` / `arm64`) from the [GitHub Releases](https://github.com/EnnioSimoes/synkgo/releases) page, along with `SHA256SUMS.txt` for checksum verification.

### Install with Go

Requires **Go 1.24+**:

```bash
go install github.com/EnnioSimoes/synkgo@latest
```

### Build from Source

```bash
git clone https://github.com/EnnioSimoes/synkgo.git
cd synkgo
go build -o synkgo .
```

---

## Quick Start

### 1. Initialize Configuration

Create a `synkgo.json` file (automatically saved with `0600` permissions) using either method:

```bash
# Option A: Generate a complete template (including masking examples) to edit directly
synkgo config template
# Or preview the template in your terminal without writing a file:
synkgo config template --stdout

# Option B: Interactive setup wizard (masks password input and lets you select tables)
synkgo init
```

### 2. Inspect Saved Configuration

View source/destination settings (with passwords masked as `********`), selected tables, and masking rules:

```bash
synkgo config
```

### 3. List or Re-Select Tables

```bash
# List source tables, destination tables, and matching tables
synkgo tables

# Open the interactive selector to update tables in synkgo.json
synkgo tables --select
```

### 4. Preview Before Running (`--dry-run`)

**Recommended before every first run:** inspects row counts in source and destination and displays which columns will be masked without truncating or writing anything:

```bash
synkgo sync --dry-run
```

### 5. Run the Synchronization

```bash
# Interactive mode (displays TRUNCATE warning and prompts for y/N confirmation)
synkgo sync --workers 4 --batch-size 500

# Override tables from the command line
synkgo sync --tables customers,orders,sales --workers 4

# Use named environments (synkgo-dev.json, synkgo-hml.json)
synkgo config template hml
synkgo sync dev --dry-run
synkgo sync hml --workers 4

# Use a custom config path and skip confirmation (e.g., CI/automation)
synkgo --config staging.json sync --workers 4 --yes
```

---

## Configuration (`synkgo.json`)

Full example of a `synkgo.json` file:

```json
{
  "database_source": {
    "host": "127.0.0.1",
    "port": "3306",
    "username": "readonly_user",
    "password": "",
    "database": "database_source"
  },
  "database_destination": {
    "host": "127.0.0.1",
    "port": "3306",
    "username": "dev_user",
    "password": "",
    "database": "database_destination"
  },
  "tables": [
    "clientes",
    "fornecedores",
    "pedidos"
  ],
  "masking": {
    "clientes": {
      "nome": "name",
      "email": "email",
      "cpf": "cpf"
    },
    "fornecedores": {
      "razao_social": "company",
      "cnpj": "cnpj"
    }
  }
}
```

### Data Masking Rules

| Rule | Generated Value | Example |
| --- | --- | --- |
| `name` | Plausible full name | `Mariana Ferreira` |
| `company` | Plausible company name | `Horizonte Tecnologia Ltda` |
| `email` | Unique synthetic email under safe `@example.com` domain | `lucas.silva.1482@example.com` |
| `cpf` | Mathematically valid Brazilian CPF (mod-11), preserving formatting | `482.193.705-14` or `48219370514` |
| `cnpj` | Mathematically valid Brazilian CNPJ (mod-11), preserving formatting | `38.914.520/0001-62` or `38914520000162` |

> `SQL NULL` values are always preserved as `NULL`.

---

## Environment Variables & Security Best Practices

To avoid storing plaintext passwords on disk, leave `"password": ""` in `synkgo.json` and pass credentials via environment variables:

```bash
export SYNKGO_SOURCE_PASSWORD="readonly_source_password"
export SYNKGO_DEST_PASSWORD="dev_destination_password"

synkgo sync --dry-run
```

### Security Checklist

- **Use a read-only (`SELECT`) user on the source database:** prevents accidental writes to production even if source and destination are swapped by mistake.
- **Never commit `synkgo.json`:** configuration files are listed in `.gitignore` and created with `0600` permissions.
- **Always run `--dry-run` first:** verify the destination `host:port/database` printed in the warning before confirming `TRUNCATE`.
- **Safe cancellation:** pressing `Ctrl+C` cancels the `context.Context` and cleanly stops active workers.

---

## Command & Flag Reference

### Global Flags

| Flag | Short | Default | Description |
| --- | --- | --- | --- |
| `--env` | `-e` | *(empty)* | Select an environment config named `synkgo-<env>.json` (e.g., `--env hml` -> `synkgo-hml.json`) |
| `--config` | — | `synkgo.json` | Explicit path to a JSON configuration file |

> If neither `--env` nor `--config` is provided and `synkgo.json` does not exist, Synkgo automatically discovers `synkgo-*.json` files in the current directory (uses it directly if one is found, or opens an interactive selector if multiple exist).

### Subcommands

| Command | Description |
| --- | --- |
| `synkgo init [env]` | Interactively create `synkgo.json` (or `synkgo-<env>.json`) and select tables |
| `synkgo config [env]` | Display current configuration (with masked passwords and masking rules) |
| `synkgo config list` | List all `synkgo.json` and `synkgo-*.json` files in the current directory |
| `synkgo config template [env]` | Generate a complete template file (`-f`/`--force` overwrites, `--stdout` prints to terminal) |
| `synkgo tables [env]` | List source, destination, and matching tables (`-s`/`--select` to choose interactively) |
| `synkgo sync [env]` | Run concurrent table synchronization using `synkgo.json` or `synkgo-<env>.json` |
| `synkgo --version` | Print the installed Synkgo version |

### `synkgo sync` Flags

| Flag | Short | Default | Description |
| --- | --- | --- | --- |
| `--workers` | `-w` | `4` | Number of concurrent worker goroutines |
| `--batch-size` | `-b` | `500` | Number of rows per batch `INSERT` |
| `--retries` | `-r` | `3` | Automatic retries per table with exponential backoff |
| `--tables` | `-t` | *(from config)* | Comma-separated list of tables (overrides config file) |
| `--dry-run` | — | `false` | Preview row counts and masking rules without modifying the destination |
| `--yes` | `-y` | `false` | Skip the `y/N` confirmation prompt (useful for CI/automation) |

---

## Development & Testing

```bash
# Run unit tests with race detector
go test -race -v ./...

# Run static analysis
go vet ./...

# Run end-to-end integration tests (requires MySQL via Docker Compose)
docker compose up -d
go test -tags=integration -race -v ./internal/engine
```

Continuous Integration runs automatically via [`.github/workflows/ci.yml`](./.github/workflows/ci.yml), executing `go vet`, unit tests with `-race`, MySQL 8 integration tests, cross-platform binary builds (Linux, macOS, Windows), and automated GitHub Releases on version tags (`v*`).

---

## Contributing

Contributions are welcome! Please read our [Contributing Guide](./CONTRIBUTING.md) and [Code of Conduct](./CODE_OF_CONDUCT.md) before opening an issue or pull request.

## Security

If you discover a security vulnerability, please review our [Security Policy](./SECURITY.md) for responsible disclosure instructions.

## License

This project is licensed under the [MIT License](./LICENSE).
