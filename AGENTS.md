# AGENTS.md — Entwicklungsrichtlinien für SambaControl

Qualität, Sicherheit und Wartbarkeit haben in diesem Repository oberste Priorität. Jede Änderung durch KI-Agenten oder Entwickler muss die folgenden Regeln verbindlich einhalten.

---

## 1. Qualität & Sicherheit (A und O)

- **Keine Secrets im Klartext:** Passwörter, Private Keys und Passphrases dürfen niemals in Logs, Fehlermeldungen, `profiles.json`, `settings.json` oder Git landen.
  - Lokale Passwörter werden ausschließlich über den geschützten Store (`internal/credential` / Windows DPAPI) gespeichert.
  - Remote-Passwörter (z. B. `pdbedit`, `smbpasswd`) werden ausschließlich über `stdin` übergeben, niemals als CLI-Argument.
  - Fehlerausgaben nativer Befehle müssen vor dem Logging mit `redact(...)` bereinigt werden.
- **Strikte SSH-Sicherheit:** `known_hosts`-Prüfung darf niemals deaktiviert oder abgeschwächt werden (`InsecureIgnoreHostKey` ist verboten). Unbekannte Host-Keys erfordern immer eine explizite Nutzerbestätigung.
- **Eingabevalidierung & Command Injection:** Alle Benutzereingaben (Hostnamen, Freigabenamen, Pfade, Benutzer- und Gruppennamen, Laufwerksbuchstaben) müssen vor der Verwendung strikt validiert werden. Jeder dynamische Parameter in Remote-Shell-Befehlen muss mit `shellQuote(...)` maskiert werden.
- **Remote- vs. lokale Pfade:** Für Remote-Linux-Pfade (Samba-Freigaben, Log-Dateien, Drop-ins) ist zwingend das Paket `path` (POSIX `/` ) zu verwenden — niemals `path/filepath` (das unter Windows `\` erzeugt).
- **Transaktionale Samba-Konfiguration:** Änderungen an `smb.conf` / Drop-ins unter `/etc/samba/smb.d` erfolgen ausschließlich transaktional mit Backup in `/etc/samba/backups`, `testparm -s`-Validierung, Reload und automatischem Rollback bei Fehlern.
- **Keine stummen Fehler:** Fehler dürfen niemals lautlos verschluckt werden (kein leeres `.catch(() => {})` oder ignoriertes `error`). Fehler müssen sauber behandelt, an den Nutzer gemeldet oder im `applog` protokolliert werden.

---

## 2. Modularität, Schichten & 400-Zeilen-Limit

- **Harte Obergrenze: max. 400 Zeilen pro Quelldatei** (gilt für `.go`, `.ts`, `.tsx` sowie Testdateien).
  - Wird eine Datei größer als ~350 Zeilen oder übernimmt mehrere Aufgaben, ist sie rechtzeitig nach Domains/Verantwortlichkeiten aufzuteilen.
  - Bestehende Dateien > 400 Zeilen (z. B. `app.go`, `App.tsx`, `sshApi.ts`) dürfen nicht weiter aufgebläht werden; neue Funktionen gehören in eigene, fokussierte Module.
- **Saubere Schichttrennung:**
  - **Backend-Bridge (`main.go` + `internal/appcore/`):** Nur Wails-Methoden, Input-Weiterleitung, Session-Lookup, Logging und Mapping auf stabile Fehlercodes. Keine Business- oder Shell-Logik in `internal/appcore/`.
  - **Domain-Pakete (`internal/<domain>`):** Fachlogik, Validierung, Kommando-Ausführung und Parsing sauber gekapselt.
  - **Frontend (`frontend/src/`):** Klare Trennung in `sshApi.ts` (RPC-Wrapper), `models/` (Typen), `hooks/` (State/Actions), `lib/` (Hilfsfunktionen) und `components/` (UI).
- **Keine Duplikate:** Wiederkehrende Logik (z. B. Fehler-Wrapping, Benachrichtigungen, `shellQuote`, Dialoge) in zentrale Helper auslagern.
- **Plattform-Spezifika sauber kapseln:** OS-abhängiger Code gehört in `*_windows.go` / `*_other.go` mit Build-Tags (`//go:build windows` / `//go:build !windows`). Ausgaben von Windows-Konsolenprogrammen (`net.exe` etc.) müssen über die aktive OEM-Codepage (`GetOEMCP` / CP850) dekodiert werden, sofern sie kein gültiges UTF-8 sind.

---

## 3. Lokalisierung (i18n)

- **Keine hartkodierten UI-Texte:** Alle sichtbaren Texte, Labels, Fehlermeldungen, Tooltips, Toast- und Benachrichtigungstexte gehören ausschließlich in `frontend/src/lang/de.json` und `frontend/src/lang/en.json`.
- **Synchronität:** Jeder neue oder geänderte Key muss immer vollständig in **allen** Sprachdateien gepflegt werden (geprüft durch `i18n.test.ts`).
- **Backend-Frontend-Vertrag:** Wails-Methoden liefern an der Grenze stabile Fehlercodes (z. B. `network-drive-detach-in-use`), die im Frontend übersetzt werden. Technische Rohausgaben bleiben im App-Log (`applog`).

---

## 4. Tests & Verifikation

- **Testabdeckung:** Jede neue Funktion und jeder Bugfix erfordert passende Unit- oder Integrationstests (inkl. Edge Cases, Fehlerpfaden und Sicherheitsprüfungen).
- **Test-Ablage:** Alle Go-Tests liegen zentral und getrennt vom Produktivcode im Verzeichnis `tests/` (`package tests`); weder im Root-Verzeichnis noch unter `internal/` liegen `*_test.go`-Dateien.
- **Keine blinden `t.Skip`-Lücken auf Windows:** Kernlogik (Argumentbau, Output-Parsing, Codepage-Dekodierung, Fehlererkennung) muss in reine, plattformunabhängige Funktionen ausgelagert und auf Windows **ohne** `t.Skip` getestet werden.
- **Desktop-Integration prüfen:** Wenn Wails-Laufzeitfunktionen (z. B. Benachrichtigungen, Dateidialoge) genutzt werden, sicherstellen, dass Initialisierung (`InitializeNotifications`) und Cleanup im App-Lifecycle verdrahtet sind.
- **Verpflichtende Checks vor Abschluss einer Aufgabe:**
  1. `go test ./...` (ohne Fehler)
  2. `go vet ./...` (ohne Warnungen)
  3. `cd frontend && npm test && npm run build` (alle Tests grün, TypeScript/Vite-Build fehlerfrei)
  4. `wails build` (bei Änderungen an Go-Code, `app.go`, Assets oder Wails-Bindings)

---

## 5. Code-Hygiene & Dokumentation

- **Minimaler Fußabdruck:** Keine ungenutzten Abhängigkeiten, kein toter Code, keine Debug-Überreste.
- **Kommentare:** Kurze Docstrings für öffentliche Typen/Funktionen; Kommentare erklären das *Warum*, nicht das offensichtliche *Was*.
- **Doku synchron halten:** Bei Änderungen an Build, Architektur oder Features `README.md`, `docs/de/README.md` und `DEVELOPMENT.md` aktuell halten.
