import { useCallback, useEffect, useState } from 'react';
import { useLanguage } from '../i18n';
import { useOptionalToast } from '../components/Toast';
import { formatBackendError } from '../lib/backendMessages';
import type { AppPreferences } from '../hooks/useAppPreferences';
import type { UnsavedGuardHandle } from '../hooks/useUnsavedChangesGuard';
import type { Language } from '../lang';
import type { StorageUnitScale, StorageUnitSystem } from '../models/serverProfile';

export function useAppSettingsDraft(
  preferences: Pick<
    AppPreferences,
    | 'showSpecialShares'
    | 'autoCheckUpdates'
    | 'storageUnitSystem'
    | 'storageUnitScale'
    | 'startWithWindows'
    | 'minimizeToTrayOnClose'
    | 'saveAllPreferences'
  >,
  onRegisterUnsavedGuard?: (guard: UnsavedGuardHandle | null) => void,
) {
  const { language, setLanguage, t } = useLanguage();
  const { notify } = useOptionalToast();
  const [draftLanguage, setDraftLanguage] = useState<Language>(language);
  const [draftShowSpecialShares, setDraftShowSpecialShares] = useState(preferences.showSpecialShares);
  const [draftAutoCheckUpdates, setDraftAutoCheckUpdates] = useState(preferences.autoCheckUpdates);
  const [draftStorageUnitSystem, setDraftStorageUnitSystem] = useState<StorageUnitSystem>(preferences.storageUnitSystem);
  const [draftStorageUnitScale, setDraftStorageUnitScale] = useState<StorageUnitScale>(preferences.storageUnitScale);
  const [draftStartWithWindows, setDraftStartWithWindows] = useState(preferences.startWithWindows);
  const [draftMinimizeToTrayOnClose, setDraftMinimizeToTrayOnClose] = useState(preferences.minimizeToTrayOnClose);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    setDraftLanguage(language);
  }, [language]);

  useEffect(() => {
    setDraftShowSpecialShares(preferences.showSpecialShares);
    setDraftAutoCheckUpdates(preferences.autoCheckUpdates);
    setDraftStorageUnitSystem(preferences.storageUnitSystem);
    setDraftStorageUnitScale(preferences.storageUnitScale);
    setDraftStartWithWindows(preferences.startWithWindows);
    setDraftMinimizeToTrayOnClose(preferences.minimizeToTrayOnClose);
  }, [
    preferences.showSpecialShares,
    preferences.autoCheckUpdates,
    preferences.storageUnitSystem,
    preferences.storageUnitScale,
    preferences.startWithWindows,
    preferences.minimizeToTrayOnClose,
  ]);

  const hasUnsavedChanges =
    draftLanguage !== language ||
    draftShowSpecialShares !== preferences.showSpecialShares ||
    draftAutoCheckUpdates !== preferences.autoCheckUpdates ||
    draftStorageUnitSystem !== preferences.storageUnitSystem ||
    draftStorageUnitScale !== preferences.storageUnitScale ||
    draftStartWithWindows !== preferences.startWithWindows ||
    draftMinimizeToTrayOnClose !== preferences.minimizeToTrayOnClose;

  const saveAll = useCallback(async (): Promise<boolean> => {
    if (saving) return false;
    setSaving(true);
    try {
      const ok = await preferences.saveAllPreferences({
        language: draftLanguage,
        showSpecialShares: draftShowSpecialShares,
        autoCheckUpdates: draftAutoCheckUpdates,
        storageUnitSystem: draftStorageUnitSystem,
        storageUnitScale: draftStorageUnitScale,
        startWithWindows: draftStartWithWindows,
        minimizeToTrayOnClose: draftMinimizeToTrayOnClose,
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
    draftShowSpecialShares,
    draftAutoCheckUpdates,
    draftStorageUnitSystem,
    draftStorageUnitScale,
    draftStartWithWindows,
    draftMinimizeToTrayOnClose,
    language,
    setLanguage,
    notify,
    t,
  ]);

  const discardDraft = useCallback(() => {
    setDraftLanguage(language);
    setDraftShowSpecialShares(preferences.showSpecialShares);
    setDraftAutoCheckUpdates(preferences.autoCheckUpdates);
    setDraftStorageUnitSystem(preferences.storageUnitSystem);
    setDraftStorageUnitScale(preferences.storageUnitScale);
    setDraftStartWithWindows(preferences.startWithWindows);
    setDraftMinimizeToTrayOnClose(preferences.minimizeToTrayOnClose);
  }, [
    language,
    preferences.showSpecialShares,
    preferences.autoCheckUpdates,
    preferences.storageUnitSystem,
    preferences.storageUnitScale,
    preferences.startWithWindows,
    preferences.minimizeToTrayOnClose,
  ]);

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
    saving,
    hasUnsavedChanges,
    saveAll,
  };
}
