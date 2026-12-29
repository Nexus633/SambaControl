// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import App from "../src/App";
import NetworkDriveDialog from "../src/components/NetworkDriveDialog";
import NetworkDriveDialogs from "../src/components/NetworkDriveDialogs";
import { LanguageProvider } from "../src/i18n";
import { ToastProvider } from "../src/components/Toast";
import { installBackend } from "./fixtures";

afterEach(() => {
  cleanup();
  localStorage.clear();
  Object.defineProperty(window, "go", { configurable: true, value: undefined });
  Object.defineProperty(window, "runtime", {
    configurable: true,
    value: undefined,
  });
});

async function mountMappedDrive(backend: ReturnType<typeof installBackend>) {
  backend.ConnectServer.mockResolvedValue({
    connected: true,
    requiresTrust: false,
  });
  backend.ListShares.mockResolvedValue([
    {
      name: "public",
      path: "/srv/samba/public",
      comment: "",
      readOnly: false,
      validUsers: "",
      special: false,
      available: true,
    },
    {
      name: "archive",
      path: "/srv/archive",
      comment: "",
      readOnly: true,
      validUsers: "",
      special: false,
      available: true,
    },
  ]);
  backend.ListNetworkDriveMappings.mockResolvedValueOnce([
    {
      Drive: "Z:",
      RemotePath:
        String.fromCharCode(92, 92) +
        "192.168.1.20" +
        String.fromCharCode(92) +
        "public",
      Status: "OK",
    },
  ]).mockResolvedValue([]);

  render(<App />);
  await waitFor(() =>
    expect(screen.getByRole("button", { name: /^NAS Zuhause/ })).toBeTruthy(),
  );

  fireEvent.click(screen.getByRole("button", { name: "SSH verbinden" }));
  fireEvent.change(screen.getByLabelText("SSH-Passwort"), {
    target: { value: "ephemeral-secret" },
  });
  fireEvent.click(
    screen.getByRole("button", { name: "SSH-Verbindung starten" }),
  );
  await within(screen.getByRole("banner")).findByText("Verbunden");
  fireEvent.click(await screen.findByRole("tab", { name: "Freigaben" }));
  expect(await screen.findByText("Als Laufwerk Z: eingebunden")).toBeTruthy();
}

describe("Netzlaufwerk-Dialoge", () => {
  it("fragt vor der Zwangstrennung und aktualisiert nach Erfolg", async () => {
    const backend = installBackend();
    const sendNotification = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(window, "runtime", {
      configurable: true,
      value: { SendNotification: sendNotification },
    });
    await mountMappedDrive(backend);
    backend.RemoveNetworkDrive.mockRejectedValueOnce(
      new Error("network-drive-detach-in-use: Z:"),
    );

    const region = screen.getByRole("region", { name: /Freigaben/ });
    fireEvent.click(within(region).getByRole("button", { name: "Trennen" }));
    const normalDialog = await screen.findByRole("alertdialog");
    fireEvent.click(
      within(normalDialog).getByRole("button", { name: "Trennen" }),
    );

    await waitFor(() =>
      expect(backend.RemoveNetworkDrive).toHaveBeenCalledWith("Z:"),
    );
    const forceDialog = await screen.findByRole("alertdialog");
    expect(
      within(forceDialog).getByRole("heading", { name: /erzwingen/i }),
    ).toBeTruthy();
    fireEvent.click(
      within(forceDialog).getByRole("button", { name: "Erzwingen" }),
    );

    await waitFor(() =>
      expect(backend.ForceRemoveNetworkDrive).toHaveBeenCalledWith("Z:"),
    );
    expect(
      await screen.findByText(/Netzlaufwerk Z: für Freigabe public getrennt/),
    ).toBeTruthy();
    expect(sendNotification).toHaveBeenCalledWith(
      expect.objectContaining({
        id: "network-drive-detached",
        title: "Netzlaufwerk getrennt",
        body: "Z: für Freigabe public",
      }),
    );
  });

  it("zeigt Toast und native Benachrichtigung nach dem Verbinden", async () => {
    const backend = installBackend();
    const sendNotification = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(window, "runtime", {
      configurable: true,
      value: { SendNotification: sendNotification },
    });
    backend.ListSambaUsers.mockResolvedValue([{ name: "user", uid: "1000" }]);
    backend.ListSambaGroups.mockResolvedValue([]);
    backend.AddNetworkDrive.mockResolvedValue(undefined);

    render(
      <LanguageProvider>
        <ToastProvider>
          <NetworkDriveDialog
            profileID="profile"
            shares={[
              {
                name: "archive",
                path: "/srv/archive",
                comment: "",
                readOnly: false,
                validUsers: "",
                special: false,
                available: true,
              },
            ]}
            driveLetters={["C:"]}
            onClose={vi.fn()}
            onMapped={vi.fn()}
          />
        </ToastProvider>
      </LanguageProvider>,
    );

    const dialog = await screen.findByRole("dialog");
    fireEvent.change(within(dialog).getByLabelText("Benutzer"), {
      target: { value: "user" },
    });
    fireEvent.change(within(dialog).getByLabelText("Passwort"), {
      target: { value: "secret" },
    });
    fireEvent.click(
      within(dialog).getByRole("button", { name: /Netzlaufwerk hinzufügen/i }),
    );

    await waitFor(() => expect(backend.AddNetworkDrive).toHaveBeenCalled());
    expect(
      await screen.findByText(/Netzlaufwerk C: für Freigabe archive verbunden/),
    ).toBeTruthy();
    expect(sendNotification).toHaveBeenCalledWith(
      expect.objectContaining({
        id: "network-drive-added",
        title: "Netzlaufwerk verbunden",
        body: "C: für Freigabe archive",
      }),
    );
  });

  it("nutzt im Trenn-Prompt das tatsächliche Laufwerk statt Z:", async () => {
    const backend = installBackend();
    backend.RemoveNetworkDrive.mockRejectedValue(
      new Error("network-drive-detach-failed: J:"),
    );
    const onChanged = vi.fn();
    const onClose = vi.fn();
    render(
      <LanguageProvider>
        <ToastProvider>
          <NetworkDriveDialogs
            target={{
              drive: "J:",
              remotePath: "\\\\server\\Testr",
              status: "OK",
            }}
            getShareName={() => "Testr"}
            onClose={onClose}
            onChanged={onChanged}
          />
        </ToastProvider>
      </LanguageProvider>,
    );

    fireEvent.click(screen.getByRole("button", { name: "Trennen" }));
    const dialog = await screen.findByRole("alertdialog");
    expect(within(dialog).getAllByText(/Suche auf J:/).length).toBeGreaterThan(
      0,
    );
    expect(within(dialog).queryAllByText(/Suche auf Z:/)).toHaveLength(0);
    expect(onChanged).not.toHaveBeenCalled();
    expect(onClose).not.toHaveBeenCalled();
  });

  it("zeigt nach fehlgeschlagener Zwangstrennung einen separaten Schließen-Dialog", async () => {
    const backend = installBackend();
    await mountMappedDrive(backend);
    backend.RemoveNetworkDrive.mockRejectedValueOnce(
      new Error("network-drive-detach-in-use: Z:"),
    );
    backend.ForceRemoveNetworkDrive.mockRejectedValueOnce(
      new Error("network-drive-force-remove-failed: Z:"),
    );

    const region = screen.getByRole("region", { name: /Freigaben/ });
    fireEvent.click(within(region).getByRole("button", { name: "Trennen" }));
    const normalDialog = await screen.findByRole("alertdialog");
    fireEvent.click(
      within(normalDialog).getByRole("button", { name: "Trennen" }),
    );

    await waitFor(() =>
      expect(backend.RemoveNetworkDrive).toHaveBeenCalledWith("Z:"),
    );
    const forceDialog = await screen.findByRole("alertdialog");
    fireEvent.click(
      within(forceDialog).getByRole("button", { name: "Erzwingen" }),
    );

    const failureDialog = await screen.findByRole("alertdialog");
    expect(
      within(failureDialog).getByRole("heading", {
        name: /Zwangstrennung fehlgeschlagen/i,
      }),
    ).toBeTruthy();
    expect(
      within(failureDialog).getByRole("button", { name: "Schließen" }),
    ).toBeTruthy();
    expect(
      within(failureDialog).queryByRole("button", { name: "Abbrechen" }),
    ).toBeNull();

    fireEvent.click(
      within(failureDialog).getByRole("button", { name: "Schließen" }),
    );
    await waitFor(() => expect(screen.queryByRole("alertdialog")).toBeNull());
    expect(
      within(region).getByRole("button", { name: "Trennen" }),
    ).toBeTruthy();
  });

  it("zeigt einen übersetzten normalen Fehler ohne Zwangsoption", async () => {
    const backend = installBackend();
    await mountMappedDrive(backend);
    backend.RemoveNetworkDrive.mockRejectedValueOnce(
      new Error("network-drive-detach-failed: Z:"),
    );

    const region = screen.getByRole("region", { name: /Freigaben/ });
    fireEvent.click(within(region).getByRole("button", { name: "Trennen" }));
    const normalDialog = await screen.findByRole("alertdialog");
    fireEvent.click(
      within(normalDialog).getByRole("button", { name: "Trennen" }),
    );

    await waitFor(() =>
      expect(
        within(normalDialog).getByText(/konnte nicht getrennt werden/i),
      ).toBeTruthy(),
    );
    expect(screen.queryByText(/Trennung erzwingen/i)).toBeNull();

    fireEvent.click(
      within(normalDialog).getByRole("button", { name: "Abbrechen" }),
    );
    await waitFor(() => expect(screen.queryByRole("alertdialog")).toBeNull());
  });

  it("protokolliert Fehler bei nativer Benachrichtigung im App-Log", async () => {
    const backend = installBackend();
    const sendNotification = vi
      .fn()
      .mockRejectedValue(new Error("toast init missing"));
    Object.defineProperty(window, "runtime", {
      configurable: true,
      value: { SendNotification: sendNotification },
    });
    backend.ListSambaUsers.mockResolvedValue([{ name: "user", uid: "1000" }]);
    backend.ListSambaGroups.mockResolvedValue([]);
    backend.AddNetworkDrive.mockResolvedValue(undefined);

    render(
      <LanguageProvider>
        <ToastProvider>
          <NetworkDriveDialog
            profileID="profile"
            shares={[
              {
                name: "archive",
                path: "/srv/archive",
                comment: "",
                readOnly: false,
                validUsers: "",
                special: false,
                available: true,
              },
            ]}
            driveLetters={["C:"]}
            onClose={vi.fn()}
            onMapped={vi.fn()}
          />
        </ToastProvider>
      </LanguageProvider>,
    );

    const dialog = await screen.findByRole("dialog");
    fireEvent.change(within(dialog).getByLabelText("Benutzer"), {
      target: { value: "user" },
    });
    fireEvent.change(within(dialog).getByLabelText("Passwort"), {
      target: { value: "secret" },
    });
    fireEvent.click(
      within(dialog).getByRole("button", { name: /Netzlaufwerk hinzufügen/i }),
    );

    await waitFor(() =>
      expect(backend.RecordAppEvent).toHaveBeenCalledWith(
        "error",
        "log.nativeNotificationFailed",
        "toast init missing",
      ),
    );
  });
});
