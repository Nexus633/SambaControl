import { useCallback, useEffect, useRef, useState } from 'react';
import type { AuditLevel } from '../components/AuditLogProvider';
import type { StorageUnitScale, StorageUnitSystem } from '../models/serverProfile';
import {
  normalizeStorageUnitScale,
  normalizeStorageUnitSystem,
} from '../lib/storageFormat';
import { getAppSettings, saveAppSettings } from '../sshApi';

export function useAppPreferences(
  addLog: (level: AuditLevel, message: string, detail?: string, params?: Record<string, string>) => void,
) {
  const [loaded, setLoaded] = useState(false);
  const [showSpecialShares, setShowSpecialShares] = useState(false);
  const [autoCheckUpdates, setAutoCheckUpdates] = useState(false);
  const [storageUnitSystem, setStorageUnitSystem] = useState<StorageUnitSystem>('binary');
  const [storageUnitScale, setStorageUnitScale] = useState<StorageUnitScale>('auto');
  const [startWithWindows, setStartWithWindows] = useState(false);
  const [minimizeToTrayOnClose, setMinimizeToTrayOnClose] = useState(false);
  const pendingPatchRef = useRef<Record<string, unknown>>({});
  const saveQueueRef = useRef<Promise<void>>(Promise.resolve());

  useEffect(() => {
    let active = true;
    void getAppSettings()
      .then((saved) => {
        if (!active) return;
        setShowSpecialShares(Boolean(saved.showSpecialShares));
        setAutoCheckUpdates(Boolean(saved.autoCheckUpdates));
        setStorageUnitSystem(normalizeStorageUnitSystem(saved.storageUnitSystem));
        setStorageUnitScale(normalizeStorageUnitScale(saved.storageUnitScale));
        setStartWithWindows(Boolean(saved.startWithWindows));
        setMinimizeToTrayOnClose(Boolean(saved.minimizeToTrayOnClose));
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
      showSpecialShares: boolean;
      autoCheckUpdates: boolean;
      storageUnitSystem: StorageUnitSystem;
      storageUnitScale: StorageUnitScale;
      startWithWindows?: boolean;
      minimizeToTrayOnClose?: boolean;
    }): Promise<boolean> => {
      try {
        const current = await getAppSettings();
        const saved = await saveAppSettings({ ...current, ...next });
        setShowSpecialShares(Boolean(saved.showSpecialShares));
        setAutoCheckUpdates(Boolean(saved.autoCheckUpdates));
        setStorageUnitSystem(normalizeStorageUnitSystem(saved.storageUnitSystem));
        setStorageUnitScale(normalizeStorageUnitScale(saved.storageUnitScale));
        setStartWithWindows(Boolean(saved.startWithWindows));
        setMinimizeToTrayOnClose(Boolean(saved.minimizeToTrayOnClose));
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
    showSpecialShares,
    autoCheckUpdates,
    storageUnitSystem,
    storageUnitScale,
    startWithWindows,
    minimizeToTrayOnClose,
    updateShowSpecialShares,
    updateAutoCheckUpdates,
    updateStorageUnitSystem,
    updateStorageUnitScale,
    saveAllPreferences,
  };
}

export type AppPreferences = ReturnType<typeof useAppPreferences>;
