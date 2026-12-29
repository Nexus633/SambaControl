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
import SharesPanel from "../src/components/SharesPanel";
import { LanguageProvider } from "../src/i18n";
import { ToastProvider } from "../src/components/Toast";
import { formatStorageBytes } from "../src/lib/storageFormat";
import { installBackend } from "./fixtures";

afterEach(() => {
  cleanup();
  localStorage.clear();
  Object.defineProperty(window, "go", { configurable: true, value: undefined });
});

describe("Speicher-Einheiten & Freigaben-Speicherplatz", () => {
  it("formatiert Speichergrößen für Binär (IEC), Dezimal (SI) und Klassisch (1024) sowie feste Einheiten", () => {
    const tenGiB = 10 * 1024 ** 3;
    expect(
      formatStorageBytes(tenGiB, { system: "binary", scale: "auto" }, "de"),
    ).toBe("10 GiB");
    expect(
      formatStorageBytes(tenGiB, { system: "decimal", scale: "auto" }, "en"),
    ).toBe("10.7 GB");
    expect(
      formatStorageBytes(tenGiB, { system: "windows", scale: "auto" }, "de"),
    ).toBe("10 GB");
    expect(
      formatStorageBytes(tenGiB, { system: "binary", scale: "m" }, "de"),
    ).toBe("10.240 MiB");
    expect(
      formatStorageBytes(tenGiB, { system: "decimal", scale: "t" }, "en"),
    ).toBe("0.01 TB");
    expect(
      formatStorageBytes(-5, { system: "binary", scale: "auto" }, "de"),
    ).toBe("0 B");
  });

  it("zeigt Speicherplatz-Balken und Schwellenwertklassen in SharesPanel", () => {
    installBackend();
    const { container } = render(
      <LanguageProvider>
        <ToastProvider>
          <SharesPanel
            profileID="srv-1"
            host="192.168.1.20"
            loading={false}
            showSpecialShares={false}
            storageFormat={{ system: "binary", scale: "g" }}
            shares={[
              {
                name: "media",
                path: "/srv/media",
                comment: "",
                readOnly: false,
                validUsers: "",
                special: false,
                available: true,
                diskUsage: {
                  totalBytes: 100 * 1024 ** 3,
                  usedBytes: 96 * 1024 ** 3,
                  availableBytes: 4 * 1024 ** 3,
                  usedPercent: 96,
                  mountPoint: "/srv",
                },
              },
              {
                name: "docs",
                path: "/srv/docs",
                comment: "",
                readOnly: true,
                validUsers: "",
                special: false,
                available: true,
              },
            ]}
            onRefresh={() => undefined}
            onCreateShare={() => undefined}
            onEdit={() => undefined}
            onDelete={() => undefined}
          />
        </ToastProvider>
      </LanguageProvider>,
    );

    expect(screen.getByText("4 GiB frei von 100 GiB")).toBeTruthy();
    const dangerBar = container.querySelector(".share-disk-bar-fill.is-danger");
    expect(dangerBar).toBeTruthy();
    expect(container.querySelectorAll(".share-disk-usage")).toHaveLength(1);
  });

  it("speichert geänderte Speicher-Einheiten in den App-Einstellungen und aktualisiert die Freigaben-Anzeige", async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({
      connected: true,
      requiresTrust: false,
    });
    backend.ListShares.mockResolvedValue([
      {
        name: "public",
        path: "/srv/public",
        comment: "",
        readOnly: false,
        validUsers: "",
        special: false,
        available: true,
        diskUsage: {
          totalBytes: 10 * 1024 ** 3,
          usedBytes: 2 * 1024 ** 3,
          availableBytes: 8 * 1024 ** 3,
          usedPercent: 20,
          mountPoint: "/srv",
        },
      },
    ]);

    render(<App />);
    await waitFor(() =>
      expect(screen.getByRole("button", { name: /^NAS Zuhause/ })).toBeTruthy(),
    );

    fireEvent.click(screen.getByRole("button", { name: "SSH verbinden" }));
    fireEvent.change(screen.getByLabelText("SSH-Passwort"), {
      target: { value: "secret" },
    });
    fireEvent.click(
      screen.getByRole("button", { name: "SSH-Verbindung starten" }),
    );
    await within(screen.getByRole("banner")).findByText("Verbunden");
    fireEvent.click(await screen.findByRole("tab", { name: "Freigaben" }));
    expect(await screen.findByText("8 GiB frei von 10 GiB")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: /App-Einstellungen/i }));
    const systemSelect = await screen.findByLabelText("Einheitensystem");
    const scaleSelect = screen.getByLabelText("Anzeige-Einheit");

    fireEvent.change(systemSelect, { target: { value: "windows" } });
    fireEvent.change(scaleSelect, { target: { value: "m" } });
    expect(backend.SaveAppSettings).not.toHaveBeenCalled();

    fireEvent.click(screen.getByRole("button", { name: "Speichern" }));
    await waitFor(() =>
      expect(backend.SaveAppSettings).toHaveBeenCalledWith(
        expect.objectContaining({
          storageUnitSystem: "windows",
          storageUnitScale: "m",
        }),
      ),
    );
    expect(screen.getByText(/Vorschau \(10 GiB\): 10\.240 MB/)).toBeTruthy();
    expect(await screen.findByText("App-Einstellungen gespeichert.")).toBeTruthy();
    await waitFor(() =>
      expect(
        (screen.getByRole("button", { name: "Zurück" }) as HTMLButtonElement)
          .disabled,
      ).toBe(false),
    );

    fireEvent.click(screen.getByRole("button", { name: "Zurück" }));
    expect(
      await screen.findByText("8.192 MB frei von 10.240 MB"),
    ).toBeTruthy();
  });
});
