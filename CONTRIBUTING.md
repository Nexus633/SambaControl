# Contributing to Samba Control

**English** · **[Deutsch](docs/de/CONTRIBUTING.md)**

Thank you for your interest in contributing to **Samba Control**! Bug reports, feature ideas, documentation/Wiki improvements, translations, and pull requests are all welcome (in **English** or **German**).

---

## Ways to Contribute

- **Report bugs & suggest features:** Use our GitHub Issue templates (`.github/ISSUE_TEMPLATE/`). Please check the [Wiki](https://nexus633.github.io/SambaControl/wiki.html) and [ROADMAP.md](ROADMAP.md) first.
- **Documentation & translations:** Keep UI texts synchronized across `frontend/src/lang/de.json` and `frontend/src/lang/en.json`, and Wiki strings across `docs/wiki.html` and `docs/assets/lang/i18n.js`.
- **Code contributions:** Fork the repository, create a feature/fix branch from **`dev`**, and open a Pull Request targeting **`dev`**.

---

## Development Setup

See [DEVELOPMENT.md](DEVELOPMENT.md) for prerequisites, project layout, and build instructions (`wails dev`, `wails build`, `Build.ps1`).

### Commit Style

Please follow **Conventional Commits**, e.g.:
- `feat(ssh): add SSH agent authentication`
- `fix(networkdrive): handle Error 1219 cleanup`
- `docs(wiki): document SSH key setup and revocation`

---

## Architecture, Security & Code Rules

All code changes must follow [AGENTS.md](AGENTS.md). In summary:

- **Security first:**
  - Never log or persist plaintext passwords, passphrases, or private keys (local passwords use Windows DPAPI via `internal/credential`; remote passwords travel strictly via `stdin`; command output is sanitized with `redact(...)`).
  - Keep strict `known_hosts` verification enabled (`InsecureIgnoreHostKey` is forbidden).
  - Validate all user inputs and quote remote shell arguments with `shellQuote(...)`.
  - Always use Go's POSIX `path` package (never `path/filepath`) for remote Linux paths.
  - Keep Samba config edits transactional (`/etc/samba/backups`, `testparm -s`, reload, automatic rollback).
- **Modularity & 400-line limit:**
  - Keep every `.go`, `.ts`, `.tsx`, and test file **≤ 400 lines**. Split new features into focused domain modules.
  - Keep `main.go` and `internal/appcore/` as thin Wails bridges; domain logic belongs in `internal/<domain>/`.
  - Place all Go tests centrally in `tests/` (`package tests`, no `*_test.go` inside `internal/` or root) and avoid blind `t.Skip` gaps on Windows.
- **i18n:** Never hardcode visible UI strings; keep `frontend/src/lang/de.json` and `frontend/src/lang/en.json` in sync.

---

## Mandatory Checks Before Opening a PR

```sh
go test ./...
go vet ./...
cd frontend && npm test && npm run build
wails build
```

All checks must pass cleanly before review.
