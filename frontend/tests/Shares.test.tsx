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

describe("Samba-Freigaben", () => {
  it("lists Samba shares over the active SSH session and refreshes them", async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({
      connected: true,
      requiresTrust: false,
    });
    backend.ListShares.mockResolvedValue([
      {
        name: "public",
        path: "/srv/samba/public",
        comment: "Shared files",
        readOnly: false,
        validUsers: "samba-test",
        special: false,
        available: true,
      },
      {
        name: "archive",
        path: "/srv/archive",
        comment: "Long term files",
        readOnly: true,
        validUsers: "",
        special: false,
        available: true,
      },
      {
        name: "homes",
        path: "/home",
        comment: "Home Directories",
        readOnly: false,
        validUsers: "%users",
        special: true,
        available: true,
      },
    ]);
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

    expect(backend.ListShares).toHaveBeenCalledWith("srv-1");
    expect(await screen.findByText("/srv/samba/public")).toBeTruthy();
    expect(screen.getByText("/srv/archive")).toBeTruthy();
    expect(screen.getAllByText("Lesen + Schreiben")).toHaveLength(1);
    expect(screen.getAllByText("Lesen").length).toBeGreaterThanOrEqual(1);
    expect(screen.getByText("Benutzer: samba-test")).toBeTruthy();
    expect(screen.queryByText("/home")).toBeNull();
    expect(screen.queryByText("Sonderfreigabe")).toBeNull();

    backend.ListShares.mockResolvedValue([
      {
        name: "archive",
        path: "/srv/archive",
        comment: "Long term files",
        readOnly: true,
        validUsers: "",
        special: false,
        available: true,
      },
    ]);
    fireEvent.click(
      within(screen.getByRole("region", { name: /Freigaben/ })).getByRole(
        "button",
        { name: "Aktualisieren" },
      ),
    );
    await waitFor(() =>
      expect(screen.queryByText("/srv/samba/public")).toBeNull(),
    );
    expect(backend.ListShares).toHaveBeenCalledTimes(2);
  });

  it("opens the network drive dialog preselected for the clicked share", async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({
      connected: true,
      requiresTrust: false,
    });
    backend.ListShares.mockResolvedValue([
      {
        name: "public",
        path: "/srv/samba/public",
        comment: "Shared files",
        readOnly: false,
        validUsers: "samba-test",
        special: false,
        available: true,
      },
      {
        name: "archive",
        path: "/srv/archive",
        comment: "Long term files",
        readOnly: true,
        validUsers: "",
        special: false,
        available: true,
      },
    ]);
    backend.ListNetworkDriveLetters.mockResolvedValue(["C:", "H:"]);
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

    const region = screen.getByRole("region", { name: /Freigaben/ });
    fireEvent.click(
      within(region).getAllByRole("button", {
        name: "Als Netzlaufwerk hinzufügen",
      })[0],
    );
    const dialog = await screen.findByRole("dialog", {
      name: "Netzlaufwerk hinzufügen",
    });
    expect(
      (within(dialog).getByLabelText("Freigabe") as HTMLSelectElement).value,
    ).toBe("public");
    expect(
      (within(dialog).getByLabelText("Laufwerk") as HTMLSelectElement).value,
    ).toBe("C:");
    expect(backend.ListNetworkDriveLetters).toHaveBeenCalledWith();
  });

  it("shows a mounted drive and detaches it", async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({
      connected: true,
      requiresTrust: false,
    });
    backend.ListShares.mockResolvedValue([
      {
        name: "public",
        path: "/srv/samba/public",
        comment: "Shared files",
        readOnly: false,
        validUsers: "samba-test",
        special: false,
        available: true,
      },
      {
        name: "archive",
        path: "/srv/archive",
        comment: "Long term files",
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
    const region = screen.getByRole("region", { name: /Freigaben/ });
    fireEvent.click(within(region).getByRole("button", { name: "Trennen" }));
    const dialog = await screen.findByRole("alertdialog");
    expect(within(dialog).getByText(/Z:/)).toBeTruthy();
    fireEvent.click(within(dialog).getByRole("button", { name: "Trennen" }));

    await waitFor(() =>
      expect(backend.RemoveNetworkDrive).toHaveBeenCalledWith("Z:"),
    );
    await waitFor(() =>
      expect(screen.queryByText("Als Laufwerk Z: eingebunden")).toBeNull(),
    );
  });

  it("shows special shares only when the app setting is enabled", async () => {
    const backend = installBackend();
    backend.GetAppSettings.mockResolvedValue({
      language: "",
      showSpecialShares: true,
    });
    backend.ConnectServer.mockResolvedValue({
      connected: true,
      requiresTrust: false,
    });
    backend.ListShares.mockResolvedValue([
      {
        name: "public",
        path: "/srv/samba/public",
        comment: "Shared files",
        readOnly: false,
        validUsers: "samba-test",
        special: false,
        available: true,
      },
      {
        name: "homes",
        path: "/home",
        comment: "Home Directories",
        readOnly: false,
        validUsers: "%users",
        special: true,
        available: true,
      },
    ]);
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

    expect(screen.getByText("/home")).toBeTruthy();
    expect(screen.getByText("Sonderfreigabe")).toBeTruthy();
    expect(screen.getByText("Samba verwaltet diese Freigabe")).toBeTruthy();
    expect(screen.getAllByText("Bearbeiten")).toHaveLength(1);
    expect(screen.getAllByText("Löschen")).toHaveLength(1);
  });

  it("shows an error when Samba shares cannot be read", async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({
      connected: true,
      requiresTrust: false,
    });
    backend.ListShares.mockRejectedValue(new Error("testparm failed"));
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

    expect(await screen.findByText(/testparm failed/)).toBeTruthy();
    expect(
      within(screen.getByRole("region", { name: /Freigaben/ })).getByRole(
        "button",
        { name: "Aktualisieren" },
      ),
    ).toBeTruthy();
  });

  it("deletes a share after confirmation and refreshes the list", async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({
      connected: true,
      requiresTrust: false,
    });
    backend.ListShares.mockResolvedValueOnce([
      {
        name: "public",
        path: "/srv/samba/public",
        comment: "Shared files",
        readOnly: false,
        validUsers: "samba-test",
        special: false,
        available: true,
      },
    ]);
    backend.ListShares.mockResolvedValueOnce([]);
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

    expect(await screen.findByText("/srv/samba/public")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Löschen" }));

    const dialog = await screen.findByRole("alertdialog");
    expect(within(dialog).getByText(/Freigabe public/)).toBeTruthy();
    fireEvent.click(within(dialog).getByRole("button", { name: "Löschen" }));

    await waitFor(() =>
      expect(backend.DeleteSambaShare).toHaveBeenCalledWith("srv-1", "public"),
    );
    await waitFor(() =>
      expect(screen.queryByText("/srv/samba/public")).toBeNull(),
    );
    expect(backend.ListShares).toHaveBeenCalledTimes(2);
  });
});
