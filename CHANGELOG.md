# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-12-07

### Added
- Concurrent worker pool sync engine (`--workers`) with live progress bars and graceful `Ctrl+C` cancellation.
- Configurable batch `INSERT` writes (`--batch-size`) with dedicated per-table connections isolating `SET FOREIGN_KEY_CHECKS`.
- Automatic retries with exponential backoff (`--retries`) for transient database failures.
- Built-in in-memory PII data masking (`name`, `company`, `email`, `cpf`, `cnpj`) preserving `SQL NULL` values and Brazilian CPF/CNPJ formatting.
- Safe `--dry-run` mode to preview source/destination row counts and masking rules before modifying data.
- Explicit `TRUNCATE` warning with interactive `y/N` confirmation (and `--yes` flag for CI/automation).
- Multi-environment configuration support (`synkgo.json`, `synkgo-<env>.json`, `--env`, `--config`, auto-discovery, and `synkgo config list`).
- Configuration template generator (`synkgo config template`) and interactive setup wizard (`synkgo init`, `synkgo tables --select`).
- Environment variable support for database passwords (`SYNKGO_SOURCE_PASSWORD`, `SYNKGO_DEST_PASSWORD`) and `0600` file permissions.
- Unit tests with `-race` detector, MySQL 8 integration tests, and GitHub Actions CI & cross-platform release pipeline.
