# Security Policy

## Supported Versions

Security fixes are provided for the latest minor release of Synkgo.

| Version | Supported |
| --- | --- |
| `0.1.x` | :white_check_mark: |

## Reporting a Vulnerability

If you discover a security vulnerability in Synkgo — such as credential exposure, SQL injection, or data masking bypasses — please **do not open a public GitHub issue**.

Instead, please report it privately using **GitHub Security Advisories** (`Security` -> `Report a vulnerability` on this repository), or contact the maintainer directly.

Please include:
- A clear description of the vulnerability and its potential impact
- Steps to reproduce or a minimal proof of concept
- Affected Synkgo version(s)

We will acknowledge receipt within 72 hours and work with you on a coordinated fix and disclosure timeline.

## Security Best Practices for Users

- Always use a **read-only (`SELECT`)** MySQL user for `database_source`.
- Avoid storing plaintext passwords in `synkgo.json`; prefer `SYNKGO_SOURCE_PASSWORD` and `SYNKGO_DEST_PASSWORD`.
- Keep `synkgo*.json` files out of version control (`.gitignore` excludes them by default) and restricted to `0600` permissions.
- Run `synkgo sync --dry-run` before synchronizing unfamiliar environments.
