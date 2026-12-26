<div align="center">

[![Samba Control](../logo.png)](../logo.png)

# Samba Control

**Linux-Samba-Server bequem über SSH von einem modernen Windows-Desktop aus verwalten.**

[![Neueste Version](https://img.shields.io/github/v/release/Nexus633/SambaControl?style=flat-square&label=Release&color=2410c3)](https://github.com/Nexus633/SambaControl/releases)
[![Windows 10/11](https://img.shields.io/badge/Windows-10%201809%2B%20%7C%2011-0078D4?style=flat-square&logo=windows&logoColor=white)](https://github.com/Nexus633/SambaControl/releases)
[![Lizenz: MIT](https://img.shields.io/badge/Lizenz-MIT-2410c3?style=flat-square)](../../LICENSE)
[![GitHub Sterne](https://img.shields.io/github/stars/Nexus633/SambaControl?style=flat-square&label=Sterne&color=2410c3)](https://github.com/Nexus633/SambaControl/stargazers)

**[English](../../README.md)** · **Deutsch**

</div>

---

## Überblick

**Samba Control** ist eine schlanke Windows-Desktop-App (Go / Wails + React), mit der sich Samba-Benutzer, -Gruppen und -Freigaben auf Linux-Servern direkt über SSH verwalten lassen – ohne ständiges Editieren der `smb.conf` im Terminal.

## Download

| Plattform | Datei | Hinweise |
| :--- | :--- | :--- |
| **Windows x64** (10 ab 1809 / 11) | [SambaControl-1.0.0-setup.exe](https://github.com/Nexus633/SambaControl/releases/latest/download/SambaControl-1.0.0-setup.exe) | Regulärer Installer (keine lokalen Admin-Rechte erforderlich). Prüfsummen liegen jedem Release bei. |

> **Hinweis:** Aktuell wird ausschließlich der Windows-Installer veröffentlicht (kein portables Build).

## Funktionsumfang

| Bereich | Beschreibung |
| :--- | :--- |
| **Serverprofile & Quick Connect** | Lokale Verwaltung beliebig vieler Server (Name, Host, Port, SSH-Benutzer). Login wahlweise per **Passwort** oder **privatem SSH-Schlüssel**. Unbekannte Host-Keys werden vor dem Verbindungsaufbau per Fingerabdruck bestätigt. |
| **Verschlüsselte Passwörter** | Optional gespeicherte Passwörter werden via **Windows DPAPI** verschlüsselt, an das aktuelle Windows-Benutzerkonto gebunden und getrennt vom Serverprofil abgelegt. Beim Löschen des Profils wird das Passwort automatisch mit entfernt. |
| **Serverprüfung & Vorbereitung** | Lesende Systemprüfung (OS, Samba-Version, Konfiguration, Dienste, benötigte Befehle). Bei fehlenden Komponenten erstellt die App einen **prüfbaren Befehlsplan** und installiert/startet erst nach expliziter Bestätigung. |
| **Benutzerverwaltung** | Samba-Konten auflisten, anlegen, Passwörter ändern und löschen. Fehlende Linux-Systemkonten werden automatisch ohne interaktive SSH-Shell angelegt (bleiben beim Löschen des Samba-Kontos erhalten). Aktive SMB-Sitzungen werden bei Änderungen sauber getrennt. |
| **Gruppenverwaltung** | Reguläre Gruppen inkl. Mitgliedern anzeigen, neue Gruppen anlegen, Benutzer zuweisen/entfernen sowie leere Gruppen (sofern keine primäre Gruppe) löschen. |
| **Freigaben verwalten** | Freigaben anlegen, bearbeiten und löschen (Pfad, Beschreibung, Schreibrechte, berechtigte Benutzer/Gruppen) inklusive integriertem **Ordner-Browser** zum Erstellen fehlender Unterverzeichnisse. Beim Löschen wird nur der Samba-Abschnitt entfernt; der Speicherordner bleibt erhalten. |
| **Sicheres Config-Handling** | Bei schreibbaren Freigaben prüft und setzt die App automatisch POSIX-Rechte, erstellt ein **Backup der Samba-Konfiguration**, validiert Änderungen mit `testparm`, lädt Samba neu, verifiziert das Ergebnis und führt bei Fehlern ein **Rollback** durch. |
| **Protokollierung & Sprache** | Lokales App-Protokoll unter **Einstellungen → Protokolle** (einsehbar & löschbar, keine Speicherung auf dem Server). Oberfläche umschaltbar zwischen **Deutsch** und **Englisch**. |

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
5. In den Bereichen **Benutzer**, **Gruppen** oder **Freigaben** den Server verwalten.

### Systemanforderungen

| Komponente | Voraussetzung |
| :--- | :--- |
| **Client** | Windows 10 (Version 1809+) oder Windows 11 (64-Bit) |
| **Server** | Linux-Server mit installiertem SSH- und Samba-Server |
| **SSH-Rechte (Benutzer/Gruppen)** | Ausführungsrechte für `pdbedit`, `smbpasswd`, `groupadd`, `usermod`, `gpasswd`, `groupdel` |
| **SSH-Rechte (Freigaben)** | Schreibzugriff auf die Samba-Konfiguration, Rechte zum Neuladen von Samba sowie beschreibbare Zielverzeichnisse |

---

## Sicherheit & Datenschutz

| Aspekt | Umsetzung |
| :--- | :--- |
| **SSH-Schlüssel** | Private Schlüssel und Passphrases werden ausschließlich im Arbeitsspeicher gehalten und niemals gespeichert. |
| **Gespeicherte Passwörter** | Verschlüsselung über **Windows DPAPI** – nur unter demselben Windows-Benutzerkonto auf demselben Rechner entschlüsselbar. |
| **Telemetrie & Netzwerk** | Keine Übertragung von Zugangsdaten an Dritte. Netzwerkzugriffe erfolgen ausschließlich zum konfigurierten SSH-Server sowie (bei Update-Prüfung) zum hinterlegten GitHub-Repository. |
| **Empfehlung** | Für die Verwaltung ein eigenes, auf die benötigten Rechte beschränktes SSH-Konto verwenden. |

## Einstellungen

- **Allgemein:** Sprachauswahl (DE/EN), Update-Prüfung gegen das GitHub-Repository sowie Export/Import von Profilen und Einstellungen.
- **Protokolle:** Einsicht, Aktualisierung und Löschung der lokalen Anwendungsprotokolle.

---

## Aus dem Quellcode bauen

Die Anwendung basiert auf **Wails** (Go-Backend, React/TypeScript-Frontend).

**Voraussetzungen:** Go, Node.js, npm, Wails CLI sowie die Microsoft WebView2 Runtime (unter Windows).

```sh
# Entwicklungsmodus starten
wails dev

# Windows-Binary erstellen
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

## Lizenz

Veröffentlicht unter der [MIT-Lizenz](../../LICENSE).  
Copyright © 2026 Nexus633