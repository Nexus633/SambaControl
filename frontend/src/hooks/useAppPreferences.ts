import { useCallback, useEffect, useState } from 'react';
import type { AuditLevel } from '../components/AuditLogProvider';
import { getAppSettings, saveAppSettings } from '../sshApi';

export function useAppPreferences(
  addLog: (level: AuditLevel, message: string, detail?: string, params?: Record<string, string>) => void,
) {
  const [loaded, setLoaded] = useState(false);
  const [showSpecialShares, setShowSpecialShares] = useState(false);
  const [autoCheckUpdates, setAutoCheckUpdates] = useState(false);

  useEffect(() => {
    let active = true;
    void getAppSettings()
      .then((saved) => {
        if (!active) return;
        setShowSpecialShares(Boolean(saved.showSpecialShares));
        setAutoCheckUpdates(Boolean(saved.autoCheckUpdates));
      })
      .catch((error: unknown) => {
        if (!active) return;
        const detail = error instanceof Error ? error.message : String(error);
        addLog('error', 'log.appSettingsLoadFailed', detail);
      })
      .finally(() => {
        if (active) setLoaded(true);
      });
    return () => {
      active = false;
    };
  }, []);

  const persistSetting = useCallback(
    (patch: { showSpecialShares?: boolean; autoCheckUpdates?: boolean }) => {
      void getAppSettings()
        .then((current) => saveAppSettings({ ...current, ...patch }))
        .catch((error: unknown) => {
          const message = error instanceof Error ? error.message : String(error);
          addLog('error', 'log.appSettingsSaveFailed', message);
        });
    },
    [addLog],
  );

  const updateShowSpecialShares = useCallback(
    (next: boolean) => {
      setShowSpecialShares(next);
      persistSetting({ showSpecialShares: next });
    },
    [persistSetting],
  );

  const updateAutoCheckUpdates = useCallback(
    (next: boolean) => {
      setAutoCheckUpdates(next);
      persistSetting({ autoCheckUpdates: next });
    },
    [persistSetting],
  );

  return {
    loaded,
    showSpecialShares,
    autoCheckUpdates,
    updateShowSpecialShares,
    updateAutoCheckUpdates,
  };
}
