# Roadmap

Planned improvements and upcoming features for **Samba Control** (`v1.1.0` and beyond).
Plans may evolve based on user feedback — suggestions and pull requests are welcome.

## Planned (`v1.1.0+`)

- **Windows Accounts & Active Directory / Domain Integration**
  Detect domain join / Winbind status, support `DOMAIN\user` and `@DOMAIN\group` principals in shares, and map network drives with domain credentials.
- **Windows Network Drive Error 1219 Cleanup (`feat/networkdrive-1219-cleanup`)**
  Targeted per-server cleanup of stale Windows SMB / `IPC$` sessions via `WNetOpenEnumW` / `WNetCancelConnection2W` (no local admin rights required, leaving other servers untouched), plus automatic `IPC$` cleanup when disconnecting the last mapped drive for a server.
- **Share Disk Usage (`df -h`)**
  Display used and available storage space per share path directly in the Shares overview.
- **User & Group Storage Quotas**
  Configure and inspect Linux filesystem quotas (`quota` / `setquota` / `repquota` on ext4 and `xfs_quota` on XFS), which Samba respects natively and reports to Windows clients — including automatic detection and package installation (`quota`, `xfsprogs`) during Server Check & Guided Onboarding.
- **Share Convenience Toggles**
  One-click toggles for Recycle Bin (`vfs_recycle`), macOS / Time Machine compatibility (`vfs_fruit`), and hidden shares (`browseable = no`).
- **Backup History & One-Click Rollback**
  Browse, compare, and restore configuration snapshots from `/etc/samba/backups` directly inside the app.
- **Windows System Tray & Quick-Mount**
  Minimize to the system tray with quick actions to mount/unmount network drives or open mapped shares in Windows Explorer.
- **SSH Agent Integration**
  Support Windows OpenSSH Agent / Pageant for passwordless private-key authentication.
- **Improved Samba Server Logs**
  Selectable log sources in Server Settings (`systemd-journald`, `log.smbd`, and per-client `%m` log files) with improved `%m` fallback and filtering.
- **Built-in MCP Server (`feat/mcp-server`)**
  Embedded directly in `SambaControl.exe` as a headless CLI subcommand (`SambaControl.exe mcp`, no separate binary needed; communicates via redirected stdio pipes without launching WebView2/GUI, with optional console attachment for interactive flags). Reuses `internal/appcore`, saved server profiles, strict `known_hosts` verification, the DPAPI credential store, and audit logging (`applog`), with opt-in access control (Read-Only vs. Read/Write, never exposing plaintext secrets). Exposes structured MCP tools for AI agents to manage server profiles, SSH/probe/onboarding, shares, Samba users & groups, global `smb.conf`, active SMB connections, logs, and Windows network drives.
