# Changelog

All notable changes to **Samba Control** are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- **Non-Root SSH `sudo` Support:** Manage Samba servers where direct `root` SSH login is disabled using passwordless `sudo` or a session-only in-memory `sudo` password, backed by a persistent elevated shell, single-roundtrip host probe, direct-`root` login security warning banner, and optional user/group descriptions.
- **Server Profile Editing & 3-Way Auth Selector:** Edit existing server profiles (display name, host, port, SSH user, authentication method) and choose between *Ask on connect*, *SSH password (DPAPI)*, or *Private SSH key* directly when creating or editing profiles, alongside full-width sidebar profile names with hover/focus action reveal.
- **Windows Network Drive Error 1219 Cleanup:** Targeted per-server cleanup of stale Windows SMB / `IPC$` sessions via `WNetOpenEnumW` / `WNetCancelConnection2W` (with `CONNECT_UPDATE_PROFILE` for mapped drive letters, leaving other servers untouched), automatic `IPC$` cleanup when disconnecting the last mapped drive for a server, one-click session cleanup & retry on Error 1219, and automatic preselection when only one Samba user is allowed on a share.
- **Share Disk Usage & Configurable Storage Units:** Best-effort filesystem capacity display (`df -kP`) with usage progress bar directly in the Shares list, plus persistent App Settings to choose between Binary (`KiB/MiB/GiB/TiB`, base 1024), Decimal (`KB/MB/GB/TB`, base 1000), or Classic (`KB/MB/GB/TB`, base 1024) unit systems and automatic or fixed unit scaling.
- **Explicit App Settings Save & Unsaved-Changes Guard:** App Settings now require clicking *Save* with toast feedback, and both App Settings and Server Settings (`00-global.conf`) display a tab-bar *Unsaved changes* badge and prompt to save, discard, or cancel before navigating away or closing the window (`X` / `Alt+F4` via Wails `OnBeforeClose`).
- **Trademark Policy & Versioned Documentation:** Added `TRADEMARK.md` and a versioned GitHub Pages landing page & Wiki (`docs/`).

## [1.0.0] - 2026-12-27

Initial public release of **Samba Control** — a native Windows desktop application (Go / Wails + React) for managing Linux Samba servers over SSH.

### Added
- **Server Profiles & Quick Connect:** Store multiple server profiles locally with password or private SSH key authentication, quick connect, and optional Windows DPAPI-encrypted password storage (automatically cleaned up along with server settings when a profile is removed).
- **Strict SSH Host-Key Verification:** Interactive fingerprint confirmation for unknown or changed SSH host keys in `known_hosts` (supporting hashed `|1|` entries, preserving `@cert-authority`, and rejecting `@revoked` keys).
- **Server Check & Guided Onboarding:** Read-only inspection of OS, Samba version, configuration, systemd services, and required tools, generating a reviewable setup plan before installing packages or creating `/etc/samba/smb.d` and `/etc/samba/backups`.
- **Transactional Share Management:** Create, edit, and delete shares as isolated drop-in files with automatic backups, `testparm -s` validation, Samba reload, automatic rollback on error, POSIX ACL permission setup, and a built-in directory browser supporting folders with spaces.
- **Samba User & Group Management:** List, create, delete, and update passwords for Samba accounts (automatic `nologin` Linux account creation when missing, closing active SMB sessions before destructive actions), plus Linux group and membership management.
- **Global Configuration & Diagnostics:** Structured and raw `00-global.conf` editor, live Samba logs (`journald` or `log.smbd` fallback), and active SMB connections viewer (`smbstatus -j`).
- **Windows Network Drive Mapping:** Mount SMB shares to free Windows drive letters via Win32 `WNetAddConnection2W`, safely detach drives with confirmed force-detach for open files, decode OEM/CP850 console output, and display native Windows notifications.
- **Auto-Updater & Changelog Modal:** Optional automatic GitHub Release update check and background download with SHA-256 checksum & PE executable verification, a formatted Markdown Changelog modal, and one-click restart into the installer.
- **Backup & Localization:** Native Windows Explorer JSON backup export/import (profiles, settings, and app logs without secrets), full English and German UI with localized backend messages, and production build automation (`Build.ps1` with Inno Setup installer and `checksums.txt`).

### Security
- Credentials, passphrases, and private keys are never written to plaintext logs, backups, profiles, or command-line arguments (`pdbedit`/`smbpasswd` receive passwords exclusively via `stdin`).
- Strict input validation and POSIX `shellQuote` escaping for all remote commands, path traversal and `%` variable-expansion guards, and HTTPS-only verified update downloads.

[Unreleased]: https://github.com/Nexus633/SambaControl/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/Nexus633/SambaControl/releases/tag/v1.0.0
