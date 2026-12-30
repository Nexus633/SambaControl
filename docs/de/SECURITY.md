# Sicherheitsrichtlinie (Security Policy)

**[English](../../SECURITY.md)** · **Deutsch**

## Unterstützte Versionen

| Version | Unterstützt |
| :--- | :--- |
| `v1.1.x` (aktuell) | Ja |
| `v1.2.x` (`dev` / in Entwicklung) | Ja |
| `< 1.1.0` | Nein |

---

## Sicherheitslücke melden

**Bitte melde Sicherheitslücken niemals öffentlich über normale GitHub-Issues.**

Nutze stattdessen den privaten Meldeweg über GitHub Security Advisories:
- **https://github.com/Nexus633/SambaControl/security/advisories/new**

Bitte gib dabei möglichst an:
- Beschreibung der Schwachstelle und mögliche Auswirkungen
- Schritte zur Reproduktion oder ein minimaler Proof-of-Concept
- Betroffene Version(en) und Umgebungsdetails (Windows / Linux-Distribution)

Du erhältst schnellstmöglich eine Rückmeldung; nach Verifizierung und Release eines Fixes stimmen wir die Veröffentlichung gemeinsam ab.

---

## Kurzüberblick zur Sicherheitsarchitektur

Samba Control ist auf klare lokale und entfernte Sicherheitsgrenzen ausgelegt:
- **SSH-Host-Key-Prüfung:** Nutzt die lokale OpenSSH-`known_hosts`-Datei und blockiert unbekannte oder geänderte Host-Keys bis zur ausdrücklichen Nutzerbestätigung.
- **Keine Secrets im Klartext:** Gespeicherte SSH-Passwörter werden benutzergebunden per Windows DPAPI verschlüsselt (`internal/credential`); Key-Passphrases und `sudo`-Passwörter bleiben ausschließlich für die aktive Sitzung im Arbeitsspeicher.
- **Sichere Befehlsausführung:** Remote-Parameter werden validiert und mit `shellQuote(...)` maskiert, Samba-Passwörter ausschließlich per `stdin` übergeben und sensible Werte aus Logs entfernt.
- **Transaktionale Samba-Änderungen:** Schreibvorgänge unter `/etc/samba/smb.d/` legen Backups in `/etc/samba/backups/` an, prüfen mit `testparm -s` und führen bei Fehlern automatisch ein Rollback aus.
- **Keine Telemetrie:** Samba Control kommuniziert ausschließlich mit deinen konfigurierten SSH-/SMB-Hosts sowie optional mit GitHub Releases zur Update-Prüfung.
