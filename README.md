[![Samba Control](./docs/logo.png)](./docs/logo.png)

# Samba Control

**Manage Samba servers over SSH from one clean Windows desktop.**

Local server profiles, encrypted quick-connect passwords, a read-only server check, guided setup, Samba users and groups, and share creation or editing — all from one window.

[![Latest release](https://img.shields.io/github/v/release/Nexus633/SamaControl?style=flat&label=latest%20release&color=2410c3)](https://github.com/Nexus633/SamaControl/releases)
[![GitHub stars](https://img.shields.io/github/stars/Nexus633/SamaControl?style=flat&label=stars&color=2410c3)](https://github.com/Nexus633/SamaControl/stargazers)
[![Windows 10 and 11](https://img.shields.io/badge/Windows-10%201809%2B-0078D4?style=flat&logo=windows&logoColor=white)](https://github.com/Nexus633/SamaControl/releases)
[![MIT](https://img.shields.io/badge/license-MIT-2410c3?style=flat)](LICENSE)

**[English]** · [Deutsch](docs/de/README.md)

## Download

| | x64 |
| --- | --- |
| **Installer** | [SambaControl-1.0.0-setup.exe](https://github.com/Nexus633/SamaControl/releases/latest/download/SambaControl-1.0.0-setup.exe) |

Most PCs are x64. The installer needs Windows 10 version 1809 or later; Windows 11 is supported. No administrator rights are needed for the app itself. The server side is different: Samba Control connects to an existing Linux server over SSH and manages that server, so the server needs Samba, SSH and an account with the rights described below.

Not sure which installer to get? There is only one for this release: the standard Windows installer. A portable build is not published yet.

Every release lists checksums after it is published. The app never asks for local administrator rights when it starts, and it does not change your Windows system unless you explicitly use a feature that does.

## What Samba Control does

- **Keep server profiles locally.** Add a server with its name, host, port and SSH user. Profiles stay on this Windows PC; server data stays on the server.
- **Connect with a password or a private key.** Choose the authentication method in the connection dialog. An unknown host key is shown with its fingerprint and needs your confirmation before the connection is retried.
- **Save a password for quick connect.** If you choose to save the password, it is encrypted on this Windows PC with the Windows data protection API and tied to your Windows user. It is not stored in the server profile. Quick connect then reconnects without asking for the password again. You can delete a saved password at any time, and removing a profile removes its saved password.
- **Check the server before changing anything.** The read-only check reports the operating system, Samba version, configuration, services and required commands. If something is missing, the app shows exactly what is needed and a reviewable command plan. You confirm before packages are installed or services are started.
- **Manage Samba users.** List accounts, create Samba users, change passwords and delete accounts. Creating a Samba user also creates the matching Linux account when it is missing, with a private group and a login shell that does not allow interactive SSH login. Deleting a Samba account leaves the Linux account in place. Existing SMB sessions are closed before a deletion or password change, and the app reports what happened.
- **Manage Samba groups.** List regular groups with members, create groups, add or remove users, and delete empty groups that are not a user's primary group.
- **Create and edit shares.** Set the path, comment, read-only state and the users or groups allowed to use the share. The folder picker starts at an existing directory and can create missing subfolders. For writable shares, the app checks and applies POSIX access rights, backs up the Samba configuration, validates it with `testparm`, reloads Samba, verifies the effective share and rolls back if the result is not correct. Existing SMB sessions to that share are closed so the new rules take effect.
- **See what the app did.** The app keeps its own log. Open **Settings → Logs** to read recent entries or clear them. Logs are written to the app's data folder, not to the server.
- **Use one interface in two languages.** The interface is available in German and English. The choice is stored locally and can be changed in **Settings → General**.

## What it is not

Samba Control is not a replacement for Samba itself and does not replace Windows Explorer. Creating and editing shares is supported; deleting a share and advanced permission management are not part of this release yet. It also does not manage Windows accounts, domains, or files on the server. Removing a server profile never deletes Samba shares, users or files on the server.

## Install and use

1. Download and run the installer. Choose the folder you want, or keep the default.
2. Start **Samba Control**. The first screen asks for a server profile.
3. Add a profile: a friendly name, the server's hostname or IP, port 22 by default, and the SSH user.
4. Connect. If the host key is new, compare and confirm the fingerprint shown in the dialog.
5. Use **Server check** to see what the server has and what is missing. Follow the guided preparation only after reading the command plan.
6. Open **Users**, **Groups** or **Shares** to manage the server. Write actions need an SSH account with the rights described below.

### Requirements

- Windows 10 1809 or newer, 64-bit.
- A Linux server with Samba and an SSH server.
- An SSH account that can run the Samba commands. Password changes and account or group changes require an account with the rights needed for `pdbedit`, `smbpasswd`, `groupadd`, `usermod`, `gpasswd` and `groupdel`. Share changes need write access to the Samba configuration and the ability to reload Samba.
- A writable directory for any share you create or edit.

The app does not install Samba on the server by itself. The guided preparation can install missing packages and start services when the server allows it; otherwise it tells you what to do manually.

## Settings

- **General** — language, update check against the repository configured in Settings, export/import of profiles and server settings.
- **Logs** — recent app log entries, refresh and clear. Clearing logs removes the local log files.

The version is shown on the Updates card so you can compare it with the release. Developer and author names are intentionally not shown in the app; the project's public home is the GitHub repository.

## Security notes

- SSH private keys are used in memory for the connection; the app does not store the key or its passphrase.
- Saved SSH passwords are encrypted with Windows DPAPI and can only be decrypted by your Windows user on this machine. Move to another PC or Windows account and the saved password is not usable.
- The app does not send your server credentials anywhere. It only contacts the server you connect to and, when you use the update check, the GitHub repository configured in Settings.
- Use a dedicated SSH account for Samba administration where possible, and keep SSH key permissions and server-side firewall rules under your normal security practice.

## Documentation

- [English README](README.md)
- [German README](docs/de/README.md)
- [Developer notes](DEVELOPMENT.md)

## Build from source

The app is a Wails desktop app: Go on the backend, React and TypeScript on the frontend.

Requirements: Go, Node.js, npm and Wails CLI. On Windows, the WebView2 runtime is required.

```sh
wails dev
```

Build a Windows executable:

```sh
wails build
```

Tests:

```sh
go test ./...
go vet ./...

cd frontend
npm test
npm run build
```

The Go tests live in `tests/`; the React tests live in `frontend/tests/`.

## License

MIT. See [LICENSE](LICENSE).

MIT is the right choice for this project: it allows personal, commercial and organizational use, modification and redistribution, while keeping the rules simple. AGPL would add a network-use source-disclosure obligation; that is only worth it if you specifically want that. This project uses MIT.

Copyright © 2026 Nexus633.
