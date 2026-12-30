# Zu Samba Control beitragen

**[English](../../CONTRIBUTING.md)** · **Deutsch**

Vielen Dank für dein Interesse an **Samba Control**! Fehlerberichte, Feature-Ideen, Verbesserungen an Dokumentation/Wiki, Übersetzungen und Pull Requests sind herzlich willkommen (auf **Deutsch** oder **Englisch**).

---

## Möglichkeiten mitzuwirken

- **Bugs melden & Features vorschlagen:** Nutze unsere GitHub-Issue-Vorlagen (`.github/ISSUE_TEMPLATE/`). Prüfe bitte vorab das [Wiki](https://nexus633.github.io/SambaControl/wiki.html) und die [Roadmap](../../ROADMAP.md).
- **Dokumentation & Übersetzungen:** Halte UI-Texte in `frontend/src/lang/de.json` und `frontend/src/lang/en.json` sowie Wiki-Texte in `docs/wiki.html` und `docs/assets/lang/i18n.js` immer synchron.
- **Code-Beiträge:** Forke das Repository, erstelle einen Feature-/Fix-Branch auf Basis von **`dev`** und öffne einen Pull Request gegen **`dev`**.

---

## Entwicklungsumgebung

Voraussetzungen, Projektstruktur und Build-Befehle (`wails dev`, `wails build`, `Build.ps1`) findest du in [DEVELOPMENT.md](../../DEVELOPMENT.md).

### Commit-Stil

Bitte nutze **Conventional Commits**, z. B.:
- `feat(ssh): add SSH agent authentication`
- `fix(networkdrive): handle Error 1219 cleanup`
- `docs(wiki): document SSH key setup and revocation`

---

## Architektur-, Sicherheits- & Code-Regeln

Alle Code-Änderungen müssen die Richtlinien in [AGENTS.md](../../AGENTS.md) einhalten. Kurzfassung:

- **Sicherheit zuerst:**
  - Niemals Passwörter, Passphrases oder Private Keys im Klartext loggen oder speichern (lokale Passwörter über Windows DPAPI in `internal/credential`; Remote-Passwörter ausschließlich per `stdin`; Befehlsausgaben mit `redact(...)` bereinigen).
  - Strikte `known_hosts`-Prüfung beibehalten (`InsecureIgnoreHostKey` ist verboten).
  - Alle Benutzereingaben validieren und Remote-Shell-Parameter mit `shellQuote(...)` maskieren.
  - Für Remote-Linux-Pfade immer Go's POSIX-Paket `path` verwenden (niemals `path/filepath`).
  - Samba-Konfigurationsänderungen ausschließlich transaktional (`/etc/samba/backups`, `testparm -s`, Reload, automatisches Rollback).
- **Modularität & 400-Zeilen-Limit:**
  - Jede `.go`-, `.ts`-, `.tsx`- und Test-Datei darf **maximal 400 Zeilen** haben. Neue Funktionen in fokussierte Domain-Module auslagern.
  - `main.go` und `internal/appcore/` bleiben schlanke Wails-Bridges; Fachlogik gehört nach `internal/<domain>/`.
  - Alle Go-Tests liegen zentral in `tests/` (`package tests`, keine `*_test.go` in `internal/` oder im Root) und verzichten auf blinde `t.Skip`-Lücken unter Windows.
- **i18n:** Keine hartkodierten UI-Texte; `frontend/src/lang/de.json` und `frontend/src/lang/en.json` immer vollständig synchron halten.

---

## Verpflichtende Checks vor einem Pull Request

```sh
go test ./...
go vet ./...
cd frontend && npm test && npm run build
wails build
```

Alle Prüfungen müssen vor dem Review fehlerfrei durchlaufen.
