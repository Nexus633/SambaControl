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
import NetworkDriveDialog from "../src/components/NetworkDriveDialog";
import { LanguageProvider } from "../src/i18n";
import { ToastProvider } from "../src/components/Toast";
import { installBackend } from "./fixtures";

afterEach(() => {
  cleanup();
  localStorage.clear();
  Object.defineProperty(window, "go", { configurable: true, value: undefined });
});

function renderDialog() {
  const onMapped = vi.fn();
  render(
    <LanguageProvider>
      <ToastProvider>
        <NetworkDriveDialog
          profileID="srv-1"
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
          driveLetters={["Z:"]}
          onClose={vi.fn()}
          onMapped={onMapped}
        />
      </ToastProvider>
    </LanguageProvider>,
  );
  return { onMapped };
}

describe("Netzlaufwerk Fehler-1219-Bereinigung", () => {
  it("bietet bei Fehler 1219 die Server-Bereinigung an und verbindet danach erneut", async () => {
    const backend = installBackend();
    backend.ListSambaUsers.mockResolvedValue([{ name: "alice", uid: "1001" }]);
    backend.ListSambaGroups.mockResolvedValue([]);
    backend.AddNetworkDrive.mockRejectedValueOnce(
      new Error("network-drive-error-1219: Z:"),
    ).mockResolvedValueOnce(undefined);
    backend.CleanupServerNetworkSessions.mockResolvedValue(2);

    const { onMapped } = renderDialog();
    const dialog = await screen.findByRole("dialog");

    fireEvent.change(within(dialog).getByLabelText("Benutzer"), {
      target: { value: "alice" },
    });
    fireEvent.change(within(dialog).getByLabelText("Passwort"), {
      target: { value: "secret" },
    });
    fireEvent.click(
      within(dialog).getByRole("button", { name: /Netzlaufwerk hinzufügen/i }),
    );

    expect(
      await within(dialog).findByText(/Fehler 1219/i),
    ).toBeTruthy();

    const cleanupButton = within(dialog).getByRole("button", {
      name: /Server-Sitzungen bereinigen & erneut verbinden/i,
    });
    fireEvent.click(cleanupButton);

    await waitFor(() =>
      expect(backend.CleanupServerNetworkSessions).toHaveBeenCalledWith(
        "srv-1",
      ),
    );
    await waitFor(() => expect(backend.AddNetworkDrive).toHaveBeenCalledTimes(2));
    await waitFor(() => expect(onMapped).toHaveBeenCalledTimes(1));
  });

  it("zeigt eine übersetzte Fehlermeldung, wenn die Sitzungsbereinigung fehlschlägt", async () => {
    const backend = installBackend();
    backend.ListSambaUsers.mockResolvedValue([{ name: "alice", uid: "1001" }]);
    backend.ListSambaGroups.mockResolvedValue([]);
    backend.AddNetworkDrive.mockRejectedValueOnce(
      new Error("network-drive-error-1219: Z:"),
    );
    backend.CleanupServerNetworkSessions.mockRejectedValueOnce(
      new Error("network-drive-cleanup-failed"),
    );

    const { onMapped } = renderDialog();
    const dialog = await screen.findByRole("dialog");

    fireEvent.change(within(dialog).getByLabelText("Benutzer"), {
      target: { value: "alice" },
    });
    fireEvent.change(within(dialog).getByLabelText("Passwort"), {
      target: { value: "secret" },
    });
    fireEvent.click(
      within(dialog).getByRole("button", { name: /Netzlaufwerk hinzufügen/i }),
    );

    const cleanupButton = await within(dialog).findByRole("button", {
      name: /Server-Sitzungen bereinigen & erneut verbinden/i,
    });
    fireEvent.click(cleanupButton);

    expect(
      await within(dialog).findByText(
        /Alte Server-Sitzungen konnten nicht vollständig bereinigt werden/i,
      ),
    ).toBeTruthy();
    expect(onMapped).not.toHaveBeenCalled();
  });

  it("zeigt bei anderen Fehlern wie 1326 keinen 1219-Bereinigungsbutton", async () => {
    const backend = installBackend();
    backend.ListSambaUsers.mockResolvedValue([{ name: "alice", uid: "1001" }]);
    backend.ListSambaGroups.mockResolvedValue([]);
    backend.AddNetworkDrive.mockRejectedValueOnce(
      new Error(
        "Netzlaufwerk Z: konnte nicht verbunden werden. Benutzername oder Passwort sind falsch (Fehler 1326).",
      ),
    );

    renderDialog();
    const dialog = await screen.findByRole("dialog");

    fireEvent.change(within(dialog).getByLabelText("Benutzer"), {
      target: { value: "alice" },
    });
    fireEvent.change(within(dialog).getByLabelText("Passwort"), {
      target: { value: "wrong" },
    });
    fireEvent.click(
      within(dialog).getByRole("button", { name: /Netzlaufwerk hinzufügen/i }),
    );

    expect(await within(dialog).findByText(/Fehler 1326/i)).toBeTruthy();
    expect(
      within(dialog).queryByRole("button", {
        name: /Server-Sitzungen bereinigen & erneut verbinden/i,
      }),
    ).toBeNull();
  });

  it("wählt den einzigen freigegebenen Benutzer automatisch aus (auch beim Freigabenwechsel)", async () => {
    const backend = installBackend();
    backend.ListSambaUsers.mockResolvedValue([
      { name: "alice", uid: "1001" },
      { name: "bob", uid: "1002" },
      { name: "carol", uid: "1003" },
    ]);
    backend.ListSambaGroups.mockResolvedValue([
      { name: "team", gid: "2000", members: ["alice", "bob"] },
      { name: "ops", gid: "2001", members: ["bob", "carol"] },
      { name: "solo-group", gid: "2002", members: ["carol"] },
    ]);

    render(
      <LanguageProvider>
        <ToastProvider>
          <NetworkDriveDialog
            profileID="srv-1"
            shares={[
              {
                name: "solo",
                path: "/srv/solo",
                comment: "",
                readOnly: false,
                validUsers: "alice",
                special: false,
                available: true,
              },
              {
                name: "team-share",
                path: "/srv/team",
                comment: "",
                readOnly: false,
                validUsers: "@team",
                special: false,
                available: true,
              },
              {
                name: "ops-share",
                path: "/srv/ops",
                comment: "",
                readOnly: false,
                validUsers: "@ops",
                special: false,
                available: true,
              },
              {
                name: "group-solo",
                path: "/srv/group-solo",
                comment: "",
                readOnly: false,
                validUsers: "@solo-group",
                special: false,
                available: true,
              },
            ]}
            driveLetters={["Z:"]}
            onClose={vi.fn()}
            onMapped={vi.fn()}
          />
        </ToastProvider>
      </LanguageProvider>,
    );

    const dialog = await screen.findByRole("dialog");
    const userSelect = (await within(dialog).findByLabelText(
      "Benutzer",
    )) as HTMLSelectElement;

    await waitFor(() => expect(userSelect.value).toBe("alice"));

    const shareSelect = within(dialog).getByLabelText("Freigabe");
    fireEvent.change(shareSelect, { target: { value: "team-share" } });
    expect(within(userSelect).getByRole("option", { name: "alice" })).toBeTruthy();
    expect(within(userSelect).getByRole("option", { name: "bob" })).toBeTruthy();

    fireEvent.change(shareSelect, { target: { value: "ops-share" } });
    await waitFor(() => expect(userSelect.value).toBe(""));
    expect(within(userSelect).getByRole("option", { name: "bob" })).toBeTruthy();
    expect(within(userSelect).getByRole("option", { name: "carol" })).toBeTruthy();

    fireEvent.change(shareSelect, { target: { value: "group-solo" } });
    await waitFor(() => expect(userSelect.value).toBe("carol"));
  });

  it("verbindet Gast-Freigaben ohne Benutzername und Passwort", async () => {
    const backend = installBackend();
    backend.ListSambaUsers.mockResolvedValue([{ name: "alice", uid: "1001" }]);
    backend.ListSambaGroups.mockResolvedValue([]);
    backend.AddNetworkDrive.mockResolvedValue(undefined);

    const onMapped = vi.fn();
    render(
      <LanguageProvider>
        <ToastProvider>
          <NetworkDriveDialog
            profileID="srv-1"
            shares={[
              {
                name: "public",
                path: "/srv/public",
                comment: "",
                readOnly: true,
                validUsers: "",
                special: false,
                available: true,
                guestOK: true,
              },
              {
                name: "private",
                path: "/srv/private",
                comment: "",
                readOnly: false,
                validUsers: "alice",
                special: false,
                available: true,
                guestOK: false,
              },
            ]}
            driveLetters={["Z:"]}
            initialShareName="public"
            onClose={vi.fn()}
            onMapped={onMapped}
          />
        </ToastProvider>
      </LanguageProvider>,
    );

    const dialog = await screen.findByRole("dialog");
    const guestCheckbox = within(dialog).getByLabelText(
      /Als Gast ohne Benutzername und Passwort verbinden/i,
    ) as HTMLInputElement;
    expect(guestCheckbox.checked).toBe(true);
    expect(within(dialog).queryByLabelText("Benutzer")).toBeNull();
    expect(within(dialog).queryByLabelText("Passwort")).toBeNull();

    fireEvent.click(
      within(dialog).getByLabelText(
        /Laufwerk beim nächsten Anmelden automatisch wieder verbinden/i,
      ),
    );
    const submitButton = within(dialog).getByRole("button", {
      name: /Netzlaufwerk hinzufügen/i,
    }) as HTMLButtonElement;
    expect(submitButton.disabled).toBe(false);
    fireEvent.click(submitButton);

    await waitFor(() =>
      expect(backend.AddNetworkDrive).toHaveBeenCalledWith(
        "srv-1",
        "public",
        "Z:",
        "",
        "",
        true,
      ),
    );
    await waitFor(() => expect(onMapped).toHaveBeenCalledTimes(1));

    // Switching to a non-guest share restores User/Password inputs and requirement.
    fireEvent.change(within(dialog).getByLabelText("Freigabe"), {
      target: { value: "private" },
    });
    expect(within(dialog).getByLabelText("Benutzer")).toBeTruthy();
    expect(within(dialog).getByLabelText("Passwort")).toBeTruthy();
    expect(submitButton.disabled).toBe(true);
  });
});
