<div align="center">

[![Samba Control](../../icon/SambaControl.png)](../../icon/SambaControl.png)

# Samba Control

**Linux-Samba-Server bequem über SSH von einem modernen Windows-Desktop aus verwalten.**

[![Neueste Version](https://img.shields.io/github/v/release/Nexus633/SambaControl?style=flat-square&label=Release&color=2410c3)](https://github.com/Nexus633/SambaControl/releases)
[![Windows 10/11](https://img.shields.io/badge/Windows-10%201809%2B%20%7C%2011-0078D4?style=flat-square&logo=windows&logoColor=white)](https://github.com/Nexus633/SambaControl/releases)
[![Lizenz: MIT](https://img.shields.io/badge/Lizenz-MIT-2410c3?style=flat-square)](../../LICENSE)
[![GitHub Sterne](https://img.shields.io/github/stars/Nexus633/SambaControl?style=flat-square&label=Sterne&color=2410c3)](https://github.com/Nexus633/SambaControl/stargazers)
[![Sponsor](https://img.shields.io/badge/Sponsor-GitHub%20Sponsors-ea4aaa?style=flat-square&logo=githubsponsors&logoColor=white)](https://github.com/sponsors/Nexus633)

**[English](../../README.md)** · **Deutsch** · **[Changelog](../../CHANGELOG.md)** · **[Roadmap](../../ROADMAP.md)** · **[Mitwirken](CONTRIBUTING.md)** · **[Sicherheit](SECURITY.md)** · **[Markenhinweis](../../TRADEMARK.md)**

</div>

---

## Überblick

**Samba Control** ist eine schlanke Windows-Desktop-App (Go / Wails + React), mit der sich Samba-Benutzer, -Gruppen, -Freigaben und Windows-Netzlaufwerke auf Linux-Servern direkt über SSH verwalten lassen – ohne ständiges Editieren der `smb.conf` im Terminal.

![Samba Control Dark Mode & MCP Übersicht](../assets/v1.2.0/system_darkmode_with_mcp_de.png)

| Freigaben im Dark Mode & Netzlaufwerke | Eingebetteter MCP-Server (KI-Agenten) |
| :---: | :---: |
| ![Freigaben-Übersicht](../assets/v1.2.0/shares_de.png)<br>*Aktive Freigaben mit Speicherbalken, Komfort-Badges & Live-MCP-Mount-Status* | ![MCP-Einstellungen](../assets/v1.2.0/app_settings_mcp_de.png)<br>*Strikter Opt-In-MCP-Server (`SambaControl.exe mcp`) mit 3-Stufen-Sicherheit* |

| SSH-Agent-Integration | 4-Tab-App-Einstellungen & Dark Mode |
| :---: | :---: |
| ![SSH-Agent](../assets/v1.2.0/ssh_agent_de.png)<br>*Passwortloser Login über Windows OpenSSH-Agent / PuTTY Pageant* | ![App-Einstellungen](../assets/v1.2.0/app_settings_de.png)<br>*Sprache, Dark/Light/System-Theme, Speicher-Einheiten, Autostart & System-Tray* |

> **[Zur vollständigen Screenshot-Galerie →](screenshots.md)**

## Download

| Plattform | Datei | Hinweise |
| :--- | :--- | :--- |
| **Windows x64** (10 ab 1809 / 11) | [Aktueller Windows-Installer](https://github.com/Nexus633/SambaControl/releases/latest) | Regulärer Installer (keine lokalen Admin-Rechte erforderlich). SHA-256-Prüfsummen (`checksums.txt`) liegen jedem Release bei. |

> **Hinweis:** Aktuell wird ausschließlich der Windows-Installer veröffentlicht (kein portables Build).  
> **Windows SmartScreen:** Da der Installer noch nicht mit einem kostenpflichtigen Code-Signing-Zertifikat signiert ist, zeigt Windows Defender SmartScreen beim ersten Start ggf. eine Warnung an (*Weitere Informationen → Trotzdem ausführen*). Die Datei-Integrität lässt sich über die `checksums.txt` (SHA-256) im jeweiligen Release prüfen.

## Funktionsumfang

| Bereich | Beschreibung |
| :--- | :--- |
| **Serverprofile, SSH-Agent & Quick Connect** | Lokale Verwaltung beliebig vieler Server (Name, Host, Port, SSH-Benutzer). Login per **Passwort**, **privatem SSH-Schlüssel** oder **SSH-Agent** (Windows OpenSSH-Agent / PuTTY Pageant) – sowohl für `root` als auch für Nicht-Root-SSH-Benutzer mit automatischer `sudo`-Erhöhung inklusive Hinweis bei direktem `root`-Login. Unbekannte oder geänderte Host-Keys müssen explizit per Fingerabdruck bestätigt werden. |
| **Verschlüsselte Passwörter** | Optional gespeicherte Passwörter werden via **Windows DPAPI** verschlüsselt, an das aktuelle Windows-Benutzerkonto gebunden und getrennt vom Serverprofil abgelegt. Beim Löschen eines Profils werden Einstellungen und Passwort automatisch mit entfernt. |
| **Serverprüfung & Vorbereitung** | Lesende Systemprüfung (OS, Samba-Version, Konfiguration, Dienste, benötigte Befehle). Bei fehlenden Komponenten erstellt die App einen **prüfbaren Befehlsplan** und installiert/startet erst nach expliziter Bestätigung. |
| **Benutzerverwaltung** | Samba-Konten auflisten, anlegen, optionale Beschreibungen pflegen, Passwörter ändern und löschen. Fehlende Linux-Konten werden ohne interaktive SSH-Shell angelegt und beim Löschen (sofern Samba-verwaltet mit `nologin`/`false`) inklusive leerer Privatgruppe sauber aufgeräumt; interaktive Linux-Konten und geteilte Gruppen bleiben erhalten. Aktive SMB-Sitzungen werden vor Änderungen getrennt. |
| **Gruppenverwaltung** | Reguläre Gruppen inkl. Mitgliedern anzeigen, neue Gruppen anlegen, optionale lokale Beschreibungen pflegen, Benutzer zuweisen/entfernen sowie leere Gruppen löschen (`nobody`/`nogroup` wird ausgeblendet). |
| **Freigaben & Netzlaufwerke** | Freigaben inklusive **Ordner-Browser**, Speicherplatz-Anzeige (`df -kP`), automatischer **SELinux-`samba_share_t`-Verwaltung** und **Komfortschaltern** (Papierkorb, macOS / Time Machine, versteckte Freigaben, Punktdateien, System-Mülldateien, Gastzugriff) verwalten. Freigaben direkt als Windows-Netzlaufwerk verbinden (inkl. 4s-Port-445-Check, Fehler-1219-Bereinigung und bestätigter Zwangstrennung). |
| **Windows-System-Tray, Autostart & Quick-Mount** | Natives Win32-Tray-Icon mit nach oben öffnendem Menü, Live-Aktionen (*Im Explorer öffnen*, *Trennen*), nicht-geheimer Quick-Mount-Historie & kompaktem Dialog (`580×760`), optionalem Windows-Autostart (`HKCU\...\Run`), *Beim Schließen ins Tray minimieren* inkl. Ungespeichert-Dialog und automatischem Updater-Shutdown. |
| **Eingebetteter MCP-Server (KI-Agenten)** | Integrierter Headless-Stdio-JSON-RPC-Server (`SambaControl.exe mcp`, 51 Tools, 3 Resources, 3 Prompts) für Claude Desktop, Cursor und Antigravity. Strikter **Opt-In**-Schalter in den App-Einstellungen mit sofortigem **Hard-Kill** beim Deaktivieren, **30-Minuten-Inaktivitäts-Timeout** (`--idle-timeout`), 3-Stufen-Sicherheit (`--allow-write`, lokalisierter `--confirm=dialog` oder 2-stufiges `--confirm=chat`), Live-Refresh-IPC + Badges und `SAMBACONTROL_*`-ENV-Variablen. |
| **Sicheres Config-Handling, Backups & Logs** | Strukturierter globaler `smb.conf`-Editor (inkl. `log level`) + Rohansicht, gruppierte **Backup-Historie** mit Grün/Rot-Diff, SHA-256-Deduplizierung, `testparm -s`-Validierung und **1-Klick-Rollback** – plus auswählbare Samba-/Client-`%m`-Logs mit Live-Filtern und aktiven SMB-Verbindungen. |
| **Dark Mode, Updates, Backup & Sprache** | **System / Hell / Dunkel**-Theme für UI & Windows-Titelleiste, optionale automatische GitHub-Update-Prüfung & Installer-Download, nativer Explorer für JSON-Backup Export/Import, lokalisierte App-Logs und **Deutsch / Englisch**. |

### Abgrenzung (Was Samba Control *nicht* ist)
- Kein Ersatz für Samba selbst oder den Windows Explorer.
- Aktuell **nicht** enthalten: Verwaltung erweiterter Windows-ACLs/NTFS-Berechtigungen und Windows-Domänen-/Kontenintegration. Datei-Upload/-Download ist bewusst nicht Teil der App; dafür ist ein Netzlaufwerk geeignet.
- Beim Löschen einer Freigabe wird nur der Samba-Abschnitt entfernt; der Speicherordner und seine Inhalte bleiben auf dem Server.
- Beim Entfernen eines lokalen Serverprofils bleiben alle Daten, Benutzer und Freigaben auf dem Server unangetastet.

---

## Schnellstart

1. **Installer herunterladen** und ausführen.
2. **Samba Control** starten und ein Serverprofil anlegen (Name, Host/IP, Port `22`, SSH-Benutzer).
3. **Verbinden** und beim ersten Login den angezeigten SSH-Host-Key-Fingerabdruck prüfen und bestätigen.
4. Unter **System & Status** (erster Tab) Voraussetzungen, SELinux/Firewall prüfen und bei Bedarf die geführte Vorbereitung starten.
5. In den Bereichen **Freigaben**, **Samba-Benutzer**, **Gruppen** oder **Server-Einstellungen** den Server verwalten.

### Systemanforderungen

| Komponente | Voraussetzung |
| :--- | :--- |
| **Client** | Windows 10 (Version 1809+) oder Windows 11 (64-Bit) |
| **Server** | Linux-Server mit SSH-Zugang (Samba kann bereits installiert sein oder automatisch über das geführte Onboarding eingerichtet werden) |
| **SSH-Rechte (Benutzer/Gruppen)** | `root` oder ein Nicht-Root-SSH-Benutzer mit `sudo`-Rechten für `pdbedit`, `smbpasswd`, `groupadd`, `usermod`, `gpasswd`, `groupdel` |
| **SSH-Rechte (Freigaben)** | `root`- oder `sudo`-Schreibzugriff auf die Samba-Konfiguration, Rechte zum Neuladen von Samba sowie beschreibbare Zielverzeichnisse |

---

## Sicherheit & Datenschutz

| Aspekt | Umsetzung |
| :--- | :--- |
| **SSH-Schlüssel & `sudo`** | Private Schlüssel, Passphrases und Session-`sudo`-Passwörter werden ausschließlich im Arbeitsspeicher gehalten und niemals auf die Festplatte geschrieben. |
| **Gespeicherte Passwörter** | Verschlüsselung über **Windows DPAPI** – nur unter demselben Windows-Benutzerkonto auf demselben Rechner entschlüsselbar. |
| **Telemetrie & Netzwerk** | Keine Übertragung von Zugangsdaten an Dritte. Netzwerkzugriffe erfolgen ausschließlich zum konfigurierten SSH-Server sowie (bei Update-Prüfung/-Download) zum hinterlegten GitHub-Repository. |
| **Empfehlung** | Für die Verwaltung ein eigenes, auf die benötigten Rechte beschränktes SSH-Konto verwenden. |

## Einstellungen

Die App-Einstellungen sind übersichtlich in vier Tabs gegliedert:
- **Allgemein:** Sprachauswahl (DE/EN), Dark Mode (`System / Hell / Dunkel`), Speicher-Einheiten & Skalierung (`KiB/MiB/GiB` vs. `KB/MB/GB`), Sichtbarkeit von Sonderfreigaben sowie Windows-System-Tray & Autostart.
- **KI-Agenten (MCP):** Opt-In-Schalter für den eingebetteten MCP-Server (standardmäßig deaktiviert, mit sofortigem Hard-Kill) sowie CLI- und Sicherheitsübersicht.
- **Backup & Updates:** Export/Import von Profilen und Einstellungen über den nativen Explorer sowie automatische oder manuelle GitHub-Update-Prüfung.
- **Logs:** Einsicht, Aktualisierung und Löschung der lokalisierten Anwendungs- und MCP-Audit-Protokolle.

---

## Aus dem Quellcode bauen

Die Anwendung basiert auf **Wails** (Go-Backend, React/TypeScript-Frontend).

**Voraussetzungen:** Go, Node.js, npm, Wails CLI sowie die Microsoft WebView2 Runtime (unter Windows).

```sh
# Entwicklungsmodus starten
wails dev

# Production-Build (Tests, gestripptes Wails-Binary, Inno-Setup-Installer, checksums.txt)
.\Build.ps1 -Version 1.2.0

# Nur Windows-Binary erstellen
wails build
```

### Tests ausführen

```sh
# Backend (Go)
go test ./...
go vet ./...

# Frontend (React / TypeScript)
cd frontend
npm test
npm run build
```

*(Tests liegen in `tests/` bzw. `frontend/tests/`.)*

## Transparenz & KI-gestützte Entwicklung

Teile von **Samba Control** (Code, automatisierte Tests, Übersetzungen und Dokumentation) entstehen mit KI-Unterstützung.

Vor jedem Release werden alle Bereiche gezielt geprüft und verifiziert:
- **Sicherheit:** Strikte SSH-`known_hosts`-Prüfung, Windows-DPAPI-Passwortverschlüsselung, Eingabevalidierung, POSIX-Shell-Escaping, transaktionale `smb.conf`-Änderungen mit Rollback sowie SHA-256-geprüfte Update-Downloads.
- **Übersetzungen & UX:** Vollständig synchronisierte deutsche und englische UI- und Backend-Texte, automatisch bei jedem Build geprüft.
- **Tests:** Automatisierte Go- und React/TypeScript-Testsuiten sowie manuelle End-to-End-Prüfungen auf Windows-Clients und Linux-Samba-Servern.

## Unterstützen

Wenn dir Samba Control bei der Serververwaltung hilft, freue ich mich über Unterstützung über [GitHub Sponsors](https://github.com/sponsors/Nexus633).

## Markenhinweis

**Samba Control** ist ein unabhängiges Open-Source-Drittanbieter-Projekt und steht in **keiner** Verbindung zum Samba-Team oder zu Software Freedom Conservancy, Inc. (weder offiziell unterstützt noch gesponsert).
„Samba“ ist eine eingetragene Marke von Software Freedom Conservancy, Inc. Alle weiteren genannten Produktnamen und Marken sind Eigentum ihrer jeweiligen Inhaber. Weitere Details findest du in [TRADEMARK.md](../../TRADEMARK.md).

## Lizenz

Veröffentlicht unter der [MIT-Lizenz](../../LICENSE).  
Copyright © 2026 Nexus633
