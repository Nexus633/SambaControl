import { useLanguage } from '../i18n';
import { formatAppLogEntry } from '../lib/logEntryDisplay';
import type { AppLogEntry } from '../models/serverProfile';

type Props = {
  logs: AppLogEntry[];
  loading: boolean;
  onRefresh: () => void;
  onRequestClear: () => void;
};

export default function AppLogsCard({
  logs,
  loading,
  onRefresh,
  onRequestClear,
}: Props) {
  const { language, t } = useLanguage();

  return (
    <div className="settings-card logs-card">
      <div className="settings-card-heading">
        <div>
          <h2>{t('app.logs')}</h2>
          <p>{t('app.logsHint')}</p>
        </div>
        <span className="settings-count">{logs.length}</span>
      </div>
      <div className="settings-toolbar">
        <button className="secondary-button" type="button" onClick={onRefresh} disabled={loading}>
          {t('app.refreshLogs')}
        </button>
        <button className="secondary-button" type="button" onClick={onRequestClear} disabled={logs.length === 0}>
          {t('app.clearLogs')}
        </button>
      </div>
      {loading ? <p className="settings-hint">…</p> : logs.length === 0 ? (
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
                  <time dateTime={entry.timestamp}>
                    {new Date(entry.timestamp).toLocaleString(language === 'de' ? 'de-DE' : 'en-US')}
                  </time>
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
  );
}
