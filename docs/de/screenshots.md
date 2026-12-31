# Samba Control — Screenshot-Galerie

[← Zurück zur README](README.md) · **[English](../screenshots.md)**

---

## v1.2.0 — Dark Mode, Eingebetteter MCP-Server, SSH-Agent & App-Einstellungen

| Dark Mode & Aktive MCP-Badges | Freigaben & Netzlaufwerke im Dark Mode |
| :---: | :---: |
| ![Dark Mode & MCP](../assets/v1.2.0/system_darkmode_with_mcp_de.png)<br>*System & Status im Dark Mode mit aktivem `MCP aktiv`- und Profil-`MCP`-Badge* | ![Freigaben Dark Mode](../assets/v1.2.0/shares_de.png)<br>*Freigaben-Übersicht im Dark Mode mit Speicherbalken und verbundenem Laufwerk `Z:`* |

| SSH-Agent-Integration | KI-Agenten (MCP) Einstellungen |
| :---: | :---: |
| ![SSH-Agent](../assets/v1.2.0/ssh_agent_de.png)<br>*OpenSSH-Agent / Pageant mit Live-Statusbanner geladener Schlüssel* | ![MCP-Einstellungen](../assets/v1.2.0/app_settings_mcp_de.png)<br>*Strikter Opt-In-Schalter & CLI-/Sicherheitsmodell-Übersicht* |

| App-Einstellungen — Allgemein | App-Einstellungen — Backup & Updates | App-Einstellungen — Logs |
| :---: | :---: | :---: |
| ![Allgemeine Einstellungen](../assets/v1.2.0/app_settings_de.png)<br>*Sprache, Dark Mode, Speicher-Einheiten, Tray & Autostart* | ![Backup & Updates](../assets/v1.2.0/app_settings_backup_de.png)<br>*JSON-Backup Export/Import & GitHub-Updater (`v1.2.0`)* | ![App- & MCP-Logs](../assets/v1.2.0/app_settings_logs_de.png)<br>*Lokalisiertes Audit-Protokoll inkl. MCP-Tool- und Laufwerksereignissen* |

| Windows-System-Tray-Menü | Kompakter Quick-Mount-Dialog |
| :---: | :---: |
| ![System-Tray-Menü](../assets/v1.2.0/tray_menu_de.png)<br>*Natives Win32-Tray-Menü mit „Schnell verbinden“ & Laufwerksaktionen* | ![Quick-Mount-Dialog](../assets/v1.2.0/tray_quick_connect_de.png)<br>*Kompakter Dialog (`580×760`) mit automatischem Freigabe- & Benutzer-Laden* |

---

## Start, Serverprofile & SSH- / `sudo`-Sicherheit

| Hauptansicht | Serverprofil anlegen |
| :---: | :---: |
| ![Hauptansicht](../assets/main_de.png)<br>*Arbeitsbereich* | ![Server anlegen](../assets/add_server_de.png)<br>*Lokales Serverprofil speichern* |

| SSH-Verbindung | Geänderter Host-Key |
| :---: | :---: |
| ![SSH-Verbindung](../assets/connect_server_de.png)<br>*Passwort oder privater SSH-Schlüssel* | ![Host-Key-Prüfung](../assets/reinstall_add_security_de.png)<br>*Explizite Bestätigung vor Schlüsselwechsel* |

| Nicht-Root `sudo`-Abfrage | Direkter `root`-Sicherheitshinweis |
| :---: | :---: |
| ![Sudo-Abfrage](../assets/v1.1.0/sudo_password_prompt_de.png)<br>*Session-`sudo`-Passwort im Arbeitsspeicher* | ![Root-Warnung](../assets/v1.1.0/server_root_warning_de.png)<br>*Sicherheitsbanner bei direktem `root`-Login* |

---

## System & Status, SELinux, Firewall & Onboarding

| System & Status (Debian / UFW) | System & Status (Rocky / SELinux & firewalld) |
| :---: | :---: |
| ![Systemstatus](../assets/v1.1.0/system_de.png)<br>*Erster Tab mit Host-Prüfung, Diensten & UFW-Status* | ![SELinux und Firewall](../assets/v1.1.0/system_selinux_and_firewall_de.png)<br>*Aktives SELinux (`samba_share_t`) & Opt-In-`firewalld`-Regel* |

| Systemprüfung | Geplanter Einrichtungsplan | Einrichtung abgeschlossen |
| :---: | :---: | :---: |
| ![Systemprüfung](../assets/empty_shares_dashboard_de.png)<br>*Host-Prüfung* | ![Onboarding](../assets/onboarding_clean_server_de.png)<br>*Prüfbarer Installationsplan* | ![Abschluss](../assets/finish_onboarding_clean_server_de.png)<br>*Server bereit für Samba Control* |

---

## Freigaben, Komfortfunktionen & Windows-Netzlaufwerke

| Freigaben-Übersicht (Speicherplatz & Badges) | Freigabe anlegen | Komfortfunktionen (Ausgeklappt) |
| :---: | :---: | :---: |
| ![Freigaben](../assets/v1.1.0/shares_de.png)<br>*Aktive Freigaben mit Speicherbalken & Komfort-Badges* | ![Freigabe anlegen](../assets/v1.1.0/shares_add_de.png)<br>*Freigabe-Dialog* | ![Komfortfunktionen](../assets/v1.1.0/shares_add_expanded_de.png)<br>*Papierkorb, macOS / Time Machine, Punktdateien, Müll & Gast* |

| Ordner-Browser | Benutzerrechte | Sonderfreigaben |
| :---: | :---: | :---: |
| ![Ordner-Browser](../assets/add_share_path_de.png)<br>*Remote-Ordner durchsuchen & erstellen* | ![Benutzerrechte](../assets/add_share_user_de.png)<br>*Berechtigte Benutzer zuweisen* | ![Sonderfreigaben](../assets/special_shares_display_de.png)<br>*Schreibgeschützte Systemfreigaben* |

| Netzlaufwerk verbinden | Laufwerk verbunden | Trennen / Zwangstrennung |
| :---: | :---: | :---: |
| ![Laufwerk verbinden](../assets/add_drive_de.png)<br>*SMB-Freigabe einbinden* | ![Laufwerk verbunden](../assets/drive_added.png)<br>*Verbundenes Laufwerk* | ![Zwangstrennung](../assets/force_detach_drive_de.png)<br>*Sichere Behandlung offener Dateien* |

---

## Benutzer & Gruppen

| Samba-Benutzer | Benutzer anlegen |
| :---: | :---: |
| ![Benutzerliste](../assets/userlist_de.png)<br>*Samba-Konten verwalten* | ![Benutzer anlegen](../assets/add_samba_user_de.png)<br>*Samba- & Linux-Konto anlegen* |

| Samba-Gruppen | Leere Gruppenansicht |
| :---: | :---: |
| ![Gruppenliste](../assets/grouplist_de.png)<br>*Reguläre Gruppen verwalten* | ![Gruppenansicht](../assets/groups_dashboard_de.png)<br>*Leere Gruppenübersicht* |

---

## Server-Einstellungen, Backups, Logs & App-Einstellungen

| Strukturierte Samba-Config | Roher `smb.conf`-Editor | Serverweite Komfort-Standards |
| :---: | :---: | :---: |
| ![Strukturierte Config](../assets/settings_dashboard_de.png)<br>*Globale Samba-Einstellungen* | ![Roher Editor](../assets/settings_2_dashboard_de.png)<br>*Direkte `smb.conf`-Ansicht* | ![Komfort-Standards](../assets/v1.1.0/server_settings_convenience_de.png)<br>*Vorauswahl für neue Freigaben* |

| Backup-Historie & Aufbewahrung | Backup-Vergleich & 1-Klick-Rollback | Aktive SMB-Verbindungen |
| :---: | :---: | :---: |
| ![Backup-Historie](../assets/v1.1.0/server_settings_backup_de.png)<br>*Gruppierte Snapshots in `/etc/samba/backups`* | ![Backup-Vergleich](../assets/v1.1.0/server_settings_backup_compare_de.png)<br>*Mehrseitiger Diff-Vergleich mit atomarem Rollback* | ![Verbindungen](../assets/settings_connection_dashboard_de.png)<br>*Verbundene SMB-Clients* |

| Auswählbare Samba-Log-Quellen | Client-Logs (`%m`) & Live-Filter |
| :---: | :---: |
| ![Samba-Logs](../assets/v1.1.0/server_settings_logs_de.png)<br>*Wechsel zwischen `journald`, Hauptlog und `%m`-Logs* | ![Client-Logs](../assets/v1.1.0/server_settings_logs_clients_de.png)<br>*Client-Auswahl, Live-Suche & Schweregradfilter* |

| App-Einstellungen & Speicher-Einheiten | Lokale App-Logs |
| :---: | :---: |
| ![App-Einstellungen](../assets/v1.1.0/app_settings_de.png)<br>*Sprache, Speicher-Einheiten, Updates & JSON-Backup* | ![App-Logs](../assets/settings_app_logs_de.png)<br>*Lokalisiertes Anwendungsprotokoll* |
