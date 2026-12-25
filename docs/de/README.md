[![Samba Control](../logo.png)](../logo.png)

# Samba Control

**Samba-Server über SSH von einem klaren Windows-Desktop verwalten.**

Lokale Serverprofile, verschlüsselte Quick-Connect-Passwörter, eine lesende Serverprüfung, eine geführte Vorbereitung, Samba-Benutzer und Gruppen sowie das Anlegen und Bearbeiten von Freigaben – alles in einem Fenster.

[![Neueste Version](https://img.shields.io/github/v/release/Nexus633/SamaControl?style=flat&label=neueste%20version&color=2410c3)](https://github.com/Nexus633/SamaControl/releases)
[![GitHub-Sterne](https://img.shields.io/github/stars/Nexus633/SamaControl?style=flat&label=sterne&color=2410c3)](https://github.com/Nexus633/SamaControl/stargazers)
[![Windows 10 und 11](https://img.shields.io/badge/Windows-10%201809%2B-0078D4?style=flat&logo=windows&logoColor=white)](https://github.com/Nexus633/SamaControl/releases)
[![MIT](https://img.shields.io/badge/Lizenz-MIT-2410c3?style=flat)](../../LICENSE)

**[Englisch](../../README.md)** · **Deutsch**

## Herunterladen

| | x64 |
| --- | --- |
| **Installer** | [SambaControl-1.0.0-setup.exe](https://github.com/Nexus633/SamaControl/releases/latest/download/SambaControl-1.0.0-setup.exe) |

Die meisten PCs sind x64. Der Installer benötigt Windows 10 Version 1809 oder neuer; Windows 11 wird unterstützt. Für die App selbst sind keine Administratorrechte nötig. Der Server ist etwas anderes: Samba Control verbindet sich mit einem vorhandenen Linux-Server über SSH und verwaltet diesen Server. Der Server braucht also Samba, SSH und ein Konto mit den erforderlichen Rechten.

Wenn du unsicher bist: Für diese Version gibt es nur den normalen Windows-Installer. Ein portables Build wird noch nicht veröffentlicht.

Nach dem Veröffentlichen listet jede Release die Prüfsummen auf. Die App fragt beim Start keine lokalen Administratorrechte an und verändert dein Windows-System nicht, außer du nutzt ausdrücklich eine Funktion, die das tut.

## Was Samba Control kann

- **Serverprofile lokal speichern.** Server mit Name, Host, Port und SSH-Benutzer hinzufügen. Profile bleiben auf diesem Windows-Computer; Serverdaten bleiben auf dem Server.
- **Mit Passwort oder privatem Schlüssel verbinden.** Im Verbindungsdialog kannst du die Anmeldemethode wählen. Ein unbekannter Host-Key wird mit seinem Fingerabdruck angezeigt und muss bestätigt werden, bevor die Verbindung erneut versucht wird.
- **Passwort für Quick Connect speichern.** Wenn du das Passwort speichern möchtest, wird es auf diesem Windows-Computer mit der Windows-Datensicherung verschlüsselt und an deinen Windows-Benutzer gebunden. Es wird nicht im Serverprofil gespeichert. Quick Connect verbindet dann ohne erneutes Eingeben. Ein gespeichertes Passwort kannst du jederzeit löschen; beim Entfernen eines Profils wird auch das gespeicherte Passwort entfernt.
- **Server vor Änderungen prüfen.** Die lesende Prüfung zeigt Betriebssystem, Samba-Version, Konfiguration, Dienste und benötigte Befehle. Fehlt etwas, stehen die fehlenden Schritte und ein überprüfbarer Befehlplan zur Anzeige. Du bestätigst erst, dann werden Pakete installiert oder Dienste gestartet.
- **Samba-Benutzer verwalten.** Konten auflisten, Samba-Benutzer anlegen, Passwörter ändern und Konten löschen. Beim Anlegen eines Samba-Benutzers wird das passende Linux-Konto angelegt, wenn es fehlt, mit einer privaten Gruppe und einer Login-Shell ohne interaktiven SSH-Login. Beim Löschen eines Samba-Kontos bleibt das Linux-Konto erhalten. Bestehende SMB-Sitzungen werden vor einer Löschung oder Passwortänderung geschlossen; die App meldet, was passiert ist.
- **Samba-Gruppen verwalten.** Reguläre Gruppen mit Mitgliedern auflisten, Gruppen anlegen, Benutzer hinzufügen oder entfernen und leere Gruppen löschen, die keine primäre Gruppe eines Benutzers ist.
- **Freigaben anlegen und bearbeiten.** Pfad, Beschreibung, Schreibrecht und die benutzten Benutzer oder Gruppen festlegen. Der Ordner-Browser startet in einem vorhandenen Verzeichnis und kann fehlende Unterordner anlegen. Bei schreibbaren Freigaben prüft und setzt die App POSIX-Berechtigungen, sichert die Samba-Konfiguration, prüft sie mit `testparm`, lädt Samba neu, prüft die tatsächliche Freigabe und stellt sie bei einem falschen Ergebnis wieder her. Bestehende SMB-Sitzungen dieser Freigabe werden geschlossen, damit die neuen Regeln greifen.
- **Nachvollziehen, was die App gemacht hat.** Die App führt ihr eigenes Protokoll. Öffne **Einstellungen → Protokolle**, um die letzten Einträge zu lesen oder zu löschen. Die Protokolle liegen im Datenordner der App, nicht auf dem Server.
- **Zwei Sprachen in einer Oberfläche.** Die Oberfläche ist auf Deutsch und Englisch verfügbar. Die Wahl wird lokal gespeichert und unter **Einstellungen → Allgemein** geändert.

## Was die App nicht ist

Samba Control ersetzt weder Samba noch Windows Explorer. Anlegen und Bearbeiten von Freigaben ist unterstützt; Freigaben löschen und fortgeschrittene Berechtigungsverwaltung gehören noch nicht zu dieser Version. Windows-Konten, Domänen und Dateien auf dem Server werden ebenfalls nicht verwaltet. Beim Entfernen eines Serverprofils werden Samba-Freigaben, Benutzer oder Dateien auf dem Server nicht gelöscht.

## Installieren und verwenden

1. Installer herunterladen und starten. Zielordner wählen oder den Standard lassen.
2. **Samba Control** starten. Der erste Schritt fragt nach einem Serverprofil.
3. Profil anlegen: Spitzname, Hostname oder IP des Servers, Port standardmäßig 22 und SSH-Benutzer.
4. Verbinden. Bei einem neuen Host-Key den angezeigten Fingerabdruck prüfen und bestätigen.
5. **Serverprüfung** öffnen, um zu sehen, was der Server hat und was fehlt. Die geführte Vorbereitung erst nach Lesen des Befehlplans ausführen.
6. **Benutzer**, **Gruppen** oder **Freigaben** öffnen, um den Server zu verwalten. Schreibende Aktionen brauchen ein SSH-Konto mit den unten beschriebenen Rechten.

### Anforderungen

- Windows 10 Version 1809 oder neuer, 64-Bit.
- Ein Linux-Server mit Samba und SSH-Server.
- Ein SSH-Konto, das die Samba-Befehle ausführen kann. Passwortänderungen und Änderungen an Konten oder Gruppen brauchen das Recht für `pdbedit`, `smbpasswd`, `groupadd`, `usermod`, `gpasswd` und `groupdel`. Freigabeänderungen brauchen Schreibzugriff auf die Samba-Konfiguration und die Möglichkeit, Samba neu zu laden.
- Ein beschreibbarer Ordner für jede angelegte oder bearbeitete Freigabe.

Die App installiert Samba auf dem Server nicht selbst. Die geführte Vorbereitung kann fehlende Pakete installieren und Dienste starten, wenn der Server das zulässt; sonst sagt sie dir, was du manuell tun sollst.

## Einstellungen

- **Allgemein** — Sprache, Update-Prüfung gegen das in den Einstellungen hinterlegte Repository, Export und Import von Profilen und Server-Einstellungen.
- **Protokolle** — letzte App-Protokolleinträge, Aktualisieren und Löschen. Beim Löschen werden die lokalen Protokorddateien entfernt.

Die Version wird auf der Kachel „Updates“ angezeigt, damit du sie mit der Release vergleichen kannst. Entwickler- und Autornamen werden bewusst nicht in der App angezeigt; der öffentliche Ort des Projekts ist das GitHub-Repository.

## Sicherheit

- SSH-private Schlüssel werden nur im Speicher für die Verbindung verwendet; Schlüssel und Passphrase werden nicht gespeichert.
- Gespeicherte SSH-Passwörter sind mit Windows DPAPI verschlüsselt und lassen sich nur mit deinem Windows-Benutzer auf diesem Rechner entschlüsseln. Auf einem anderen Rechner oder in einem anderen Windows-Konto ist das gespeicherte Passwort nicht nutzbar.
- Die App sendet deine Serverzugangsdaten nicht irgendwohin. Sie kontaktiert nur den Server, zu dem du verbindest, und bei der Update-Prüfung das in den Einstellungen festgelegte GitHub-Repository.
- Nutze möglichst ein separates SSH-Konto für die Samba-Verwaltung und halte SSH-Berechtigungen und Server-Firewallregeln nach deiner normalen Sicherheitspraxis.

## Doku

- [Englisches README](../../README.md)
- [Deutsch](README.md)

## Aus dem Quellcode bauen

Die App ist eine Wails-Desktop-App: Go im Backend, React und TypeScript im Frontend.

Voraussetzungen: Go, Node.js, npm und die Wails-CLI. Unter Windows wird die WebView2-Runtime benötigt.

```sh
wails dev
```

Windows-Executable bauen:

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

Die Go-Tests liegen in `tests/`; die React-Tests in `frontend/tests/`.

## Lizenz

MIT. Siehe [LICENSE](../../LICENSE).

MIT passt für dieses Projekt: private, kommerzielle und organisatorische Nutzung, Änderungen und Weitergabe sind erlaubt, mit einfachen Regeln. AGPL würde eine Quelloffenlegungspflicht bei Netzwerknutzung hinzufügen; das ist nur sinnvoll, wenn du das speziell willst. Dieses Projekt nutzt MIT.

Copyright © 2026 Nexus633