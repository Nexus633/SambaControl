import { useCallback, useEffect, useState } from 'react';
import type { Preset, ServerSettings, SambaLogResult } from '../models/serverProfile';
import {
  getSambaLogs,
  getServerSettings,
  saveServerSettings,
} from '../sshApi';
import ConfirmDialog from './ConfirmDialog';
import { useToast } from './Toast';
import { useLanguage } from '../i18n';

function PencilIcon() {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M4 20h4L19.5 8.5a2.1 2.1 0 0 0-3-3L5 17v3Z" />
      <path d="m14.5 6.5 3 3" />
    </svg>
  );
}

function TrashIcon() {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v6M14 11v6" />
    </svg>
  );
}

function presetLogLinesValue(preset: Preset, fallback: number) {
  return preset.logLines && preset.logLines > 0 ? preset.logLines : fallback;
}

export default function ServerSettingsPanel({ profileID }: { profileID: string }) {
  const { notify } = useToast();
  const { t } = useLanguage();
  const [settings, setSettings] = useState<ServerSettings | null>(null);
  const [logs, setLogs] = useState<SambaLogResult | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [presetName, setPresetName] = useState('');
  const [presetDescription, setPresetDescription] = useState('');
  const [presetLogLines, setPresetLogLines] = useState(200);
  const [editingPresetId, setEditingPresetId] = useState<string | null>(null);
  const [presetToDelete, setPresetToDelete] = useState<Preset | null>(null);
  const [presetDeleteBusy, setPresetDeleteBusy] = useState(false);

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

  useEffect(() => {
    if (!editingPresetId && settings) setPresetLogLines(settings.logLines);
  }, [editingPresetId, settings?.logLines]);

  async function save(next: ServerSettings, successMessage = t('app.serverSettingsSaved')): Promise<boolean> {
    try {
      const saved = await saveServerSettings(profileID, next);
      setSettings(saved);
      setError('');
      notify(successMessage);
      return true;
    } catch (saveError) {
      setError(saveError instanceof Error ? saveError.message : t('app.serverSettingsSaveError'));
      notify(t('app.serverSettingsSaveError'), 'error');
      return false;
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

  function resetPresetForm() {
    setPresetName('');
    setPresetDescription('');
    setPresetLogLines(settings?.logLines ?? 200);
    setEditingPresetId(null);
  }

  async function addPreset() {
    if (!settings) return;
    const name = presetName.trim();
    if (!name) return;
    const preset: Preset = {
      id: `preset-${Date.now()}`,
      name,
      description: presetDescription.trim(),
      logLines: presetLogLines,
    };
    const ok = await save(
      { ...settings, presets: [...settings.presets, preset] },
      t('app.serverSettingsPresetSaved'),
    );
    if (ok) resetPresetForm();
  }

  function startEditPreset(preset: Preset) {
    setEditingPresetId(preset.id);
    setPresetName(preset.name);
    setPresetDescription(preset.description);
    setPresetLogLines(presetLogLinesValue(preset, settings?.logLines ?? 200));
  }

  function cancelEditPreset() {
    resetPresetForm();
  }

  async function updatePreset() {
    if (!settings || !editingPresetId) return;
    const name = presetName.trim();
    if (!name) return;
    const preset = settings.presets.find((item) => item.id === editingPresetId);
    if (!preset) return;
    const updated: Preset = {
      ...preset,
      name,
      description: presetDescription.trim(),
      logLines: presetLogLines,
    };
    const ok = await save(
      { ...settings, presets: settings.presets.map((item) => item.id === preset.id ? updated : item) },
      t('app.serverSettingsPresetUpdated', { name }),
    );
    if (ok) resetPresetForm();
  }

  async function applyPreset(preset: Preset) {
    if (!settings) return;
    const logLines = presetLogLinesValue(preset, settings.logLines);
    await save({ ...settings, logLines }, t('app.serverSettingsPresetApplied', { name: preset.name }));
  }

  async function confirmDeletePreset() {
    if (!settings || !presetToDelete) return;
    setPresetDeleteBusy(true);
    const ok = await save(
      { ...settings, presets: settings.presets.filter((item) => item.id !== presetToDelete.id) },
      t('app.serverSettingsPresetDeleted', { name: presetToDelete.name }),
    );
    setPresetDeleteBusy(false);
    if (ok) setPresetToDelete(null);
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
              <span className="settings-badge">{t('app.serverSettingsLogLines')}</span>
            </div>
            <div className="settings-options">
              <label className="settings-field"><span>{t('app.serverSettingsPresetName')}</span><input value={presetName} onChange={(event) => setPresetName(event.target.value)} placeholder={t('app.serverSettingsPresetPlaceholder')} /></label>
              <label className="settings-field"><span>{t('app.serverSettingsPresetDescription')}</span><input value={presetDescription} onChange={(event) => setPresetDescription(event.target.value)} placeholder={t('app.serverSettingsPresetDescriptionPlaceholder')} /></label>
              <label className="settings-field"><span>{t('app.serverSettingsLogLines')}</span>
                <select value={presetLogLines} onChange={(event) => setPresetLogLines(Number(event.target.value))}>
                  {[100, 200, 500, 1000, 2000].map((lines) => <option key={lines} value={lines}>{lines}</option>)}
                </select>
              </label>
              <div className="preset-form-actions">
                <button className="secondary-button" type="button" onClick={() => void (editingPresetId ? updatePreset() : addPreset())} disabled={!presetName.trim()}>
                  {editingPresetId ? t('app.serverSettingsPresetUpdate') : t('app.serverSettingsPresetSave')}
                </button>
                {editingPresetId && <button className="secondary-button" type="button" onClick={cancelEditPreset}>{t('app.cancel')}</button>}
              </div>
            </div>
            {settings.presets.length === 0 ? (
              <div className="table-empty log-empty"><div className="empty-symbol" aria-hidden="true">—</div><h3>{t('app.serverSettingsNoPresets')}</h3></div>
            ) : (
              <ul className="log-list">
                {settings.presets.map((preset) => (
                  <li key={preset.id} className="log-entry log-info preset-entry">
                    <div className="preset-main">
                      <strong>{preset.name}</strong>
                      {preset.description && <code>{preset.description}</code>}
                      <span className="preset-meta">{presetLogLinesValue(preset, settings.logLines)} {t('app.serverSettingsLogLines')}</span>
                    </div>
                    <div className="preset-actions">
                      <button className="tiny-button" type="button" onClick={() => void applyPreset(preset)}>
                        {t('app.serverSettingsPresetApply')}
                      </button>
                      <button
                        className="preset-action-icon"
                        type="button"
                        aria-label={t('app.serverSettingsPresetEdit', { name: preset.name })}
                        title={t('app.serverSettingsPresetEdit', { name: preset.name })}
                        onClick={() => startEditPreset(preset)}
                      >
                        <PencilIcon />
                      </button>
                      <button
                        className="preset-action-icon danger"
                        type="button"
                        aria-label={t('app.serverSettingsPresetDelete', { name: preset.name })}
                        title={t('app.serverSettingsPresetDelete', { name: preset.name })}
                        onClick={() => setPresetToDelete(preset)}
                      >
                        <TrashIcon />
                      </button>
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </div>
        </div>
      )}
      {presetToDelete && (
        <ConfirmDialog
          title={t('app.serverSettingsPresetDeleteTitle', { name: presetToDelete.name })}
          message={t('app.serverSettingsPresetDeleteMessage')}
          confirmLabel={t('app.serverSettingsPresetDeleteConfirm')}
          busy={presetDeleteBusy}
          onCancel={() => { if (!presetDeleteBusy) setPresetToDelete(null); }}
          onConfirm={() => void confirmDeletePreset()}
        />
      )}
    </section>
  );
}