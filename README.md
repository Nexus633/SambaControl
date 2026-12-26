<div align="center">

[![Samba Control](icon/SambaControl.png)](icon/SambaControl.png)

# Samba Control

**Manage Linux Samba servers over SSH from a clean Windows desktop app.**

[![Latest Release](https://img.shields.io/github/v/release/Nexus633/SambaControl?style=flat-square&label=Release&color=2410c3)](https://github.com/Nexus633/SambaControl/releases)
[![Windows 10/11](https://img.shields.io/badge/Windows-10%201809%2B%20%7C%2011-0078D4?style=flat-square&logo=windows&logoColor=white)](https://github.com/Nexus633/SambaControl/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-2410c3?style=flat-square)](LICENSE)
[![GitHub Stars](https://img.shields.io/github/stars/Nexus633/SambaControl?style=flat-square&label=Stars&color=2410c3)](https://github.com/Nexus633/SambaControl/stargazers)

**English** · **[Deutsch](docs/de/README.md)**

</div>

---

## Overview

**Samba Control** is a lightweight Windows desktop application (Go / Wails + React) for managing Samba users, groups, and shares on Linux servers over SSH—without manually editing `smb.conf` in a terminal.

## Download

| Platform | Installer | Notes |
| :--- | :--- | :--- |
| **Windows x64** (10 1809+ / 11) | [SambaControl-1.0.0-setup.exe](https://github.com/Nexus633/SambaControl/releases/latest/download/SambaControl-1.0.0-setup.exe) | Standard installer (no local admin rights required). Checksums are attached to every release. |

> **Note:** Currently, only the standard Windows installer is provided (no portable build yet).

## Features

| Area | Description |
| :--- | :--- |
| **Server Profiles & Quick Connect** | Store multiple server profiles locally (name, host, port, SSH user). Authenticate via **password** or **private SSH key**. Unknown host keys must be explicitly verified by fingerprint before connecting. |
| **Encrypted Passwords** | Optionally saved passwords are encrypted via **Windows DPAPI**, bound to your current Windows user account, and stored separately from the server profile. Removing a profile deletes its saved password as well. |
| **Server Check & Guided Setup** | Read-only inspection covering OS, Samba version, configuration, services, and required commands. Missing components produce a **reviewable command plan** before any package is installed or service started. |
| **User Management** | List, create, delete, and change passwords for Samba users. Missing Linux accounts are automatically created without an interactive SSH shell (and remain intact when deleting the Samba account). Active SMB sessions are closed before destructive updates. |
| **Group Management** | List regular groups and members, create new groups, add/remove users, and delete empty groups (provided they are not a user's primary group). |
| **Share Management** | Create, edit and delete shares (path, description, write permissions, allowed users/groups) using a built-in **folder browser** that can create missing subdirectories on the fly. Deleting a share removes its Samba section but keeps the storage directory. |
| **Safe Config Handling** | For writable shares, Samba Control verifies and applies POSIX permissions, **backs up the Samba config**, validates changes with `testparm`, reloads Samba, checks the resulting share state, and **rolls back** automatically on failure. |
| **Logging & Localization** | Local application logs under **Settings → Logs** (viewable and clearable; nothing stored on the server). UI supports **English** and **German**. |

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
5. Manage your server via **Users**, **Groups**, or **Shares**.

### Requirements

| Component | Requirement |
| :--- | :--- |
| **Client** | Windows 10 (version 1809+) or Windows 11 (64-bit) |
| **Server** | Linux server with SSH and Samba installed |
| **SSH Rights (Users/Groups)** | Permission to run `pdbedit`, `smbpasswd`, `groupadd`, `usermod`, `gpasswd`, and `groupdel` |
| **SSH Rights (Shares)** | Write access to Samba configuration, permission to reload Samba, and writable target directories |

---

## Security & Privacy

| Aspect | Implementation |
| :--- | :--- |
| **SSH Keys** | Private keys and passphrases are kept strictly in memory during the session and never written to disk. |
| **Saved Passwords** | Encrypted using **Windows DPAPI**—only decryptable by the same Windows user on the same machine. |
| **Telemetry & Network** | No credentials are ever transmitted elsewhere. Network calls are limited to your configured SSH server and (for update checks) the configured GitHub repository. |
| **Recommendation** | Use a dedicated SSH account with minimal required permissions for Samba administration. |

## Settings

- **General:** Language selection (EN/DE), GitHub release update check, and profile/settings export and import.
- **Logs:** Inspect, refresh, and clear local application log files.

---

## Build from Source

Built with **Wails** (Go backend, React/TypeScript frontend).

**Prerequisites:** Go, Node.js, npm, Wails CLI, and the Microsoft WebView2 Runtime (on Windows).

```sh
# Run in development mode
wails dev

# Build Windows executable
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

## License

Licensed under the [MIT License](LICENSE).  
Copyright © 2026 Nexus633