import { useCallback, useEffect, useState } from 'react';
import AppLogsCard from './AppLogsCard';
import AppearanceSettingsCard from './AppearanceSettingsCard';
import ChangelogDialog from './ChangelogDialog';
import ConfirmDialog from './ConfirmDialog';
import MCPSettingsCard, { MCPUsageCard } from './MCPSettingsCard';
import StorageUnitSettingsCard from './StorageUnitSettingsCard';
import TraySettingsCard from './TraySettingsCard';
import UpdatesSettingsCard from './UpdatesSettingsCard';
import { useLanguage } from '../i18n';
import type { AppPreferences } from '../hooks/useAppPreferences';
import { useAppSettingsDraft } from '../hooks/useAppSettingsDraft';
import type { AppUpdaterState } from '../hooks/useAppUpdater';
import type { UnsavedGuardHandle } from '../hooks/useUnsavedChangesGuard';
import type { AppLogEntry } from '../models/serverProfile';
import {
  clearAppLogs,
  exportBackupFile,
  getAppLogs,
  importBackupFile,
} from '../sshApi';

type SettingsTab = 'general' | 'mcp' | 'backupUpdates' | 'logs';

type PreferencesSlice = Pick<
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
>;

const DEFAULT_PREFERENCES: PreferencesSlice = {
  theme: 'system',
  showSpecialShares: false,
  autoCheckUpdates: false,
  storageUnitSystem: 'binary',
  storageUnitScale: 'auto',
  startWithWindows: false,
  minimizeToTrayOnClose: false,
  mcpEnabled: false,
  saveAllPreferences: async () => true,
};

type Props = {
  onDataChanged: () => void;
  onBack: () => void;
  preferences?: PreferencesSlice;
  showSpecialShares?: boolean;
  onShowSpecialSharesChange?: (value: boolean) => void;
  autoCheckUpdates?: boolean;
  onAutoCheckUpdatesChange?: (value: boolean) => void;
  onRegisterUnsavedGuard?: (guard: UnsavedGuardHandle | null) => void;
  updater: AppUpdaterState;
};

export default function AppSettingsPanel({
  onDataChanged,
  onBack,
  preferences,
  showSpecialShares,
  autoCheckUpdates,
  onRegisterUnsavedGuard,
  updater,
}: Props) {
  const { t } = useLanguage();
  const resolvedPreferences: PreferencesSlice = preferences ?? {
    ...DEFAULT_PREFERENCES,
    showSpecialShares: showSpecialShares ?? false,
    autoCheckUpdates: autoCheckUpdates ?? false,
  };
  const draft = useAppSettingsDraft(resolvedPreferences, onRegisterUnsavedGuard);
  const [logs, setLogs] = useState<AppLogEntry[]>([]);
  const [logsLoading, setLogsLoading] = useState(true);
  const [confirmClear, setConfirmClear] = useState(false);
  const [message, setMessage] = useState('');
  const [backupBusy, setBackupBusy] = useState(false);
  const [changelogOpen, setChangelogOpen] = useState(false);
  const [settingsTab, setSettingsTab] = useState<SettingsTab>('general');
  const changelog = updater.status?.releaseNotes?.trim() ?? '';

  const loadLogs = useCallback(async () => {
    setLogsLoading(true);
    try {
      setLogs(await getAppLogs(200));
    } catch {
      setLogs([]);
    } finally {
      setLogsLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadLogs();
  }, [loadLogs]);

  async function exportBackup() {
    if (backupBusy) return;
    setBackupBusy(true);
    try {
      const path = await exportBackupFile(updater.appVersion, t('app.export'), t('app.jsonFileFilter'));
      if (!path) return;
      setMessage(t('app.backupExported'));
      void loadLogs();
    } catch {
      setMessage(t('app.backupExportError'));
    } finally {
      setBackupBusy(false);
    }
  }

  async function importBackup() {
    if (backupBusy) return;
    setBackupBusy(true);
    try {
      const path = await importBackupFile(t('app.import'), t('app.jsonFileFilter'));
      if (!path) return;
      setMessage(t('app.backupImported'));
      onDataChanged();
      void loadLogs();
    } catch {
      setMessage(t('app.backupImportError'));
    } finally {
      setBackupBusy(false);
    }
  }

  async function clearLogs() {
    try {
      await clearAppLogs();
      setLogs([]);
      setMessage(t('app.clearLogs'));
    } catch {
      setMessage(t('app.backupImportError'));
    }
  }

  return (
    <section className="app-settings" aria-label={t('app.settingsTitle')}>
      <div className="page-heading app-settings-heading">
        <div>
          <h1>{t('app.settingsTitle')}</h1>
          <p className="page-subtitle">{t('app.settingsSubtitle')}</p>
        </div>
        <div className="toolbar-actions">
          <button
            className="primary-button"
            type="button"
            onClick={() => void draft.saveAll()}
            disabled={!draft.hasUnsavedChanges || draft.saving}
          >
            {draft.saving ? t('app.saving') : t('app.save')}
          </button>
          <button className="secondary-button" type="button" onClick={onBack} disabled={draft.saving}>
            {t('app.backToApp')}
          </button>
        </div>
      </div>

      <div className="settings-tabs-row">
        <div className="settings-tabs" role="tablist" aria-label={t('app.settingsTitle')}>
          <button
            role="tab"
            type="button"
            aria-selected={settingsTab === 'general'}
            className={settingsTab === 'general' ? 'is-active' : ''}
            onClick={() => setSettingsTab('general')}
          >
            {t('app.general')}
          </button>
          <button
            role="tab"
            type="button"
            aria-selected={settingsTab === 'mcp'}
            className={settingsTab === 'mcp' ? 'is-active' : ''}
            onClick={() => setSettingsTab('mcp')}
          >
            {t('app.mcpTab')}
          </button>
          <button
            role="tab"
            type="button"
            aria-selected={settingsTab === 'backupUpdates'}
            className={settingsTab === 'backupUpdates' ? 'is-active' : ''}
            onClick={() => setSettingsTab('backupUpdates')}
          >
            {t('app.backupUpdatesTab')}
          </button>
          <button
            role="tab"
            type="button"
            aria-selected={settingsTab === 'logs'}
            className={settingsTab === 'logs' ? 'is-active' : ''}
            onClick={() => setSettingsTab('logs')}
          >
            {t('app.logsTab')}
          </button>
        </div>
        {draft.hasUnsavedChanges && (
          <span className="settings-badge unsaved-badge">{t('app.unsavedChangesBadge')}</span>
        )}
      </div>

      {message && <p className="storage-error" role="status">{message}</p>}

      {settingsTab === 'general' ? (
        <div className="settings-grid">
          <div className="settings-column">
            <AppearanceSettingsCard
              language={draft.draftLanguage}
              theme={draft.draftTheme}
              onLanguageChange={draft.setDraftLanguage}
              onThemeChange={draft.setDraftTheme}
            />

            <StorageUnitSettingsCard
              storageUnitSystem={draft.draftStorageUnitSystem}
              storageUnitScale={draft.draftStorageUnitScale}
              onStorageUnitSystemChange={draft.setDraftStorageUnitSystem}
              onStorageUnitScaleChange={draft.setDraftStorageUnitScale}
            />
          </div>

          <div className="settings-column">
            <div className="settings-card">
              <div className="settings-card-heading">
                <div>
                  <h2>{t('app.shares')}</h2>
                  <p>{t('app.sharesVisibilityHint')}</p>
                </div>
              </div>
              <label className="settings-field settings-check">
                <input
                  type="checkbox"
                  checked={draft.draftShowSpecialShares}
                  onChange={(event) => draft.setDraftShowSpecialShares(event.target.checked)}
                />
                <span>{t('app.showSpecialShares')}</span>
              </label>
              <p className="settings-hint">{t('app.showSpecialSharesHint')}</p>
            </div>

            <TraySettingsCard
              startWithWindows={draft.draftStartWithWindows}
              minimizeToTrayOnClose={draft.draftMinimizeToTrayOnClose}
              onStartWithWindowsChange={draft.setDraftStartWithWindows}
              onMinimizeToTrayOnCloseChange={draft.setDraftMinimizeToTrayOnClose}
            />
          </div>
        </div>
      ) : settingsTab === 'mcp' ? (
        <div className="settings-grid">
          <div className="settings-column">
            <MCPSettingsCard
              mcpEnabled={draft.draftMcpEnabled}
              onMcpEnabledChange={draft.setDraftMcpEnabled}
            />
          </div>
          <div className="settings-column">
            <MCPUsageCard />
          </div>
        </div>
      ) : settingsTab === 'backupUpdates' ? (
        <div className="settings-grid">
          <div className="settings-column">
            <div className="settings-card">
              <div className="settings-card-heading">
                <div>
                  <h2>{t('app.export')} / {t('app.import')}</h2>
                  <p>{t('app.importHint')}</p>
                </div>
              </div>
              <div className="settings-toolbar">
                <button className="secondary-button" type="button" disabled={backupBusy} onClick={() => void exportBackup()}>{t('app.export')}</button>
                <button className="secondary-button" type="button" disabled={backupBusy} onClick={() => void importBackup()}>{t('app.import')}</button>
              </div>
            </div>
          </div>

          <div className="settings-column">
            <UpdatesSettingsCard
              autoCheckUpdates={draft.draftAutoCheckUpdates}
              onAutoCheckUpdatesChange={draft.setDraftAutoCheckUpdates}
              updater={updater}
              onOpenChangelog={() => setChangelogOpen(true)}
            />
          </div>
        </div>
      ) : (
        <AppLogsCard
          logs={logs}
          loading={logsLoading}
          onRefresh={() => void loadLogs()}
          onRequestClear={() => setConfirmClear(true)}
        />
      )}

      {confirmClear && (
        <ConfirmDialog
          title={t('app.clearLogs')}
          message={t('app.clearLogsMessage')}
          confirmLabel={t('app.clearLogs')}
          destructive
          busy={false}
          onCancel={() => setConfirmClear(false)}
          onConfirm={() => {
            setConfirmClear(false);
            void clearLogs();
          }}
        />
      )}
      {changelogOpen && changelog && updater.status?.latestVersion && (
        <ChangelogDialog
          version={updater.status.latestVersion}
          notes={changelog}
          releaseUrl={updater.status.releaseUrl}
          onClose={() => setChangelogOpen(false)}
        />
      )}
    </section>
  );
}
