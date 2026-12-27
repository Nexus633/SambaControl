// @vitest-environment jsdom
import { act, renderHook } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import type { ReactNode } from "react";
import { LanguageProvider } from "../src/i18n";
import { useProfileActions } from "../src/hooks/useProfileActions";
import type { ServerProfile } from "../src/models/serverProfile";

vi.mock("../src/sshApi", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../src/sshApi")>();
  return {
    ...actual,
    disconnectServer: vi.fn().mockResolvedValue(undefined),
  };
});

import { disconnectServer } from "../src/sshApi";

const wrapper = ({ children }: { children: ReactNode }) => (
  <LanguageProvider>{children}</LanguageProvider>
);

describe("Profil-Aktionen", () => {
  it("zeigt im Trennen-Toast und Log den Profillnamen statt der ID", async () => {
    const profiles: ServerProfile[] = [
      {
        id: "p1",
        name: "NAS Zuhause",
        host: "nas.example",
        port: 22,
        username: "admin",
      },
    ];
    const notify = vi.fn();
    const addLog = vi.fn();
    const { result } = renderHook(
      () =>
        useProfileActions({
          profiles,
          setProfiles: vi.fn(),
          selectedId: "p1",
          setSelectedId: vi.fn(),
          connectedIDs: ["p1"],
          setConnectedIDs: vi.fn(),
          setStorageError: vi.fn(),
          setConnectionError: vi.fn(),
          refreshProfiles: vi.fn(async () => {}),
          notify,
          clearShareData: vi.fn(),
          addLog,
        }),
      { wrapper },
    );

    await act(async () => {
      await result.current.disconnectProfile("p1");
    });

    expect(disconnectServer).toHaveBeenCalledWith("p1");
    expect(notify).toHaveBeenCalledWith("NAS Zuhause getrennt");
    expect(addLog).toHaveBeenCalledWith(
      "success",
      "log.disconnectedServerNamed",
      "p1",
      { name: "NAS Zuhause" },
    );
  });
});
