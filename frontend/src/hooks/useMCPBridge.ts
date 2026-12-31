import { useEffect, useRef, useState } from "react";
import { onMCPDataChanged, onMCPSessionChanged } from "../mcpApi";

const MCP_SESSION_STALE_MS = 35_000;

type Options = {
  selectedProfileId: string | null;
  selectedConnected: boolean;
  refreshProfiles: () => Promise<void>;
  refreshShares: (profileId: string) => Promise<void>;
  refreshProbe: (profileId: string) => Promise<void>;
  refreshAppSettings?: () => Promise<void>;
};

export function useMCPBridge({
  selectedProfileId,
  selectedConnected,
  refreshProfiles,
  refreshShares,
  refreshProbe,
  refreshAppSettings,
}: Options) {
  const [mcpActive, setMcpActive] = useState(false);
  const [mcpConnectedIDs, setMcpConnectedIDs] = useState<string[]>([]);

  useEffect(() => {
    let staleTimer: ReturnType<typeof setTimeout> | null = null;
    const clearStale = () => {
      if (staleTimer !== null) {
        clearTimeout(staleTimer);
        staleTimer = null;
      }
    };
    const offSession = onMCPSessionChanged((event) => {
      clearStale();
      if (event.action === "stopped") {
        setMcpActive(false);
        setMcpConnectedIDs([]);
        return;
      }
      setMcpActive(true);
      setMcpConnectedIDs(
        Array.isArray(event.connectedProfileIds)
          ? event.connectedProfileIds
          : [],
      );
      staleTimer = setTimeout(() => {
        setMcpActive(false);
        setMcpConnectedIDs([]);
      }, MCP_SESSION_STALE_MS);
    });
    return () => {
      clearStale();
      offSession();
    };
  }, []);

  useEffect(() => {
    return onMCPDataChanged((event) => {
      void refreshProfiles();
      if (event.scope === "appSettings" || event.scope === "all") {
        void refreshAppSettings?.();
      }
      if (
        selectedConnected &&
        selectedProfileId &&
        (!event.profileId ||
          event.profileId === selectedProfileId ||
          event.scope === "all")
      ) {
        if (
          event.scope === "shares" ||
          event.scope === "serverSettings" ||
          event.scope === "all"
        ) {
          void refreshShares(selectedProfileId);
        }
        if (
          event.scope === "probe" ||
          event.scope === "firewall" ||
          event.scope === "selinux" ||
          event.scope === "all"
        ) {
          void refreshProbe(selectedProfileId);
        }
      }
    });
  }, [
    selectedProfileId,
    selectedConnected,
    refreshProfiles,
    refreshShares,
    refreshProbe,
    refreshAppSettings,
  ]);

  return { mcpActive, mcpConnectedIDs };
}

export function useMCPRefresh(
  profileID: string,
  enabled: boolean,
  scopes: string[],
  onRefresh: () => void,
) {
  const onRefreshRef = useRef(onRefresh);
  onRefreshRef.current = onRefresh;
  const scopeKey = scopes.join(",");

  useEffect(() => {
    if (!enabled) return;
    const allowed = scopeKey.split(",");
    return onMCPDataChanged((event) => {
      if (!allowed.includes(event.scope)) return;
      if (event.profileId && event.profileId !== profileID && event.scope !== "all") {
        return;
      }
      onRefreshRef.current();
    });
  }, [profileID, enabled, scopeKey]);
}
