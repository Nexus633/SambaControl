import { useCallback, useEffect, useState } from 'react';
import { useLanguage } from '../i18n';
import { useOptionalToast } from '../components/Toast';
import { formatBackendError } from '../lib/backendMessages';
import type { AppPreferences } from '../hooks/useAppPreferences';
import type { UnsavedGuardHandle } from '../hooks/useUnsavedChangesGuard';
import type { Language } from '../lang';
import { applyTheme } from '../lib/theme';
import type { StorageUnitScale, StorageUnitSystem, ThemePreference } from '../models/serverProfile';

export function useAppSettingsDraft(
  preferences: Pick<
    AppPreferences,
    | 'theme'
    | 'showSpecialShares'
    | 'autoCheckUpdates'
    | 'storageUnitSystem'
    | 'storageUnitScale'
    | 'startWithWindows'
    | 'minimizeToTrayOnClose'
    | 'mcpEnabled'
    | 'saveAllPreferences'
  >,
  onRegisterUnsavedGuard?: (guard: UnsavedGuardHandle | null) => void,
) {
  const { language, setLanguage, t } = useLanguage();
  const { notify } = useOptionalToast();
  const [draftLanguage, setDraftLanguage] = useState<Language>(language);
  const [draftTheme, setDraftTheme] = useState<ThemePreference>(preferences.theme);
  const [draftShowSpecialShares, setDraftShowSpecialShares] = useState(preferences.showSpecialShares);
  const [draftAutoCheckUpdates, setDraftAutoCheckUpdates] = useState(preferences.autoCheckUpdates);
  const [draftStorageUnitSystem, setDraftStorageUnitSystem] = useState<StorageUnitSystem>(preferences.storageUnitSystem);
  const [draftStorageUnitScale, setDraftStorageUnitScale] = useState<StorageUnitScale>(preferences.storageUnitScale);
  const [draftStartWithWindows, setDraftStartWithWindows] = useState(preferences.startWithWindows);
  const [draftMinimizeToTrayOnClose, setDraftMinimizeToTrayOnClose] = useState(preferences.minimizeToTrayOnClose);
  const [draftMcpEnabled, setDraftMcpEnabled] = useState(preferences.mcpEnabled);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    setDraftLanguage(language);
  }, [language]);

  useEffect(() => {
    setDraftTheme(preferences.theme);
    setDraftShowSpecialShares(preferences.showSpecialShares);
    setDraftAutoCheckUpdates(preferences.autoCheckUpdates);
    setDraftStorageUnitSystem(preferences.storageUnitSystem);
    setDraftStorageUnitScale(preferences.storageUnitScale);
    setDraftStartWithWindows(preferences.startWithWindows);
    setDraftMinimizeToTrayOnClose(preferences.minimizeToTrayOnClose);
    setDraftMcpEnabled(preferences.mcpEnabled);
  }, [
    preferences.theme,
    preferences.showSpecialShares,
    preferences.autoCheckUpdates,
    preferences.storageUnitSystem,
    preferences.storageUnitScale,
    preferences.startWithWindows,
    preferences.minimizeToTrayOnClose,
    preferences.mcpEnabled,
  ]);

  const hasUnsavedChanges =
    draftLanguage !== language ||
    draftTheme !== preferences.theme ||
    draftShowSpecialShares !== preferences.showSpecialShares ||
    draftAutoCheckUpdates !== preferences.autoCheckUpdates ||
    draftStorageUnitSystem !== preferences.storageUnitSystem ||
    draftStorageUnitScale !== preferences.storageUnitScale ||
    draftStartWithWindows !== preferences.startWithWindows ||
    draftMinimizeToTrayOnClose !== preferences.minimizeToTrayOnClose ||
    draftMcpEnabled !== preferences.mcpEnabled;

  const saveAll = useCallback(async (): Promise<boolean> => {
    if (saving) return false;
    setSaving(true);
    try {
      const ok = await preferences.saveAllPreferences({
        language: draftLanguage,
        theme: draftTheme,
        showSpecialShares: draftShowSpecialShares,
        autoCheckUpdates: draftAutoCheckUpdates,
        storageUnitSystem: draftStorageUnitSystem,
        storageUnitScale: draftStorageUnitScale,
        startWithWindows: draftStartWithWindows,
        minimizeToTrayOnClose: draftMinimizeToTrayOnClose,
        mcpEnabled: draftMcpEnabled,
      });
      if (!ok) {
        notify(formatBackendError(null, t, t('app.appSettingsSaveError')), 'error');
        return false;
      }
      if (draftLanguage !== language) {
        setLanguage(draftLanguage, { persist: false });
      }
      notify(t('app.appSettingsSaved'));
      return true;
    } finally {
      setSaving(false);
    }
  }, [
    saving,
    preferences,
    draftLanguage,
    draftTheme,
    draftShowSpecialShares,
    draftAutoCheckUpdates,
    draftStorageUnitSystem,
    draftStorageUnitScale,
    draftStartWithWindows,
    draftMinimizeToTrayOnClose,
    draftMcpEnabled,
    language,
    setLanguage,
    notify,
    t,
  ]);

  const discardDraft = useCallback(() => {
    setDraftLanguage(language);
    setDraftTheme(preferences.theme);
    applyTheme(preferences.theme);
    setDraftShowSpecialShares(preferences.showSpecialShares);
    setDraftAutoCheckUpdates(preferences.autoCheckUpdates);
    setDraftStorageUnitSystem(preferences.storageUnitSystem);
    setDraftStorageUnitScale(preferences.storageUnitScale);
    setDraftStartWithWindows(preferences.startWithWindows);
    setDraftMinimizeToTrayOnClose(preferences.minimizeToTrayOnClose);
    setDraftMcpEnabled(preferences.mcpEnabled);
  }, [
    language,
    preferences.theme,
    preferences.showSpecialShares,
    preferences.autoCheckUpdates,
    preferences.storageUnitSystem,
    preferences.storageUnitScale,
    preferences.startWithWindows,
    preferences.minimizeToTrayOnClose,
    preferences.mcpEnabled,
  ]);

  const updateDraftTheme = useCallback((next: ThemePreference) => {
    setDraftTheme(next);
    applyTheme(next);
  }, []);

  useEffect(() => {
    if (!onRegisterUnsavedGuard) return;
    onRegisterUnsavedGuard({
      dirty: hasUnsavedChanges,
      isDirty: () => hasUnsavedChanges,
      save: saveAll,
      discard: discardDraft,
    });
    return () => onRegisterUnsavedGuard(null);
  }, [onRegisterUnsavedGuard, hasUnsavedChanges, saveAll, discardDraft]);

  return {
    draftLanguage,
    setDraftLanguage,
    draftTheme,
    setDraftTheme: updateDraftTheme,
    draftShowSpecialShares,
    setDraftShowSpecialShares,
    draftAutoCheckUpdates,
    setDraftAutoCheckUpdates,
    draftStorageUnitSystem,
    setDraftStorageUnitSystem,
    draftStorageUnitScale,
    setDraftStorageUnitScale,
    draftStartWithWindows,
    setDraftStartWithWindows,
    draftMinimizeToTrayOnClose,
    setDraftMinimizeToTrayOnClose,
    draftMcpEnabled,
    setDraftMcpEnabled,
    saving,
    hasUnsavedChanges,
    saveAll,
  };
}
