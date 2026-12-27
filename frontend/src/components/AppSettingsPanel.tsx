import { useCallback, useEffect, useRef, useState } from 'react';
import ConfirmDialog from './ConfirmDialog';
import { REPOSITORY_URL } from '../constants';
import { languageNames, type Language } from '../lang';
import { useLanguage } from '../i18n';
import type { AppLogEntry, AppSettings, ServerProfile, ServerSettings } from '../models/serverProfile';
import {
  clearAppLogs,
  createServerProfile,
  getAppLogs,
  getAppSettings,
  getServerSettings,
  listServerProfiles,
  saveAppSettings,
  saveServerSettings,
} from '../sshApi';

export const APP_VERSION = '1.0.0';

type SettingsTab = 'general' | 'logs';

type Props = {
  onDataChanged: () => void;
  onBack: () => void;
  showSpecialShares: boolean;
  onShowSpecialSharesChange: (value: boolean) => void;
};

export default function AppSettingsPanel({ onDataChanged, onBack, showSpecialShares, onShowSpecialSharesChange }: Props) {
  const { language, setLanguage, t } = useLanguage();
  const [logs, setLogs] = useState<AppLogEntry[]>([]);
  const [logsLoading, setLogsLoading] = useState(true);
  const [confirmClear, setConfirmClear] = useState(false);
  const [message, setMessage] = useState('');
  const [updateState, setUpdateState] = useState('');
  const [checkingUpdates, setCheckingUpdates] = useState(false);
  const [settingsTab, setSettingsTab] = useState<SettingsTab>('general');
  const fileInput = useRef<HTMLInputElement>(null);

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

  async function checkUpdates() {
    setCheckingUpdates(true);
    setUpdateState('');
    try {
      const match = REPOSITORY_URL.match(/github\.com\/([^\/]+)\/([^\/?#]+)/);
      const apiUrl = match
        ? `https://api.github.com/repos/${match[1]}/${match[2]}/releases/latest`
        : `${REPOSITORY_URL.replace(/\/$/, '')}/releases/latest`;
      const response = await fetch(apiUrl, { headers: { Accept: 'application/vnd.github+json' } });
      if (!response.ok) throw new Error('release lookup failed');
      const release = await response.json() as { tag_name?: string };
      const latest = release.tag_name ?? '';
      setUpdateState(latest.replace(/^v/, '') === APP_VERSION ? t('app.updatesCurrent') : `${t('app.updatesNew')} ${latest}`);
    } catch {
      setUpdateState(t('app.updatesError'));
    } finally {
      setCheckingUpdates(false);
    }
  }

  async function exportBackup() {
    try {
      const profiles = await listServerProfiles();
      const settings = await Promise.all(profiles.map((profile) => getServerSettings(profile.id)));
      const appSettings = await getAppSettings();
      const appLogs = await getAppLogs(200);
      const payload = {
        app: 'Samba Control',
        version: APP_VERSION,
        exportedAt: new Date().toISOString(),
        profiles,
        serverSettings: settings,
        appSettings,
        appLogs,
      };
      const blob = new Blob([JSON.stringify(payload, null, 2)], { type: 'application/json' });
      const url = URL.createObjectURL(blob);
      const anchor = document.createElement('a');
      anchor.href = url;
      anchor.download = 'samba-control-backup.json';
      anchor.click();
      URL.revokeObjectURL(url);
      setMessage(t('app.backupExported'));
    } catch {
      setMessage(t('app.backupImportError'));
    }
  }

  async function importBackup(file: File) {
    try {
      const parsed = JSON.parse(await file.text()) as {
        profiles?: ServerProfile[];
        serverSettings?: ServerSettings[];
        appSettings?: AppSettings;
      };
      if (!Array.isArray(parsed.profiles)) throw new Error('missing profiles');
      for (const profile of parsed.profiles) {
        await createServerProfile(profile);
      }
      for (const settings of parsed.serverSettings ?? []) {
        await saveServerSettings(settings.profileId, settings);
      }
      if (parsed.appSettings) {
        await saveAppSettings(parsed.appSettings);
      }
      setMessage(t('app.backupImported'));
      onDataChanged();
    } catch {
      setMessage(t('app.backupImportError'));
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

          <div className="settings-card">
            <div className="settings-card-heading">
              <div>
                <h2>{t('app.updates')}</h2>
                <p>{t('app.updatesHint')}</p>
              </div>
              <span className="settings-badge">{t('app.versionValue', { version: APP_VERSION })}</span>
            </div>
            <div className="settings-repository">
              <span>{t('app.repository')}</span>
              <a className="text-link" href={REPOSITORY_URL} target="_blank" rel="noreferrer">
                {REPOSITORY_URL}
              </a>
            </div>
            <div className="settings-toolbar">
              <button className="secondary-button" type="button" onClick={() => void checkUpdates()} disabled={checkingUpdates}>
                {checkingUpdates ? '…' : t('app.checkUpdates')}
              </button>
            </div>
            <p className="settings-hint">{updateState}</p>
          </div>

          <div className="settings-card">
            <div className="settings-card-heading">
              <div>
                <h2>{t('app.export')} / {t('app.import')}</h2>
                <p>{t('app.importHint')}</p>
              </div>
            </div>
            <div className="settings-toolbar">
              <button className="secondary-button" type="button" onClick={() => void exportBackup()}>{t('app.export')}</button>
              <button className="secondary-button" type="button" onClick={() => fileInput.current?.click()}>{t('app.import')}</button>
              <input ref={fileInput} type="file" accept="application/json,.json" className="hidden-file-input"
                onChange={(event) => {
                  const file = event.target.files?.[0];
                  if (file) void importBackup(file);
                  event.target.value = '';
                }}
              />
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
              {logs.map((entry, index) => (
                <li key={`${entry.timestamp}-${index}`} className={`log-entry log-${entry.level}`}>
                  <div className="log-meta">
                    <time dateTime={entry.timestamp}>{new Date(entry.timestamp).toLocaleString(language === 'de' ? 'de-DE' : 'en-US')}</time>
                    <span>{entry.level}</span>
                  </div>
                  <p>{t(entry.message, entry.params)}</p>
                  {entry.detail && <code>{entry.detail}</code>}
                </li>
              ))}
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
    </section>
  );
}