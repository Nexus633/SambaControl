import { useCallback, useEffect, useRef, useState } from 'react';
import type { AuditLevel } from '../components/AuditLogProvider';
import type { StorageUnitScale, StorageUnitSystem, ThemePreference } from '../models/serverProfile';
import { applyTheme, normalizeTheme } from '../lib/theme';
import {
  normalizeStorageUnitScale,
  normalizeStorageUnitSystem,
} from '../lib/storageFormat';
import { getAppSettings, saveAppSettings } from '../sshApi';

export function useAppPreferences(
  addLog: (level: AuditLevel, message: string, detail?: string, params?: Record<string, string>) => void,
) {
  const [loaded, setLoaded] = useState(false);
  const [theme, setTheme] = useState<ThemePreference>('system');
  const [showSpecialShares, setShowSpecialShares] = useState(false);
  const [autoCheckUpdates, setAutoCheckUpdates] = useState(false);
  const [storageUnitSystem, setStorageUnitSystem] = useState<StorageUnitSystem>('binary');
  const [storageUnitScale, setStorageUnitScale] = useState<StorageUnitScale>('auto');
  const [startWithWindows, setStartWithWindows] = useState(false);
  const [minimizeToTrayOnClose, setMinimizeToTrayOnClose] = useState(false);
  const [mcpEnabled, setMcpEnabled] = useState(false);
  const pendingPatchRef = useRef<Record<string, unknown>>({});
  const saveQueueRef = useRef<Promise<void>>(Promise.resolve());

  const reloadPreferences = useCallback(async () => {
    try {
      const saved = await getAppSettings();
      const resolvedTheme = normalizeTheme(saved.theme);
      setTheme(resolvedTheme);
      applyTheme(resolvedTheme);
      setShowSpecialShares(Boolean(saved.showSpecialShares));
      setAutoCheckUpdates(Boolean(saved.autoCheckUpdates));
      setStorageUnitSystem(normalizeStorageUnitSystem(saved.storageUnitSystem));
      setStorageUnitScale(normalizeStorageUnitScale(saved.storageUnitScale));
      setStartWithWindows(Boolean(saved.startWithWindows));
      setMinimizeToTrayOnClose(Boolean(saved.minimizeToTrayOnClose));
      setMcpEnabled(Boolean(saved.mcpEnabled));
    } catch (error: unknown) {
      const detail = error instanceof Error ? error.message : String(error);
      addLog('error', 'log.appSettingsLoadFailed', detail);
    }
  }, [addLog]);

  useEffect(() => {
    let active = true;
    void reloadPreferences().finally(() => {
      if (active) setLoaded(true);
    });
    return () => {
      active = false;
    };
  }, [reloadPreferences]);

  const persistSetting = useCallback(
    (patch: {
      showSpecialShares?: boolean;
      autoCheckUpdates?: boolean;
      storageUnitSystem?: StorageUnitSystem;
      storageUnitScale?: StorageUnitScale;
    }) => {
      pendingPatchRef.current = { ...pendingPatchRef.current, ...patch };
      saveQueueRef.current = saveQueueRef.current.then(async () => {
        const mergedPatch = pendingPatchRef.current;
        pendingPatchRef.current = {};
        if (Object.keys(mergedPatch).length === 0) return;
        try {
          const current = await getAppSettings();
          await saveAppSettings({ ...current, ...mergedPatch });
        } catch (error: unknown) {
          const message = error instanceof Error ? error.message : String(error);
          addLog('error', 'log.appSettingsSaveFailed', message);
        }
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

  const updateStorageUnitSystem = useCallback(
    (next: StorageUnitSystem) => {
      setStorageUnitSystem(next);
      persistSetting({ storageUnitSystem: next });
    },
    [persistSetting],
  );

  const updateStorageUnitScale = useCallback(
    (next: StorageUnitScale) => {
      setStorageUnitScale(next);
      persistSetting({ storageUnitScale: next });
    },
    [persistSetting],
  );

  const saveAllPreferences = useCallback(
    async (next: {
      language?: '' | 'de' | 'en';
      theme?: ThemePreference;
      showSpecialShares: boolean;
      autoCheckUpdates: boolean;
      storageUnitSystem: StorageUnitSystem;
      storageUnitScale: StorageUnitScale;
      startWithWindows?: boolean;
      minimizeToTrayOnClose?: boolean;
      mcpEnabled?: boolean;
    }): Promise<boolean> => {
      try {
        const current = await getAppSettings();
        const saved = await saveAppSettings({ ...current, ...next });
        const resolvedTheme = normalizeTheme(saved.theme);
        setTheme(resolvedTheme);
        applyTheme(resolvedTheme);
        setShowSpecialShares(Boolean(saved.showSpecialShares));
        setAutoCheckUpdates(Boolean(saved.autoCheckUpdates));
        setStorageUnitSystem(normalizeStorageUnitSystem(saved.storageUnitSystem));
        setStorageUnitScale(normalizeStorageUnitScale(saved.storageUnitScale));
        setStartWithWindows(Boolean(saved.startWithWindows));
        setMinimizeToTrayOnClose(Boolean(saved.minimizeToTrayOnClose));
        setMcpEnabled(Boolean(saved.mcpEnabled));
        return true;
      } catch (error: unknown) {
        const message = error instanceof Error ? error.message : String(error);
        addLog('error', 'log.appSettingsSaveFailed', message);
        return false;
      }
    },
    [addLog],
  );

  return {
    loaded,
    theme,
    showSpecialShares,
    autoCheckUpdates,
    storageUnitSystem,
    storageUnitScale,
    startWithWindows,
    minimizeToTrayOnClose,
    mcpEnabled,
    updateShowSpecialShares,
    updateAutoCheckUpdates,
    updateStorageUnitSystem,
    updateStorageUnitScale,
    saveAllPreferences,
    reloadPreferences,
  };
}

export type AppPreferences = ReturnType<typeof useAppPreferences>;
