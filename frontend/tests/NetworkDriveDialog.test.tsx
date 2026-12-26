// @vitest-environment jsdom
import { afterEach, describe, expect, it } from "vitest";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import App from "../src/App";
import { installBackend } from "./fixtures";

afterEach(() => {
  cleanup();
  localStorage.clear();
  Object.defineProperty(window, "go", { configurable: true, value: undefined });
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
  expect(await screen.findByText("Als Laufwerk Z: eingebunden")).toBeTruthy();
}

describe("Netzlaufwerk-Dialoge", () => {
  it("fragt vor der Zwangstrennung und aktualisiert nach Erfolg", async () => {
    const backend = installBackend();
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
    expect(screen.queryByText(/Verbindung erzwingen/i)).toBeNull();

    fireEvent.click(
      within(normalDialog).getByRole("button", { name: "Abbrechen" }),
    );
    await waitFor(() => expect(screen.queryByRole("alertdialog")).toBeNull());
  });
});
