<div align="center">

[![Samba Control](icon/SambaControl.png)](icon/SambaControl.png)

# Samba Control

**Manage Linux Samba servers over SSH from a clean Windows desktop app.**

[![Latest Release](https://img.shields.io/github/v/release/Nexus633/SambaControl?style=flat-square&label=Release&color=2410c3)](https://github.com/Nexus633/SambaControl/releases)
[![Windows 10/11](https://img.shields.io/badge/Windows-10%201809%2B%20%7C%2011-0078D4?style=flat-square&logo=windows&logoColor=white)](https://github.com/Nexus633/SambaControl/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-2410c3?style=flat-square)](LICENSE)
[![GitHub Stars](https://img.shields.io/github/stars/Nexus633/SambaControl?style=flat-square&label=Stars&color=2410c3)](https://github.com/Nexus633/SambaControl/stargazers)
[![Sponsor](https://img.shields.io/badge/Sponsor-GitHub%20Sponsors-ea4aaa?style=flat-square&logo=githubsponsors&logoColor=white)](https://github.com/sponsors/Nexus633)

**English** · **[Deutsch](docs/de/README.md)** · **[Changelog](CHANGELOG.md)** · **[Roadmap](ROADMAP.md)** · **[Trademarks](TRADEMARK.md)**

</div>

---

## Overview

**Samba Control** is a lightweight Windows desktop application (Go / Wails + React) for managing Samba users, groups, shares, and Windows network drives on Linux servers over SSH—without manually editing `smb.conf` in a terminal.

![Samba Control Shares Overview](docs/assets/shares_en.png)

| Guided Server Onboarding | Windows Network Drives |
| :---: | :---: |
| ![Guided Onboarding](docs/assets/onboarding_clean_server_en.png)<br>*Reviewable setup plan for missing Samba packages & directories* | ![Map Network Drive](docs/assets/add_drive_en.png)<br>*Map SMB shares directly to Windows drive letters* |

| Structured Samba Configuration | Samba User Management |
| :---: | :---: |
| ![Samba Settings](docs/assets/settings_dashboard_en.png)<br>*Structured global `smb.conf` editor with `testparm` validation* | ![User Management](docs/assets/userlist_en.png)<br>*Manage Samba & Linux accounts without interactive shells* |

> **[View full screenshot gallery →](docs/screenshots.md)**

## Download

| Platform | Installer | Notes |
| :--- | :--- | :--- |
| **Windows x64** (10 1809+ / 11) | [Latest Windows Installer](https://github.com/Nexus633/SambaControl/releases/latest) | Standard installer (no local admin rights required). SHA-256 checksums (`checksums.txt`) are attached to every release. |

> **Note:** Currently, only the standard Windows installer is provided (no portable build yet).  
> **Windows SmartScreen:** Because the installer is not signed with a commercial code-signing certificate yet, Windows Defender SmartScreen may show a warning on first launch (*More info → Run anyway*). You can verify the file integrity using the `checksums.txt` SHA-256 hash attached to each release.

## Features

| Area | Description |
| :--- | :--- |
| **Server Profiles & Quick Connect** | Store multiple server profiles locally (name, host, port, SSH user). Authenticate via **password** or **private SSH key**, supporting both `root` and non-root SSH users with automatic `sudo` elevation (passwordless or session-only `sudo` password) and an optional direct-`root` login warning. Unknown or changed host keys require explicit fingerprint verification before any credentials are sent. |
| **Encrypted Passwords** | Optionally saved passwords are encrypted via **Windows DPAPI**, bound to your current Windows user account, and stored separately from the server profile. Removing a profile automatically cleans up its settings and saved password. |
| **Server Check & Guided Setup** | Read-only inspection covering OS, Samba version, configuration, services, and required commands. Missing components produce a **reviewable command plan** before any package is installed or service started. |
| **User Management** | List, create, delete, edit optional descriptions, and change passwords for Samba users. Missing Linux accounts are automatically created without an interactive SSH shell (and remain intact when deleting the Samba account). Active SMB sessions are closed before destructive updates. |
| **Group Management** | List regular groups and members, create new groups, manage optional local descriptions, add/remove users, and delete empty groups (provided they are not a user's primary group). |
| **Share Management & Network Drives** | Create, edit and delete shares using a built-in **folder browser** that can create missing subdirectories on the fly. Map shares directly to Windows drive letters (with safe detach and confirmed force-detach for open files). |
| **Safe Config Handling & Diagnostics** | Structured global `smb.conf` editor + raw view, automatic **backups**, `testparm` validation, Samba reload, and **automatic rollback** on failure—plus live Samba logs and active SMB connections. |
| **Updates, Backup & Localization** | Optional automatic GitHub Release update check & installer download with one-click restart, native Windows Explorer JSON backup export/import, localized local app logs, and **English / German** UI. |

### Non-Goals
- Not a replacement for Samba itself or Windows Explorer.
- Currently **not** included: advanced Windows ACL/NTFS permission management and Windows domain/account integration. File upload/download is intentionally not part of the app; use a network drive for that.
- Deleting a share removes only its Samba section; the share directory and its contents stay on the server.
- Deleting a local server profile never removes shares, users, or files on the server.

---

## Quick Start

1. **Download and run** the installer.
2. Launch **Samba Control** and create a server profile (nickname, host/IP, port `22`, SSH user).
3. **Connect** and verify the SSH host key fingerprint on first login.
4. Open **Server Check** to inspect prerequisites and run the guided setup if needed.
5. Manage your server via **Shares**, **Samba Users**, **Groups**, or **Server Settings**.

### Requirements

| Component | Requirement |
| :--- | :--- |
| **Client** | Windows 10 (version 1809+) or Windows 11 (64-bit) |
| **Server** | Linux server with SSH and Samba installed |
| **SSH Rights (Users/Groups)** | `root` or a non-root SSH user with `sudo` privileges to run `pdbedit`, `smbpasswd`, `groupadd`, `usermod`, `gpasswd`, and `groupdel` |
| **SSH Rights (Shares)** | `root` or `sudo` write access to Samba configuration, permission to reload Samba, and writable target directories |

---

## Security & Privacy

| Aspect | Implementation |
| :--- | :--- |
| **SSH Keys & `sudo`** | Private keys, key passphrases, and session `sudo` passwords are kept strictly in memory during the session and never written to disk. |
| **Saved Passwords** | Encrypted using **Windows DPAPI**—only decryptable by the same Windows user on the same machine. |
| **Telemetry & Network** | No credentials are ever transmitted elsewhere. Network calls are limited to your configured SSH server and (for update checks/downloads) the configured GitHub repository. |
| **Recommendation** | Use a dedicated SSH account with minimal required permissions for Samba administration. |

## Settings

- **General:** Language selection (EN/DE), special-share visibility, automatic or manual GitHub release updates, and native Explorer profile/settings backup export and import.
- **Logs:** Inspect, refresh, and clear localized local application log files.

---

## Build from Source

Built with **Wails** (Go backend, React/TypeScript frontend).

**Prerequisites:** Go, Node.js, npm, Wails CLI, and the Microsoft WebView2 Runtime (on Windows).

```sh
# Run in development mode
wails dev

# Production build (tests, stripped Wails binary, Inno Setup installer, checksums.txt)
.\Build.ps1 -Version 1.0.0

# Build Windows executable only
wails build
```

### Run Tests

```sh
# Backend (Go)
go test ./...
go vet ./...

# Frontend (React / TypeScript)
cd frontend
npm test
npm run build
```

*(Go tests live in `tests/`; React tests in `frontend/tests/`.)*

## Transparency & AI-Assisted Development

Parts of **Samba Control** (including code, automated tests, translations, and documentation) are developed with AI assistance.

Every release undergoes explicit review and verification across:
- **Security:** Strict SSH `known_hosts` verification, Windows DPAPI credential encryption, input validation, POSIX shell quoting, transactional `smb.conf` updates with rollback, and SHA-256 verified update downloads.
- **Translations & UX:** Synchronized English and German UI/backend localization checked automatically on every build.
- **Testing:** Automated Go and React/TypeScript test suites combined with manual end-to-end verification on Windows clients and Linux Samba servers.

## Support

If Samba Control helps you manage your servers, consider supporting development via [GitHub Sponsors](https://github.com/sponsors/Nexus633).

## Trademarks

**Samba Control** is an independent third-party open-source project and is **not** affiliated with, endorsed by, or sponsored by the Samba Team or Software Freedom Conservancy, Inc.
"Samba" is a registered trademark of Software Freedom Conservancy, Inc. All other product names and trademarks belong to their respective owners. See [TRADEMARK.md](TRADEMARK.md) for details.

## License

Licensed under the [MIT License](LICENSE).  
Copyright © 2026 Nexus633
