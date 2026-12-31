import { useCallback, useEffect, useState } from 'react';
import { useMCPRefresh } from '../hooks/useMCPBridge';
import type { SambaLogResult, ServerSettings } from '../models/serverProfile';
import type { UnsavedGuardHandle } from '../hooks/useUnsavedChangesGuard';
import {
  getSambaConfig,
  getSambaLogs,
  getServerSettings,
  saveSambaConfig,
  saveServerSettings,
} from '../sshApi';
import SambaConfigForm from './SambaConfigForm';
import ConnectionsPanel from './ConnectionsPanel';
import ServerBackupsPanel from './ServerBackupsPanel';
import ServerLogsCard from './ServerLogsCard';
import ShareDefaultsCard from './ShareDefaultsCard';
import { buildSambaConfig, parseSambaConfig, type SambaConfigValues } from '../lib/sambaConfig';
import { useToast } from './Toast';
import { useLanguage } from '../i18n';
import { formatBackendError } from '../lib/backendMessages';

type Props = {
  profileID: string;
  onRegisterUnsavedGuard?: (guard: UnsavedGuardHandle | null) => void;
  onGuardAction?: (action: () => void) => void;
  onSharesChanged?: () => void;
};

export default function ServerSettingsPanel({
  profileID,
  onRegisterUnsavedGuard,
  onGuardAction,
  onSharesChanged,
}: Props) {
  const { notify } = useToast();
  const { t } = useLanguage();
  const [settings, setSettings] = useState<ServerSettings | null>(null);
  const [logs, setLogs] = useState<SambaLogResult | null>(null);
  const [savedConfig, setSavedConfig] = useState('');
  const [config, setConfig] = useState('');
  const [configValues, setConfigValues] = useState<SambaConfigValues>({});
  const [configMode, setConfigMode] = useState<'structured' | 'text'>('structured');
  const [tab, setTab] = useState<'configuration' | 'convenience' | 'backups' | 'logs' | 'connections'>('configuration');
  const [loading, setLoading] = useState(true);
  const [configLoading, setConfigLoading] = useState(true);
  const [configSaving, setConfigSaving] = useState(false);
  const [backupsTick, setBackupsTick] = useState(0);
  const [error, setError] = useState('');
  const [configError, setConfigError] = useState('');

  const load = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const [nextSettings, nextLogs] = await Promise.all([
        getServerSettings(profileID),
        getSambaLogs(profileID, settings?.logLines ?? 200),
      ]);
      setSettings(nextSettings);
      setLogs(nextLogs);
    } catch (loadError) {
      setError(formatBackendError(loadError, t, t('app.serverSettingsLoadError')));
    } finally {
      setLoading(false);
    }
  }, [profileID, settings?.logLines, t]);

  useEffect(() => {
    void load();
  }, [load]);

  useEffect(() => {
    let active = true;
    setConfigLoading(true);
    setConfigError('');
    getSambaConfig(profileID)
      .then((content) => {
        if (active) {
          setSavedConfig(content);
          setConfig(content);
          setConfigValues(parseSambaConfig(content));
        }
      })
      .catch((loadError) => {
        if (active) setConfigError(formatBackendError(loadError, t, t('app.serverSettingsConfigLoadError')));
      })
      .finally(() => {
        if (active) setConfigLoading(false);
      });
    return () => {
      active = false;
    };
  }, [profileID, t]);

  const isConfigDirty = !configLoading && (
    configMode === 'structured'
      ? buildSambaConfig(savedConfig, configValues) !== buildSambaConfig(savedConfig, parseSambaConfig(savedConfig))
      : config !== savedConfig
  );

  useMCPRefresh(profileID, true, ['serverSettings', 'shares', 'all'], () => {
    void load();
    setBackupsTick((n) => n + 1);
    if (!isConfigDirty) {
      void reloadConfig();
    }
  });

  function switchConfigMode(nextMode: 'structured' | 'text') {
    if (nextMode === configMode) return;
    if (nextMode === 'text') {
      setConfig(buildSambaConfig(config, configValues));
    } else {
      setConfigValues(parseSambaConfig(config));
    }
    setConfigMode(nextMode);
  }

  function switchTab(nextTab: 'configuration' | 'convenience' | 'backups' | 'logs' | 'connections') {
    if (nextTab === tab) return;
    if (onGuardAction) {
      onGuardAction(() => setTab(nextTab));
    } else {
      setTab(nextTab);
    }
  }

  async function saveSettings(next: ServerSettings, successMessage = t('app.serverSettingsSaved')): Promise<boolean> {
    try {
      const saved = await saveServerSettings(profileID, next);
      setSettings(saved);
      setError('');
      notify(successMessage);
      return true;
    } catch (saveError) {
      setError(formatBackendError(saveError, t, t('app.serverSettingsSaveError')));
      notify(t('app.serverSettingsSaveError'), 'error');
      return false;
    }
  }

  async function reloadConfig() {
    setConfigLoading(true);
    setConfigError('');
    try {
      const content = await getSambaConfig(profileID);
      setSavedConfig(content);
      setConfig(content);
      setConfigValues(parseSambaConfig(content));
    } catch (reloadError) {
      setConfigError(formatBackendError(reloadError, t, t('app.serverSettingsConfigLoadError')));
    } finally {
      setConfigLoading(false);
    }
  }

  const saveConfig = useCallback(async (): Promise<boolean> => {
    const content = configMode === 'structured' ? buildSambaConfig(config, configValues) : config;
    if (!content.trim()) {
      setConfigError(t('app.serverSettingsConfigEmpty'));
      return false;
    }
    if (configMode === 'structured' && !String(configValues.workgroup ?? '').trim()) {
      setConfigError(t('app.serverSettingsWorkgroupRequired'));
      return false;
    }
    setConfigSaving(true);
    setConfigError('');
    try {
      await saveSambaConfig(profileID, content);
      setSavedConfig(content);
      setConfig(content);
      setConfigValues(parseSambaConfig(content));
      notify(t('app.serverSettingsConfigSaved'));
      return true;
    } catch (saveError) {
      setConfigError(formatBackendError(saveError, t, t('app.serverSettingsConfigSaveError')));
      notify(t('app.serverSettingsConfigSaveError'), 'error');
      return false;
    } finally {
      setConfigSaving(false);
    }
  }, [configMode, config, configValues, profileID, notify, t]);

  const discardConfig = useCallback(() => {
    setConfig(savedConfig);
    setConfigValues(parseSambaConfig(savedConfig));
    setConfigError('');
  }, [savedConfig]);

  useEffect(() => {
    if (!onRegisterUnsavedGuard) return;
    onRegisterUnsavedGuard({
      dirty: isConfigDirty,
      isDirty: () => isConfigDirty,
      save: saveConfig,
      discard: discardConfig,
    });
    return () => onRegisterUnsavedGuard(null);
  }, [onRegisterUnsavedGuard, isConfigDirty, saveConfig, discardConfig]);

  if (loading && !settings) {
    return <section className="share-panel" aria-label={t('app.serverSettings')}><div className="table-empty"><h3>{t('app.loading')}</h3></div></section>;
  }

  return (
    <section className="share-panel" aria-label={t('app.serverSettings')}>
      {error && <p className="storage-error" role="alert">{error}</p>}
      {settings && (
        <>
          <div className="settings-tabs-row">
            <div className="settings-tabs" role="tablist" aria-label={t('app.serverSettingsTabs')}>
              <button
                role="tab"
                id="server-settings-configuration-tab"
                aria-controls="server-settings-configuration-panel"
                aria-selected={tab === 'configuration'}
                className={tab === 'configuration' ? 'is-active' : ''}
                onClick={() => switchTab('configuration')}
              >
                {t('app.serverSettingsTabConfiguration')}
              </button>
              <button
                role="tab"
                id="server-settings-convenience-tab"
                aria-controls="server-settings-convenience-panel"
                aria-selected={tab === 'convenience'}
                className={tab === 'convenience' ? 'is-active' : ''}
                onClick={() => switchTab('convenience')}
              >
                {t('app.serverSettingsTabConvenience')}
              </button>
              <button
                role="tab"
                id="server-settings-backups-tab"
                aria-controls="server-settings-backups-panel"
                aria-selected={tab === 'backups'}
                className={tab === 'backups' ? 'is-active' : ''}
                onClick={() => switchTab('backups')}
              >
                {t('app.serverSettingsBackups')}
              </button>
              <button
                role="tab"
                id="server-settings-logs-tab"
                aria-controls="server-settings-logs-panel"
                aria-selected={tab === 'logs'}
                className={tab === 'logs' ? 'is-active' : ''}
                onClick={() => switchTab('logs')}
              >
                {t('app.serverSettingsTabLogs')}
              </button>
              <button
                role="tab"
                id="server-settings-connections-tab"
                aria-controls="server-settings-connections-panel"
                aria-selected={tab === 'connections'}
                className={tab === 'connections' ? 'is-active' : ''}
                onClick={() => switchTab('connections')}
              >
                {t('app.serverSettingsTabConnections')}
              </button>
            </div>
            {isConfigDirty && (
              <span className="settings-badge unsaved-badge">{t('app.unsavedChangesBadge')}</span>
            )}
          </div>

          <div
            role="tabpanel"
            id="server-settings-configuration-panel"
            aria-labelledby="server-settings-configuration-tab"
            hidden={tab !== 'configuration'}
          >
            <div className="settings-stack">
              <div className="settings-card config-card">
                <div className="settings-card-heading">
                  <div>
                    <h2>{t('app.serverSettingsSambaConfig')}</h2>
                    <p>{t('app.serverSettingsSambaConfigHint')}</p>
                  </div>
                  <span className="settings-badge">00-global.conf</span>
                </div>
                <div className="config-mode" role="tablist" aria-label={t('app.serverSettingsConfigMode')}>
                  <button
                    role="tab"
                    type="button"
                    aria-selected={configMode === 'structured'}
                    className={configMode === 'structured' ? 'is-active' : ''}
                    onClick={() => switchConfigMode('structured')}
                  >
                    {t('app.serverSettingsStructured')}
                  </button>
                  <button
                    role="tab"
                    type="button"
                    aria-selected={configMode === 'text'}
                    className={configMode === 'text' ? 'is-active' : ''}
                    onClick={() => switchConfigMode('text')}
                  >
                    {t('app.serverSettingsText')}
                  </button>
                </div>
                {configMode === 'structured' ? (
                  <>
                    <SambaConfigForm
                      values={configValues}
                      onChange={setConfigValues}
                      disabled={configLoading || configSaving}
                    />
                    <p className="settings-hint">{t('app.serverSettingsStructuredHint')}</p>
                  </>
                ) : (
                  <label className="settings-field config-field">
                    <span>{t('app.serverSettingsConfigFile')}</span>
                    <textarea
                      className="config-textarea"
                      value={config}
                      onChange={(event) => setConfig(event.target.value)}
                      spellCheck={false}
                      disabled={configLoading || configSaving}
                    />
                  </label>
                )}
                {configError && <p className="form-error" role="alert">{configError}</p>}
                {configLoading && <p className="settings-hint">{t('app.loading')}</p>}
                <div className="settings-toolbar">
                  <button className="secondary-button" type="button" onClick={() => void reloadConfig()} disabled={configLoading || configSaving}>
                    {t('app.serverSettingsConfigReload')}
                  </button>
                  <button className="primary-button" type="button" onClick={() => void saveConfig()} disabled={configLoading || configSaving || !config.trim()}>
                    {configSaving ? t('app.saving') : t('app.serverSettingsConfigSave')}
                  </button>
                </div>
              </div>

            </div>
          </div>

          <div
            role="tabpanel"
            id="server-settings-convenience-panel"
            aria-labelledby="server-settings-convenience-tab"
            hidden={tab !== 'convenience'}
          >
            <ShareDefaultsCard
              value={settings.shareDefaults}
              disabled={loading}
              onSave={(shareDefaults) => saveSettings({ ...settings, shareDefaults }, t('app.serverSettingsShareDefaultsSaved'))}
            />
          </div>

          <div
            role="tabpanel"
            id="server-settings-backups-panel"
            aria-labelledby="server-settings-backups-tab"
            hidden={tab !== 'backups'}
          >
            <ServerBackupsPanel
              key={`${profileID}-${backupsTick}`}
              profileID={profileID}
              retentionDays={settings.backupRetentionDays}
              loading={loading}
              onRetentionChange={(days) => void saveSettings({ ...settings, backupRetentionDays: days })}
              onRestored={(entry) => {
                if (entry.kind === 'global' || entry.kind === 'main') {
                  void reloadConfig();
                } else if (entry.kind === 'share' || entry.kind === 'manifest') {
                  onSharesChanged?.();
                }
              }}
            />
          </div>

          <div
            role="tabpanel"
            id="server-settings-logs-panel"
            aria-labelledby="server-settings-logs-tab"
            hidden={tab !== 'logs'}
          >
            <ServerLogsCard
              profileID={profileID}
              logs={logs}
              logLines={settings.logLines}
              loading={loading}
              onLogLinesChange={(lines) => void saveSettings({ ...settings, logLines: lines })}
              onLogsChange={setLogs}
              onError={setError}
            />
          </div>

          {tab === 'connections' && <ConnectionsPanel profileID={profileID} />}
        </>
      )}
    </section>
  );
}