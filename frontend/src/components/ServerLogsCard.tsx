import { useLanguage } from '../i18n';
import { translateBackendText } from '../lib/backendMessages';
import type { SambaLogResult } from '../models/serverProfile';

type Props = {
  logs: SambaLogResult | null;
  logLines: number;
  loading: boolean;
  onLogLinesChange: (lines: number) => void;
  onRefresh: () => void;
  onDownload: () => void;
};

export default function ServerLogsCard({
  logs,
  logLines,
  loading,
  onLogLinesChange,
  onRefresh,
  onDownload,
}: Props) {
  const { t } = useLanguage();

  return (
    <div className="settings-stack">
      <div className="settings-card log-card">
        <div className="settings-card-heading">
          <div>
            <h2>{t('app.serverSettingsLogs')}</h2>
            <p>{t('app.serverSettingsLogsHint')}</p>
          </div>
          <div className="toolbar-actions">
            {logs?.source && logs.source !== 'unavailable' && (
              <span className="settings-badge">{logs.source}</span>
            )}
            <span className="settings-count">{logs?.entries.length ?? 0}</span>
          </div>
        </div>
        <div className="settings-toolbar">
          <label className="settings-field">
            <span>{t('app.serverSettingsLogLines')}</span>
            <select
              value={logLines}
              onChange={(event) => onLogLinesChange(Number(event.target.value))}
            >
              {[100, 200, 500, 1000, 2000].map((lines) => (
                <option key={lines} value={lines}>{lines}</option>
              ))}
            </select>
          </label>
          <div className="toolbar-actions">
            <button className="secondary-button" type="button" onClick={onRefresh} disabled={loading}>
              {t('app.serverSettingsRefresh')}
            </button>
            <button className="secondary-button" type="button" onClick={onDownload} disabled={!logs?.entries.length}>
              {t('app.logsDownload')}
            </button>
          </div>
        </div>
        {logs?.warning && <p className="settings-hint">{translateBackendText(logs.warning, t)}</p>}
        {logs ? (
          <pre className="log-output">{logs.entries.length ? logs.entries.join('\n') : t('app.serverSettingsNoEntries')}</pre>
        ) : (
          <div className="table-empty log-empty">
            <div className="empty-symbol" aria-hidden="true">—</div>
            <h3>{t('app.serverSettingsNoLogs')}</h3>
          </div>
        )}
      </div>
    </div>
  );
}
