<div align="center">

[![Samba Control](../../icon/SambaControl.png)](../../icon/SambaControl.png)

# Samba Control

**Linux-Samba-Server bequem über SSH von einem modernen Windows-Desktop aus verwalten.**

[![Neueste Version](https://img.shields.io/github/v/release/Nexus633/SambaControl?style=flat-square&label=Release&color=2410c3)](https://github.com/Nexus633/SambaControl/releases)
[![Windows 10/11](https://img.shields.io/badge/Windows-10%201809%2B%20%7C%2011-0078D4?style=flat-square&logo=windows&logoColor=white)](https://github.com/Nexus633/SambaControl/releases)
[![Lizenz: MIT](https://img.shields.io/badge/Lizenz-MIT-2410c3?style=flat-square)](../../LICENSE)
[![GitHub Sterne](https://img.shields.io/github/stars/Nexus633/SambaControl?style=flat-square&label=Sterne&color=2410c3)](https://github.com/Nexus633/SambaControl/stargazers)
[![Sponsor](https://img.shields.io/badge/Sponsor-GitHub%20Sponsors-ea4aaa?style=flat-square&logo=githubsponsors&logoColor=white)](https://github.com/sponsors/Nexus633)

**[English](../../README.md)** · **Deutsch** · **[Changelog](../../CHANGELOG.md)** · **[Roadmap](../../ROADMAP.md)** · **[Markenhinweis](../../TRADEMARK.md)**

</div>

---

## Überblick

**Samba Control** ist eine schlanke Windows-Desktop-App (Go / Wails + React), mit der sich Samba-Benutzer, -Gruppen, -Freigaben und Windows-Netzlaufwerke auf Linux-Servern direkt über SSH verwalten lassen – ohne ständiges Editieren der `smb.conf` im Terminal.

![Samba Control Freigaben-Übersicht](../assets/shares_de.png)

| Geführtes Server-Onboarding | Windows-Netzlaufwerke |
| :---: | :---: |
| ![Geführtes Onboarding](../assets/onboarding_clean_server_de.png)<br>*Prüfbarer Einrichtungsplan für fehlende Samba-Pakete & Verzeichnisse* | ![Netzlaufwerk verbinden](../assets/add_drive_de.png)<br>*SMB-Freigaben direkt auf Windows-Laufwerksbuchstaben legen* |

| Strukturierte Samba-Konfiguration | Samba-Benutzerverwaltung |
| :---: | :---: |
| ![Samba-Einstellungen](../assets/settings_dashboard_de.png)<br>*Strukturierter globaler `smb.conf`-Editor mit `testparm`-Prüfung* | ![Benutzerverwaltung](../assets/userlist_de.png)<br>*Samba- & Linux-Konten ohne interaktive SSH-Shell verwalten* |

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
| **Serverprofile & Quick Connect** | Lokale Verwaltung beliebig vieler Server (Name, Host, Port, SSH-Benutzer). Login wahlweise per **Passwort** oder **privatem SSH-Schlüssel** – sowohl für `root` als auch für Nicht-Root-SSH-Benutzer mit automatischer `sudo`-Erhöhung (passwortlos oder per Session-Passwort) inklusive Hinweis bei direktem `root`-Login. Unbekannte oder geänderte Host-Keys müssen vor dem Senden von Zugangsdaten explizit per Fingerabdruck bestätigt werden. |
| **Verschlüsselte Passwörter** | Optional gespeicherte Passwörter werden via **Windows DPAPI** verschlüsselt, an das aktuelle Windows-Benutzerkonto gebunden und getrennt vom Serverprofil abgelegt. Beim Löschen eines Profils werden Einstellungen und Passwort automatisch mit entfernt. |
| **Serverprüfung & Vorbereitung** | Lesende Systemprüfung (OS, Samba-Version, Konfiguration, Dienste, benötigte Befehle). Bei fehlenden Komponenten erstellt die App einen **prüfbaren Befehlsplan** und installiert/startet erst nach expliziter Bestätigung. |
| **Benutzerverwaltung** | Samba-Konten auflisten, anlegen, optionale Beschreibungen pflegen, Passwörter ändern und löschen. Fehlende Linux-Systemkonten werden automatisch ohne interaktive SSH-Shell angelegt (bleiben beim Löschen des Samba-Kontos erhalten). Aktive SMB-Sitzungen werden bei Änderungen sauber getrennt. |
| **Gruppenverwaltung** | Reguläre Gruppen inkl. Mitgliedern anzeigen, neue Gruppen anlegen, optionale lokale Beschreibungen pflegen, Benutzer zuweisen/entfernen sowie leere Gruppen (sofern keine primäre Gruppe) löschen. |
| **Freigaben & Netzlaufwerke** | Freigaben anlegen, bearbeiten und löschen inklusive integriertem **Ordner-Browser** zum Erstellen fehlender Unterverzeichnisse. Freigaben direkt als Windows-Netzlaufwerk verbinden (inkl. sicherer Trennung und bestätigter Zwangstrennung bei offenen Dateien). |
| **Sicheres Config-Handling & Diagnose** | Strukturierter globaler `smb.conf`-Editor + Rohansicht, automatische **Backups**, `testparm`-Validierung, Samba-Reload und **automatisches Rollback** bei Fehlern – plus Live-Samba-Logs und aktive SMB-Verbindungen. |
| **Updates, Backup & Sprache** | Optionale automatische Update-Prüfung & Installer-Download via GitHub Releases inkl. Neustart, nativer Windows-Explorer für JSON-Backup Export/Import, lokalisierte App-Logs und **Deutsch / Englisch**. |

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
4. **Serverprüfung** öffnen, um den Status zu kontrollieren und ggf. die geführte Vorbereitung auszuführen.
5. In den Bereichen **Freigaben**, **Samba-Benutzer**, **Gruppen** oder **Server-Einstellungen** den Server verwalten.

### Systemanforderungen

| Komponente | Voraussetzung |
| :--- | :--- |
| **Client** | Windows 10 (Version 1809+) oder Windows 11 (64-Bit) |
| **Server** | Linux-Server mit installiertem SSH- und Samba-Server |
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

- **Allgemein:** Sprachauswahl (DE/EN), Sichtbarkeit von Sonderfreigaben, automatische oder manuelle GitHub-Update-Prüfung sowie Export/Import von Profilen und Einstellungen über den nativen Explorer.
- **Protokolle:** Einsicht, Aktualisierung und Löschung der lokalisierten Anwendungsprotokolle.

---

## Aus dem Quellcode bauen

Die Anwendung basiert auf **Wails** (Go-Backend, React/TypeScript-Frontend).

**Voraussetzungen:** Go, Node.js, npm, Wails CLI sowie die Microsoft WebView2 Runtime (unter Windows).

```sh
# Entwicklungsmodus starten
wails dev

# Production-Build (Tests, gestripptes Wails-Binary, Inno-Setup-Installer, checksums.txt)
.\Build.ps1 -Version 1.0.0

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
