# Changelog

All notable changes to **Samba Control** are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- **SSH Agent Integration (Windows OpenSSH Agent & PuTTY Pageant):** Added `ssh-agent` authentication (`internal/sshclient`) supporting the Windows OpenSSH Agent named pipe (`\\.\pipe\openssh-ssh-agent`), PuTTY Pageant (`WM_COPYDATA` / shared memory), and Unix `SSH_AUTH_SOCK` while keeping strict `known_hosts` verification before authentication; added profile sign-in selection (`useSshAgent`), a live `SSHAgentStatusBanner` in profile and connection dialogs, sidebar Quick Connect, Tray Quick-Mount support, and localized agent error codes (`ssh-agent-unavailable`, `ssh-agent-no-keys`).
- **Security Wiki Section & GitHub Community Documentation:** Added a dedicated *Security* Wiki section (`#ssh-auth` & `#ssh-security`) comparing all sign-in methods, explaining SSH Agent benefits, and providing step-by-step PowerShell/Linux guides for creating, deploying, loading, and revoking SSH keys; added a *Contributing & Policies* Wiki section (`#community`), GitHub Issue/PR templates (`.github/ISSUE_TEMPLATE/`, `PULL_REQUEST_TEMPLATE.md`), `CONTRIBUTING.md`, `SECURITY.md` (with `docs/de/` mirrors and language switchers), and `CODE_OF_CONDUCT.md`.
- **Dark Mode (`System / Light / Dark`):** Added a CSS-token-based light/dark color scheme across the React UI (`frontend/src/style.css`, `App.css`), persistent `theme` preference in `app-settings.json` with a *Language & appearance* selector, native Wails Windows titlebar & startup background synchronization (`WindowSetDarkTheme` / `WindowSetLightTheme` / `WindowSetSystemDefaultTheme` with zero white flash), and a matching theme toggle with FOUC prevention on the GitHub Pages site (`docs/`).
- **Windows System Tray, Autostart & Quick-Mount Menu:** Added a native Win32 system tray icon (`internal/tray`) with an upward-opening context menu (`TPM_BOTTOMALIGN`), live active-drive status (`WNetOpenEnumW`), *Open in Explorer*, and *Disconnect* (with compact force-detach confirmation for open files); non-secret share/mount history (`quick-mount.json`) and a fixed-size compact Quick-Mount dialog (`580×760`, resize/maximize disabled) supporting automatic and inline SSH/sudo share & user discovery, guest mode, and Error 1219 session cleanup; user-scoped Windows startup registration (`HKCU\...\Run`, launching minimized in the tray and synced live with App Settings); an opt-in installer autostart task and automatic **Samba Control Updater** mode that skips setup tasks on upgrade; graceful shutdown signaling (`SambaControl_RequestShutdown` / `WM_ENDSESSION`) so updates and uninstalls close tray-minimized instances cleanly; single-instance window activation; and *Minimize to system tray on close* with unsaved-changes confirmation.

## [1.1.0] - 2026-12-29

### Added
- **Non-Root SSH `sudo` Support:** Manage Samba servers where direct `root` SSH login is disabled using passwordless `sudo` or a session-only in-memory `sudo` password, backed by a persistent elevated shell, single-roundtrip host probe, direct-`root` login security warning banner, and optional user/group descriptions.
- **Server Profile Editing & 3-Way Auth Selector:** Edit existing server profiles (display name, host, port, SSH user, authentication method) and choose between *Ask on connect*, *SSH password (DPAPI)*, or *Private SSH key* directly when creating or editing profiles, alongside full-width sidebar profile names with hover/focus action reveal.
- **Windows Network Drive Error 1219 Cleanup:** Targeted per-server cleanup of stale Windows SMB / `IPC$` sessions via `WNetOpenEnumW` / `WNetCancelConnection2W` (with `CONNECT_UPDATE_PROFILE` for mapped drive letters, leaving other servers untouched), automatic `IPC$` cleanup when disconnecting the last mapped drive for a server, one-click session cleanup & retry on Error 1219, and automatic preselection when only one Samba user is allowed on a share.
- **Share Disk Usage & Configurable Storage Units:** Best-effort filesystem capacity display (`df -kP`) with usage progress bar directly in the Shares list, plus persistent App Settings to choose between Binary (`KiB/MiB/GiB/TiB`, base 1024), Decimal (`KB/MB/GB/TB`, base 1000), or Classic (`KB/MB/GB/TB`, base 1024) unit systems and automatic or fixed unit scaling.
- **Explicit App Settings Save & Unsaved-Changes Guard:** App Settings now require clicking *Save* with toast feedback, and both App Settings and Server Settings (`00-global.conf`) display a tab-bar *Unsaved changes* badge and prompt to save, discard, or cancel before navigating away or closing the window (`X` / `Alt+F4` via Wails `OnBeforeClose`).
- **Trademark Policy & Versioned Documentation:** Added `TRADEMARK.md` and a versioned GitHub Pages landing page & Wiki (`docs/`).
- **Automatic SELinux Context Management (`samba_share_t`):** Detects SELinux mode and missing `semanage`/`restorecon` (`policycoreutils-python-utils`) during host check & onboarding, safely applies persistent `samba_share_t` rules (with space/regex escaping, exact-literal override for base-policy paths like `/srv`, protected system-path guards, `restorecon -FRv`, and post-apply verification) when creating/editing shares, and adds SELinux context verification + 1-click fix to share access checks.
- **System & Status Tab & Opt-In Firewall Management (`firewalld` / `ufw`):** Moved the 3×3 Host Check (including Privilege Mode, POSIX ACLs, and SELinux) and a new dedicated Firewall card into a separate *System & Status* tab so Shares/Users/Groups remain uncluttered, with strict opt-in allow/decline/remove controls for Samba in `firewalld` and `ufw`.
- **Fast SMB Port-445 Reachability Precheck:** Checks TCP port 445 with a 4-second timeout before Windows `WNetAddConnection2W` so blocked firewalls or offline servers fail fast with a clear localized error instead of hanging.
- **Share Convenience Toggles & Server-Wide Defaults:** Added plain-language collapsible share toggles for Recycle Bin (`vfs_recycle` with custom folder name, temp-file exclusion, and Explorer folder hiding), macOS / Time Machine (`vfs_fruit`), hidden shares (`browseable = no`), visible dot files (`hide dot files = no`), OS clutter blocking (`veto files` + `delete veto files = yes`, preserving custom VFS/veto/hide rules and macOS AppleDouble files), and per-share read-only guest access (`guest ok = yes`, including passwordless guest mapping in the *Add Network Drive* dialog), along with a dedicated *Convenience Options* Server Settings sub-tab for per-server defaults.
- **Improved Samba Server Logs & Log Level Configuration:** Added selectable log sources in Server Settings (*Automatic*, *systemd-journald* supporting `smbd`/`nmbd`/`smb`/`nmb`, *Primary Samba log*, and *Client logs (%m)*), automatic discovery of per-client log files (excluding internal Samba daemon logs and marking 0-byte logs with a localized hint), live text and severity filtering with filtered `.log` download, and a structured `log level` selector (`0`–`3`) in Server Configuration.
- **Samba Backup History, 1-Click Rollback, SHA-256 Deduplication & Table Pagination:** Added a dedicated *Backups* Server Settings sub-tab listing `/etc/samba/backups` grouped by transaction snapshot (`snapshotId`), multi-file green/red diff previews, atomic multi-file 1-click rollback with confirmation and share-change warnings, snapshot deletion, automatic post-transaction SHA-256 snapshot deduplication, reusable `TablePagination` across all five tables, and *System & Status* moved to the first tab and default landing view.
- **Refreshed v1.1.0 Documentation & Screenshots:** Added 26 updated DE/EN screenshots under `docs/assets/v1.1.0/`, refreshed `README.md`, `docs/de/README.md`, `docs/screenshots.md`, `docs/de/screenshots.md`, and updated the GitHub Pages landing page and versioned Wiki (`docs/index.html`, `docs/wiki.html`, `versions.js`).

### Fixed
- **App Settings 2-Column Layout:** Grouped App Settings cards into independent vertical columns so uneven card heights no longer leave large vertical gaps.
- **Drop-in End-Marker & Trailing Newline Handling:** Ensured updated share drop-ins always end with a newline and `readDropInFiles` separates entries with a leading newline before `@@END@@`, preventing `@@END@@` from leaking into the last directive of a drop-in.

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

[Unreleased]: https://github.com/Nexus633/SambaControl/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/Nexus633/SambaControl/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/Nexus633/SambaControl/releases/tag/v1.0.0
