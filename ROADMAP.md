# Roadmap

Planned improvements and upcoming milestones for **Samba Control**.
Plans may evolve based on user feedback — suggestions and pull requests are welcome.

## v1.1.0 — Comfort, Reliability & Non-Root Administration

- [x] **`sudo` Support for Non-Root SSH Users** *(implemented on `dev`)*
  Manage Samba servers where direct `root` SSH login is disabled, using passwordless `sudo` or a session-only `sudo` password with a persistent elevated shell, single-roundtrip host probe, direct-`root` login warning, and optional user/group descriptions.
- [x] **Windows Network Drive Error 1219 Cleanup (`feat/networkdrive-1219-cleanup`)**
  Targeted per-server cleanup of stale Windows SMB / `IPC$` sessions via `WNetOpenEnumW` / `WNetCancelConnection2W` (no local admin rights required, leaving other servers untouched), plus automatic `IPC$` cleanup when disconnecting the last mapped drive for a server.
- [x] **Share Disk Usage (`df -h`)**
  Display used and available storage space per share path directly in the Shares overview, with configurable unit systems (`Binary IEC`, `Decimal SI`, `Classic 1024`) and automatic/fixed scaling in App Settings.
- [x] **Share Convenience Toggles (`feat/share-convenience-toggles`)**
  One-click, plain-language toggles for Recycle Bin (`vfs_recycle` with custom folder name, temp-file exclusion, and Explorer folder hiding), macOS / Time Machine compatibility (`vfs_fruit`), hidden shares (`browseable = no`), visible dot files (`hide dot files = no`), OS clutter blocking (`veto files` + `delete veto files = yes`, macOS-safe), and per-share read-only guest access (`guest ok = yes`), plus per-server default convenience options in the *Convenience Options* Server Settings tab.
- [x] **Improved Samba Server Logs (`feat/samba-server-logs`)**
  Selectable log sources in Server Settings (`Automatic`, `systemd-journald` across `smbd`/`nmbd`/`smb`/`nmb`, `log.smbd`/`log.smb`/`log.`, and per-client `%m` log files with client-file discovery, daemon-log exclusion, `(empty)` indicator, live text/severity filtering, and `log level` selection in Server Configuration).
- [x] **Backup History & One-Click Rollback (`feat/samba-backup-history`)**
  Browse transaction-grouped configuration snapshots from `/etc/samba/backups`, inspect multi-file diffs, atomically restore snapshots with confirmation & share-change warnings, delete obsolete snapshots, deduplicate identical snapshots via SHA-256, paginate all tables, and land on *System & Status* as the first tab.
- [x] **Automatic SELinux Context Management (`samba_share_t`)**
  On SELinux `Enforcing` hosts (CentOS, RHEL, Rocky, AlmaLinux, Fedora), detect missing `semanage`/`restorecon` (`policycoreutils-python-utils`) during Server Check & Guided Onboarding, safely apply persistent `samba_share_t` rules (with space/regex escaping, exact-literal override for base-policy paths like `/srv`, protected system-path guards, `restorecon -FRv`, and post-apply verification) for managed share paths, and provide a one-click fix in the share access check.
- [x] **System & Status Tab, Opt-In Firewall Management (`firewalld` / `ufw`) & Fast SMB Timeout**
  Dedicated *System & Status* tab housing the 3×3 Host Check and a Firewall card with strict opt-in allow/decline/remove controls for `firewalld` and `ufw`, plus a 4-second TCP port-445 reachability precheck before Windows `WNetAddConnection2W`.

## v1.2.0 — Agent Automation (MCP) & Desktop Workflow

- [x] **Built-in MCP Server (`feat/mcp-server`)**
  Embedded directly in `SambaControl.exe` as a headless CLI subcommand (`SambaControl.exe mcp`, no separate binary needed; communicates via redirected stdio pipes without launching WebView2/GUI, with optional console attachment for interactive flags). Reuses `internal/appcore`, saved server profiles, strict `known_hosts` verification, the DPAPI credential store, and audit logging (`applog`), with strict Opt-In kill-switch + Hard-Kill, 30-minute idle auto-disconnect (`--idle-timeout`), 3-tier access control (`--allow-write`, localized `--confirm=dialog` & 2-step `--confirm=chat`), and cross-process live-refresh IPC (`internal/mcpipc`). Exposes 51 MCP tools, 3 resources, and 3 prompts for AI agents to manage server profiles, app/server settings, SSH/probe/onboarding, shares, Samba users & groups, global `smb.conf`, active SMB connections, logs, and Windows network drives.
- [x] **Windows System Tray & Quick-Mount**
  Native Win32 system tray icon with upward-opening menu, live active-drive actions (*Open in Explorer*, *Disconnect*, force-detach prompt), non-secret share/mount history with a fixed-size compact Quick-Mount dialog (automatic & inline SSH share/user loading), Windows autostart (`HKCU\...\Run` synced with App Settings), automatic **Samba Control Updater** mode with graceful tray shutdown, single-instance focus, and *Minimize to tray on close* with unsaved-changes confirmation.
- [x] **SSH Agent Integration**
  Support Windows OpenSSH Agent / Pageant for passwordless private-key authentication.
- [x] **Dark Mode (`Light / Dark / System`)**
  Clean CSS-token-based dark theme across the React UI and Wails Windows titlebar (`app-settings.json` preference), plus matching theme support for the GitHub Pages site.

## v1.3.0 — Enterprise, Quotas & Domain Integration

- [ ] **User & Group Storage Quotas**
  Configure and inspect Linux filesystem quotas (`quota` / `setquota` / `repquota` on ext4 and `xfs_quota` on XFS), which Samba respects natively and reports to Windows clients — including automatic detection and package installation (`quota`, `xfsprogs`) during Server Check & Guided Onboarding.
- [ ] **Windows Accounts & Active Directory / Domain Integration**
  Detect domain join / Winbind status, support `DOMAIN\user` and `@DOMAIN\group` principals in shares, and map network drives with domain credentials.
- [ ] **Server Profile Folders & Search**
  Organize server profiles into collapsible folders/groups seamlessly integrated into Samba Control's native sidebar design, with an optional quick search/filter bar for larger server lists.

## v1.4.0 — Cross-Platform Support (macOS & Linux)

- [ ] **Platform Capabilities & Cross-Platform Core**
  Introduce `GetPlatformCapabilities()` so the frontend adapts cleanly per OS; store data in `os.UserConfigDir()` on macOS/Linux (avoiding writes inside `.app` bundles); guard `BeforeClose`, Tray, and Autostart as Windows-only for `v1.4.0`; add Wails `mac.Options` and `linux.Options` (PNG icon); adapt the updater for OS/arch-aware release checks, changelogs, and downloads.
- [ ] **Native Credential Storage (macOS Keychain & Linux Secret Service)**
  Add macOS Keychain and Linux D-Bus Secret Service (`gnome-keyring` / `kwallet`) backends under `internal/credential/`, with a safe fallback to SSH keys / SSH Agent when no keyring daemon is available (never plaintext).
- [ ] **Native SMB Share Mounting on macOS & Linux**
  Move `windowsDriver` behind `//go:build windows` and implement native mount drivers — macOS via `osascript` (`mount volume "smb://..."`), `mount`, `diskutil unmount`, and `open` (Finder), and Linux without root via `gio mount smb://...`, `gio mount -li`, `gio mount -u`, and `xdg-open` — plus OS-appropriate UI (mount paths/volumes instead of Windows drive letters).
- [ ] **Automated Cross-Platform CI & Release Packaging (`nfpm.yaml`)**
  Add GitHub Actions build/release workflows for `windows-amd64` (Inno Setup), `macos-arm64` (`.dmg` / `.zip`), and `linux-amd64` / `linux-arm64` (`.deb` and `.rpm` via `nfpm.yaml` with explicit GTK3, WebKit2GTK, GVFS, and `xdg-utils` dependencies/recommends, plus `.tar.gz` / `.AppImage` for Arch/NixOS/other distros) with a unified `checksums.txt`.

## v1.5.0 — Cross-Platform System Tray, Autostart & Wails v3

- [ ] **Wails v3 Migration / Native Tray Foundation**
  Migrate to or leverage Wails v3 (v3.2.0+) native cross-platform System Tray / macOS Menubar and window APIs.
- [ ] **Standalone MCP Confirmation Window (Multi-Window)**
  Open a dedicated, themed second confirmation window on the active monitor under `--confirm=dialog` without bringing the main window to the foreground (keeping the localized native prompt as headless fallback).
- [ ] **macOS Menubar & Linux StatusNotifier Tray**
  Port live active-mount actions, Quick-Mount, *Open in Finder / File Manager*, and *Unmount* to macOS and Linux.
- [ ] **Cross-Platform Autostart**
  Add macOS LaunchAgent (`~/Library/LaunchAgents/*.plist`) and Linux XDG autostart (`~/.config/autostart/sambacontrol.desktop`), synced with App Settings and *Minimize to tray on close*.
