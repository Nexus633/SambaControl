# Security Policy

**English** · **[Deutsch](docs/de/SECURITY.md)**

## Supported Versions

| Version | Supported |
| :--- | :--- |
| `v1.1.x` (latest) | Yes |
| `v1.2.x` (`dev` / upcoming) | Yes |
| `< 1.1.0` | No |

---

## Reporting a Vulnerability

**Please do not report security vulnerabilities through public GitHub issues.**

Instead, report them privately using GitHub Security Advisories:
- **https://github.com/Nexus633/SambaControl/security/advisories/new**

Please include:
- A description of the vulnerability and potential impact
- Steps to reproduce or a minimal proof of concept
- Affected version(s) and environment details (Windows / Linux distribution)

You will receive an initial response as soon as possible, and we will coordinate disclosure once a fix is verified and released.

---

## Security Architecture Summary

Samba Control is designed around strict local and remote boundaries:
- **SSH Host-Key Verification:** Uses the local OpenSSH `known_hosts` file and blocks unknown or changed host keys until explicitly confirmed by the user.
- **No Plaintext Secrets:** Saved SSH passwords are encrypted per Windows user via DPAPI (`internal/credential`); SSH key passphrases and `sudo` passwords remain strictly in memory for the active session.
- **Safe Command Execution:** Remote inputs are validated and escaped via `shellQuote(...)`, Samba passwords are passed exclusively via `stdin`, and sensitive values are redacted from logs.
- **Transactional Samba Edits:** Configuration changes under `/etc/samba/smb.d/` create backups in `/etc/samba/backups/`, validate with `testparm -s`, and automatically roll back on failure.
- **Zero Telemetry:** Samba Control only communicates with your configured SSH/SMB hosts and optionally GitHub Releases for update checks.
