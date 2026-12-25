# Samba Control — technical notes

For users, start with the project README: [English](README.md) or [German](docs/de/README.md).

This file records implementation and build details for maintainers. The user-facing README stays the source of truth for installation, features, security notes and licensing.

## Stack

- Go backend with Wails bindings.
- React and TypeScript frontend in `frontend/`.
- Local server profiles and server settings in the app's data store.
- SSH sessions with password or private-key authentication.
- Samba user/group management and share edits on the Linux server.

## Build

From the repository root, the desktop build is produced in `build/`:

```sh
wails build
```

The build uses `build/appicon.png` for the window/taskbar icon and `build/windows/icon.ico` for the Windows icon. `SambaCLient.jpeg` is the source artwork.

## Tests

```sh
go test ./...
go vet ./...

cd frontend
npm test
npm run build
```

Go tests are in `tests/`; frontend tests are in `frontend/tests/`.

## Packaging

The Inno Setup script is in `installer/SambaControl.iss`. It packages `build/bin/SambaControl.exe` and expects a Windows build from `wails build`. Build the installer with Inno Setup 6 from the `installer` directory:

```sh
cd installer
iscc SambaControl.iss
```

The output is written to `installer/dist/`. Note that Inno Setup 6.7 and later ask commercial users to purchase a license; use an appropriately licensed compiler if your distribution is commercial.