import { useCallback, useEffect, useState } from 'react';
import ChangelogDialog from './ChangelogDialog';
import ConfirmDialog from './ConfirmDialog';
import StorageUnitSettingsCard from './StorageUnitSettingsCard';
import { REPOSITORY_URL, SPONSORS_URL } from '../constants';
import { languageNames, type Language } from '../lang';
import { useLanguage } from '../i18n';
import type { AppUpdaterState } from '../hooks/useAppUpdater';
import { handleExternalLinkClick } from '../lib/externalLinks';
import { formatAppLogEntry } from '../lib/logEntryDisplay';
import type { AppLogEntry, StorageUnitScale, StorageUnitSystem } from '../models/serverProfile';
import {
  clearAppLogs,
  exportBackupFile,
  getAppLogs,
  importBackupFile,
} from '../sshApi';

type SettingsTab = 'general' | 'logs';

type Props = {
  onDataChanged: () => void;
  onBack: () => void;
  showSpecialShares: boolean;
  onShowSpecialSharesChange: (value: boolean) => void;
  autoCheckUpdates: boolean;
  onAutoCheckUpdatesChange: (value: boolean) => void;
  storageUnitSystem?: StorageUnitSystem;
  storageUnitScale?: StorageUnitScale;
  onStorageUnitSystemChange?: (value: StorageUnitSystem) => void;
  onStorageUnitScaleChange?: (value: StorageUnitScale) => void;
  updater: AppUpdaterState;
};

export default function AppSettingsPanel({
  onDataChanged,
  onBack,
  showSpecialShares,
  onShowSpecialSharesChange,
  autoCheckUpdates,
  onAutoCheckUpdatesChange,
  storageUnitSystem = 'binary',
  storageUnitScale = 'auto',
  onStorageUnitSystemChange = () => undefined,
  onStorageUnitScaleChange = () => undefined,
  updater,
}: Props) {
  const { language, setLanguage, t } = useLanguage();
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
        <button className="secondary-button" type="button" onClick={onBack}>
          {t('app.backToApp')}
        </button>
      </div>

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
          aria-selected={settingsTab === 'logs'}
          className={settingsTab === 'logs' ? 'is-active' : ''}
          onClick={() => setSettingsTab('logs')}
        >
          {t('app.logsTab')}
        </button>
      </div>

      {message && <p className="storage-error" role="status">{message}</p>}

      {settingsTab === 'general' ? (
        <div className="settings-grid">
          <div className="settings-card">
            <div className="settings-card-heading">
              <div>
                <h2>{t('app.language')}</h2>
                <p>{t('app.languageHint')}</p>
              </div>
            </div>
            <label className="settings-field">
              <span>{t('app.language')}</span>
              <select value={language} onChange={(event) => setLanguage(event.target.value as Language)}>
                {(Object.entries(languageNames) as [Language, string][]).map(([code, name]) => (
                  <option key={code} value={code}>{name}</option>
                ))}
              </select>
            </label>
          </div>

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
                checked={showSpecialShares}
                onChange={(event) => onShowSpecialSharesChange(event.target.checked)}
              />
              <span>{t('app.showSpecialShares')}</span>
            </label>
            <p className="settings-hint">{t('app.showSpecialSharesHint')}</p>
          </div>

          <StorageUnitSettingsCard
            storageUnitSystem={storageUnitSystem}
            storageUnitScale={storageUnitScale}
            onStorageUnitSystemChange={onStorageUnitSystemChange}
            onStorageUnitScaleChange={onStorageUnitScaleChange}
          />

          <div className="settings-card">
            <div className="settings-card-heading">
              <div>
                <h2>{t('app.updates')}</h2>
                <p>{t('app.updatesHint')}</p>
              </div>
              <span className="settings-badge">{t('app.versionValue', { version: updater.appVersion })}</span>
            </div>
            <div className="settings-repository">
              <span>{t('app.repository')}</span>
              <a
                className="text-link"
                href={REPOSITORY_URL}
                target="_blank"
                rel="noreferrer"
                onClick={(event) => handleExternalLinkClick(event, REPOSITORY_URL)}
              >
                {REPOSITORY_URL}
              </a>
            </div>
            <div className="settings-repository">
              <span>{t('app.supportProject')}</span>
              <a
                className="text-link"
                href={SPONSORS_URL}
                target="_blank"
                rel="noreferrer"
                onClick={(event) => handleExternalLinkClick(event, SPONSORS_URL)}
              >
                {t('app.githubSponsors')}
              </a>
            </div>
            <label className="settings-field settings-check">
              <input
                type="checkbox"
                checked={autoCheckUpdates}
                onChange={(event) => onAutoCheckUpdatesChange(event.target.checked)}
              />
              <span>{t('app.autoCheckUpdates')}</span>
            </label>
            <p className="settings-hint">{t('app.autoCheckUpdatesHint')}</p>
            <div className="settings-toolbar">
              <button
                className="secondary-button"
                type="button"
                onClick={() => void updater.checkNow()}
                disabled={updater.checking || updater.downloading || updater.installing}
              >
                {updater.checking ? t('app.updateChecking') : t('app.checkUpdates')}
              </button>
              {updater.status?.updateAvailable && !updater.status.downloaded && (
                <button
                  className="secondary-button"
                  type="button"
                  onClick={() => void updater.downloadNow()}
                  disabled={updater.downloading || updater.installing}
                >
                  {updater.downloading ? t('app.updateDownloading') : t('app.updateDownload')}
                </button>
              )}
              {updater.status?.updateAvailable && changelog && (
                <button
                  className="secondary-button"
                  type="button"
                  onClick={() => setChangelogOpen(true)}
                >
                  {t('app.updateShowChangelog')}
                </button>
              )}
              {updater.status?.downloaded && (
                <button
                  className="primary-button"
                  type="button"
                  onClick={() => void updater.installAndRestart()}
                  disabled={updater.installing}
                >
                  {t('app.updateRestartInstall')}
                </button>
              )}
            </div>
            {updater.error ? (
              <p className="form-error" role="alert">{updater.error}</p>
            ) : updater.status?.downloaded && updater.status.latestVersion ? (
              <p className="settings-hint">{t('app.updateReadyTitle', { version: updater.status.latestVersion })}</p>
            ) : updater.status?.updateAvailable && updater.status.latestVersion ? (
              <p className="settings-hint">{`${t('app.updatesNew')} v${updater.status.latestVersion}`}</p>
            ) : updater.checkedUpToDate ? (
              <p className="settings-hint">{t('app.updatesCurrent')}</p>
            ) : null}
          </div>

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
      ) : (
        <div className="settings-card logs-card">
          <div className="settings-card-heading">
            <div>
              <h2>{t('app.logs')}</h2>
              <p>{t('app.logsHint')}</p>
            </div>
            <span className="settings-count">{logs.length}</span>
          </div>
          <div className="settings-toolbar">
            <button className="secondary-button" type="button" onClick={() => void loadLogs()} disabled={logsLoading}>{t('app.refreshLogs')}</button>
            <button className="secondary-button" type="button" onClick={() => setConfirmClear(true)} disabled={logs.length === 0}>{t('app.clearLogs')}</button>
          </div>
          {logsLoading ? <p className="settings-hint">…</p> : logs.length === 0 ? (
            <div className="table-empty log-empty">
              <div className="empty-symbol" aria-hidden="true">—</div>
              <h3>{t('app.emptyLogs')}</h3>
            </div>
          ) : (
            <ul className="log-list">
              {logs.map((entry, index) => {
                const formatted = formatAppLogEntry(entry, t);
                return (
                  <li key={`${entry.timestamp}-${index}`} className={`log-entry log-${entry.level}`}>
                    <div className="log-meta">
                      <time dateTime={entry.timestamp}>{new Date(entry.timestamp).toLocaleString(language === 'de' ? 'de-DE' : 'en-US')}</time>
                      <span>{entry.level}</span>
                    </div>
                    <p>{formatted.message}</p>
                    {formatted.detail && <code>{formatted.detail}</code>}
                  </li>
                );
              })}
            </ul>
          )}
        </div>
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