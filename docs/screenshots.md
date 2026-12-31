# Samba Control — Screenshot Gallery

[← Back to README](../README.md) · **[Deutsch](de/screenshots.md)**

---

## v1.2.0 — Dark Mode, Embedded MCP Server, SSH Agent & App Settings

| Dark Mode & Active MCP Badges | Dark Mode Shares & Mounted Drives |
| :---: | :---: |
| ![Dark mode & MCP](assets/v1.2.0/system_darkmode_with_mcp_en.png)<br>*System & Status in Dark Mode with active `MCP active` and per-profile `MCP` badges* | ![Shares Dark Mode](assets/v1.2.0/shares_en.png)<br>*Shares overview in Dark Mode with disk usage and mounted drive `Z:`* |

| SSH Agent Integration | AI Agents (MCP) Settings |
| :---: | :---: |
| ![SSH Agent](assets/v1.2.0/ssh_agent_en.png)<br>*OpenSSH Agent / Pageant selector with live loaded-key status banner* | ![MCP settings](assets/v1.2.0/app_settings_mcp_en.png)<br>*Strict Opt-In MCP toggle and CLI / security model card* |

| App Settings — General | App Settings — Backup & Updates | App Settings — Audit Logs |
| :---: | :---: | :---: |
| ![General settings](assets/v1.2.0/app_settings_en.png)<br>*Language, Dark Mode, storage units, tray & autostart* | ![Backup & Updates](assets/v1.2.0/app_settings_backup_en.png)<br>*JSON backup export/import & GitHub release updater (`v1.2.0`)* | ![App & MCP logs](assets/v1.2.0/app_settings_logs_en.png)<br>*Localized local audit log including MCP tool & mount events* |

| Windows System Tray Menu | Compact Tray Quick-Mount Dialog |
| :---: | :---: |
| ![System Tray Menu](assets/v1.2.0/tray_menu_en.png)<br>*Native Win32 tray menu with Quick Mount & connected drive actions* | ![Quick-Mount Dialog](assets/v1.2.0/tray_quick_connect_en.png)<br>*Fixed-size compact dialog (`580×760`) with live share & user discovery* |

---

## Start, Server Profiles & SSH / `sudo` Security

| Overview / Empty State | Add Server Profile |
| :---: | :---: |
| ![Overview](assets/main_en.png)<br>*Main workspace* | ![Add server](assets/add_server_en.png)<br>*Create a local server profile* |

| SSH Connection | Changed Host Key Verification |
| :---: | :---: |
| ![SSH connection](assets/connect_server_en.png)<br>*Password or private SSH key* | ![Changed host key](assets/reinstall_add_security_en.png)<br>*Explicit confirmation before replacing keys* |

| Non-Root `sudo` Password Prompt | Direct `root` Security Warning |
| :---: | :---: |
| ![Sudo prompt](assets/v1.1.0/sudo_password_prompt_en.png)<br>*In-memory session `sudo` password prompt* | ![Root warning](assets/v1.1.0/server_root_warning_en.png)<br>*Security banner when connecting directly as `root`* |

---

## System & Status, SELinux, Firewall & Onboarding

| System & Status (Debian / UFW) | System & Status (Rocky / SELinux & firewalld) |
| :---: | :---: |
| ![System status](assets/v1.1.0/system_en.png)<br>*First tab with host check, services, and UFW status* | ![SELinux and firewall](assets/v1.1.0/system_selinux_and_firewall_en.png)<br>*Enforcing SELinux `samba_share_t` status & opt-in `firewalld` rule* |

| Clean Server Check | Guided Setup Plan | Onboarding Complete |
| :---: | :---: | :---: |
| ![Empty shares](assets/empty_shares_dashboard_en.png)<br>*Server readiness check* | ![Onboarding](assets/onboarding_clean_server_en.png)<br>*Reviewable installation & setup plan* | ![Finish onboarding](assets/finish_onboarding_clean_server_en.png)<br>*Server ready for Samba Control* |

---

## Shares, Convenience Options & Windows Network Drives

| Shares Overview (Disk Usage & Badges) | Create Share | Convenience Options (Expanded) |
| :---: | :---: | :---: |
| ![Shares](assets/v1.1.0/shares_en.png)<br>*Active shares with disk usage & convenience badges* | ![Create share](assets/v1.1.0/shares_add_en.png)<br>*Share configuration dialog* | ![Convenience options](assets/v1.1.0/shares_add_expanded_en.png)<br>*Recycle Bin, macOS / Time Machine, dot files, clutter & guest* |

| Folder Browser | Share Users & Groups | Special Shares |
| :---: | :---: | :---: |
| ![Folder browser](assets/add_share_path_en.png)<br>*Browse & create remote folders* | ![Share access](assets/add_share_user_en.png)<br>*Assign allowed users* | ![Special shares](assets/special_shares_display_en.png)<br>*Read-only system/special shares* |

| Map Windows Network Drive | Drive Connected | Detach / Force Detach |
| :---: | :---: | :---: |
| ![Map drive](assets/add_drive_en.png)<br>*Map SMB share to drive letter* | ![Drive added](assets/drive_added.png)<br>*Mapped drive in Windows* | ![Force detach](assets/force_detach_drive_en.png)<br>*Handle open files safely* |

---

## Users & Groups

| Samba Users | Create User |
| :---: | :---: |
| ![Users list](assets/userlist_en.png)<br>*Manage Samba accounts* | ![Add user](assets/add_samba_user_en.png)<br>*Create Samba & Linux user* |

| Samba Groups | Empty Groups View |
| :---: | :---: |
| ![Groups list](assets/grouplist_en.png)<br>*Manage regular groups* | ![Groups dashboard](assets/groups_dashboard_en.png)<br>*Empty groups state* |

---

## Server Settings, Backups, Logs & App Settings

| Structured Samba Config | Raw `smb.conf` Editor | Server-Wide Convenience Defaults |
| :---: | :---: | :---: |
| ![Structured config](assets/settings_dashboard_en.png)<br>*Typed global Samba settings* | ![Raw editor](assets/settings_2_dashboard_en.png)<br>*Direct `smb.conf` view* | ![Convenience defaults](assets/v1.1.0/server_settings_convenience_en.png)<br>*Preselected options for new shares* |

| Backup History & Retention | Backup Diff & 1-Click Rollback | Active SMB Connections |
| :---: | :---: | :---: |
| ![Backup history](assets/v1.1.0/server_settings_backup_en.png)<br>*Grouped snapshots in `/etc/samba/backups`* | ![Backup diff](assets/v1.1.0/server_settings_backup_compare_en.png)<br>*Multi-file diff preview with atomic rollback* | ![Active connections](assets/settings_connection_dashboard_en.png)<br>*Connected SMB clients* |

| Selectable Samba Log Sources | Per-Client (`%m`) Logs & Filters |
| :---: | :---: |
| ![Samba logs](assets/v1.1.0/server_settings_logs_en.png)<br>*Switch between `journald`, primary log, and `%m` logs* | ![Client logs](assets/v1.1.0/server_settings_logs_clients_en.png)<br>*Client log selector, live search & severity filter* |

| App Settings & Storage Units | Local App Logs |
| :---: | :---: |
| ![App settings](assets/v1.1.0/app_settings_en.png)<br>*Language, storage units, updates & JSON backup* | ![App logs](assets/settings_app_logs_en.png)<br>*Localized local audit log* |
