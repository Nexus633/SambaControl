<div align="center">

[![Samba Control](icon/SambaControl.png)](icon/SambaControl.png)

# Samba Control

**Manage Linux Samba servers over SSH from a clean Windows desktop app.**

[![Latest Release](https://img.shields.io/github/v/release/Nexus633/SambaControl?style=flat-square&label=Release&color=2410c3)](https://github.com/Nexus633/SambaControl/releases)
[![Windows 10/11](https://img.shields.io/badge/Windows-10%201809%2B%20%7C%2011-0078D4?style=flat-square&logo=windows&logoColor=white)](https://github.com/Nexus633/SambaControl/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-2410c3?style=flat-square)](LICENSE)
[![GitHub Stars](https://img.shields.io/github/stars/Nexus633/SambaControl?style=flat-square&label=Stars&color=2410c3)](https://github.com/Nexus633/SambaControl/stargazers)
[![Sponsor](https://img.shields.io/badge/Sponsor-GitHub%20Sponsors-ea4aaa?style=flat-square&logo=githubsponsors&logoColor=white)](https://github.com/sponsors/Nexus633)

**English** · **[Deutsch](docs/de/README.md)** · **[Changelog](CHANGELOG.md)** · **[Roadmap](ROADMAP.md)** · **[Contributing](CONTRIBUTING.md)** · **[Security](SECURITY.md)** · **[Trademarks](TRADEMARK.md)**

</div>

---

## Overview

**Samba Control** is a lightweight Windows desktop application (Go / Wails + React) for managing Samba users, groups, shares, and Windows network drives on Linux servers over SSH—without manually editing `smb.conf` in a terminal.

![Samba Control Dark Mode & MCP Overview](docs/assets/v1.2.0/system_darkmode_with_mcp_en.png)

| Dark Mode Shares & Network Drives | Embedded MCP Server (AI Agents) |
| :---: | :---: |
| ![Shares Overview](docs/assets/v1.2.0/shares_en.png)<br>*Active shares with disk usage, convenience badges, and live MCP mount status* | ![MCP Settings](docs/assets/v1.2.0/app_settings_mcp_en.png)<br>*Strict opt-in MCP server (`SambaControl.exe mcp`) with 3-tier security & CLI usage* |

| SSH Agent Integration | 4-Tab App Settings & Dark Mode |
| :---: | :---: |
| ![SSH Agent](docs/assets/v1.2.0/ssh_agent_en.png)<br>*Passwordless login via Windows OpenSSH Agent / PuTTY Pageant* | ![App Settings](docs/assets/v1.2.0/app_settings_en.png)<br>*Language, Dark/Light/System theme, storage units, autostart & system tray* |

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
| **Server Profiles, SSH Agent & Quick Connect** | Store multiple server profiles locally (name, host, port, SSH user). Authenticate via **password**, **private SSH key**, or **SSH Agent** (Windows OpenSSH Agent / PuTTY Pageant), supporting both `root` and non-root SSH users with automatic `sudo` elevation and a direct-`root` login security warning. Unknown or changed host keys require explicit fingerprint verification before any credentials are sent. |
| **Encrypted Passwords** | Optionally saved passwords are encrypted via **Windows DPAPI**, bound to your current Windows user account, and stored separately from the server profile. Removing a profile automatically cleans up its settings and saved password. |
| **Server Check & Guided Setup** | Read-only inspection covering OS, Samba version, configuration, services, and required commands. Missing components produce a **reviewable command plan** before any package is installed or service started. |
| **User Management** | List, create, delete, edit optional descriptions, and change passwords for Samba users. Missing Linux accounts are created without an interactive shell, and Samba-managed `nologin` accounts plus empty private groups are automatically cleaned up on deletion while preserving interactive Linux users and shared groups. Active SMB sessions are closed before destructive updates. |
| **Group Management** | List regular groups and members, create new groups, manage optional local descriptions, add/remove users, and delete empty groups (system `nobody`/`nogroup` entries are filtered out). |
| **Share Management & Network Drives** | Create, edit and delete shares using a built-in **folder browser**, disk-usage bars (`df -kP`), automatic **SELinux `samba_share_t`** management, and plain-language **convenience toggles** (Recycle Bin, macOS / Time Machine, hidden shares, dot files, OS clutter blocking, read-only guest access). Map shares directly to Windows drive letters (with a 4s port-445 precheck, Error 1219 cleanup, and confirmed force-detach). |
| **Windows System Tray, Autostart & Quick-Mount** | Native Win32 system tray icon with upward-opening menu, live mounted drive actions (*Open in Explorer*, *Disconnect*), non-secret Quick-Mount history & compact dialog (`580×760`), optional user-scoped Windows autostart (`HKCU\...\Run`), *Minimize to tray on close* with unsaved-changes prompt, and automatic updater shutdown signaling. |
| **Embedded MCP Server (AI Agents)** | Built-in headless stdio JSON-RPC 2.0 server (`SambaControl.exe mcp`, 51 tools, 3 resources, 3 prompts) for Claude Desktop, Cursor, and Antigravity. Strict **opt-in** switch in App Settings with instant **Hard-Kill** on disable, **30-minute idle auto-disconnect** (`--idle-timeout`), 3-tier access control (`--allow-write`, localized `--confirm=dialog` or 2-step `--confirm=chat`), live-refresh IPC + badges, and `SAMBACONTROL_*` env secrets (never plaintext password args). |
| **Safe Config Handling, Backups & Logs** | Structured global `smb.conf` editor (including `log level`) + raw view, transaction-grouped **backup history** with green/red diff previews, SHA-256 deduplication, `testparm -s` validation, and **1-click atomic rollback**—plus selectable Samba/client `%m` logs with live filters and active SMB connections. |
| **Dark Mode, Updates, Backup & Localization** | **System / Light / Dark** theme across UI and Windows titlebar, optional automatic GitHub Release update check & installer download with one-click restart, native Explorer JSON backup export/import, localized local app logs, and **English / German** UI. |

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
4. Review **System & Status** (first tab) to inspect prerequisites, SELinux/firewall status, and run guided setup if needed.
5. Manage your server via **Shares**, **Samba Users**, **Groups**, or **Server Settings**.

### Requirements

| Component | Requirement |
| :--- | :--- |
| **Client** | Windows 10 (version 1809+) or Windows 11 (64-bit) |
| **Server** | Linux server with SSH access (Samba can already be installed or set up automatically via guided onboarding) |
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

App Settings are organized into four tabs:
- **General:** Language selection (EN/DE), Dark Mode (`System / Light / Dark`), storage unit system & scaling (`KiB/MiB/GiB` vs. `KB/MB/GB`), special-share visibility, and Windows System Tray / Autostart options.
- **AI Agents (MCP):** Opt-in MCP server toggle (disabled by default, with instant Hard-Kill) plus CLI usage and security overview.
- **Backup & Updates:** Native Explorer profile/settings JSON backup export/import and automatic or manual GitHub release updates.
- **Logs:** Inspect, refresh, and clear localized local application and MCP audit log files.

---

## Build from Source

Built with **Wails** (Go backend, React/TypeScript frontend).

**Prerequisites:** Go, Node.js, npm, Wails CLI, and the Microsoft WebView2 Runtime (on Windows).

```sh
# Run in development mode
wails dev

# Production build (tests, stripped Wails binary, Inno Setup installer, checksums.txt)
.\Build.ps1 -Version 1.2.0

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
