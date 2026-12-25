import { useCallback, useEffect, useState } from 'react';
import type { ServerSettings, SambaLogResult } from '../models/serverProfile';
import {
  getSambaLogs,
  getServerSettings,
  saveServerSettings,
} from '../sshApi';
import { useToast } from './Toast';
import { useLanguage } from '../i18n';

export default function ServerSettingsPanel({ profileID }: { profileID: string }) {
  const { notify } = useToast();
  const { t } = useLanguage();
  const [settings, setSettings] = useState<ServerSettings | null>(null);
  const [logs, setLogs] = useState<SambaLogResult | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [presetName, setPresetName] = useState('');
  const [presetDescription, setPresetDescription] = useState('');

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
      setError(loadError instanceof Error ? loadError.message : t('app.serverSettingsLoadError'));
    } finally {
      setLoading(false);
    }
  }, [profileID, settings?.logLines]);

  useEffect(() => {
    void load();
  }, [load]);

  async function save(next: ServerSettings) {
    try {
      const saved = await saveServerSettings(profileID, next);
      setSettings(saved);
      setError('');
      notify(t('app.serverSettingsSaved'));
    } catch (saveError) {
      setError(saveError instanceof Error ? saveError.message : t('app.serverSettingsSaveError'));
      notify(t('app.serverSettingsSaveError'), 'error');
    }
  }

  async function refreshLogs() {
    try {
      setLogs(await getSambaLogs(profileID, settings?.logLines ?? 200));
      setError('');
    } catch (logError) {
      setError(logError instanceof Error ? logError.message : t('app.serverSettingsLogError'));
    }
  }

  function addPreset() {
    if (!settings) return;
    const name = presetName.trim();
    if (!name) return;
    save({
      ...settings,
      presets: [
        ...settings.presets,
        { id: `preset-${Date.now()}`, name, description: presetDescription.trim() },
      ],
    });
    setPresetName('');
    setPresetDescription('');
    notify(t('app.serverSettingsPresetSaved'));
  }

  if (loading && !settings) {
    return <section className="share-panel" aria-label={t('app.serverSettings')}><div className="table-empty"><h3>{t('app.loading')}</h3></div></section>;
  }

  return (
    <section className="share-panel" aria-label={t('app.serverSettings')}>
      {error && <p className="storage-error" role="alert">{error}</p>}
      {settings && (
        <div className="settings-grid">
          <div className="settings-card">
            <div className="settings-card-heading">
              <div>
                <h2>{t('app.serverSettingsLogs')}</h2>
                <p>{t('app.serverSettingsLogsHint')}</p>
              </div>
              <span className="settings-count">{logs?.entries.length ?? 0}</span>
            </div>
            <div className="settings-toolbar">
              <label className="settings-field">
                <span>{t('app.serverSettingsLogLines')}</span>
                <select
                  value={settings.logLines}
                  onChange={(event) => void save({ ...settings, logLines: Number(event.target.value) })}
                >
                  {[100, 200, 500, 1000, 2000].map((lines) => <option key={lines} value={lines}>{lines}</option>)}
                </select>
              </label>
              <button className="secondary-button" type="button" onClick={() => void refreshLogs()}>{t('app.serverSettingsRefresh')}</button>
            </div>
            {logs?.warning && <p className="settings-hint">{logs.warning}</p>}
            {logs ? (
              <pre className="log-output">{logs.entries.length ? logs.entries.join('\n') : t('app.serverSettingsNoEntries')}</pre>
            ) : (
              <div className="table-empty log-empty"><div className="empty-symbol" aria-hidden="true">—</div><h3>{t('app.serverSettingsNoLogs')}</h3></div>
            )}
          </div>

          <div className="settings-card">
            <div className="settings-card-heading">
              <div>
                <h2>{t('app.serverSettingsPresets')}</h2>
                <p>{t('app.serverSettingsPresetsHint')}</p>
              </div>
              <span className="settings-badge">{t('app.serverSettingsPresetOpen')}</span>
            </div>
            <div className="settings-options">
              <label className="settings-field"><span>{t('app.serverSettingsPresetName')}</span><input value={presetName} onChange={(event) => setPresetName(event.target.value)} placeholder={t('app.serverSettingsPresetPlaceholder')} /></label>
              <label className="settings-field"><span>{t('app.serverSettingsPresetDescription')}</span><input value={presetDescription} onChange={(event) => setPresetDescription(event.target.value)} placeholder={t('app.serverSettingsPresetDescriptionPlaceholder')} /></label>
              <button className="secondary-button" type="button" onClick={addPreset} disabled={!presetName.trim()}>{t('app.serverSettingsPresetSave')}</button>
            </div>
            {settings.presets.length === 0 ? (
              <div className="table-empty log-empty"><div className="empty-symbol" aria-hidden="true">—</div><h3>{t('app.serverSettingsNoPresets')}</h3></div>
            ) : (
              <ul className="log-list">
                {settings.presets.map((preset) => (
                  <li key={preset.id} className="log-entry log-info">
                    <div className="log-meta"><span>{t('app.serverSettingsPresetName')}</span></div>
                    <p><strong>{preset.name}</strong></p>
                    {preset.description && <code>{preset.description}</code>}
                  </li>
                ))}
              </ul>
            )}
          </div>
        </div>
      )}
    </section>
  );
}