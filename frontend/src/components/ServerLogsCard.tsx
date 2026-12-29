import { useEffect, useMemo, useState } from 'react';
import { useLanguage } from '../i18n';
import { useToast } from './Toast';
import { formatBackendError, translateBackendText } from '../lib/backendMessages';
import { filterSambaLogEntries, type SambaLogLevelFilter } from '../lib/sambaLogFilter';
import type { SambaLogResult, SambaLogSource } from '../models/serverProfile';
import { getSambaLogsFromSource } from '../sambaLogsApi';

type Props = {
  profileID: string;
  logs: SambaLogResult | null;
  logLines: number;
  loading: boolean;
  onLogLinesChange: (lines: number) => void;
  onLogsChange: (logs: SambaLogResult) => void;
  onError: (message: string) => void;
};

export default function ServerLogsCard({
  profileID,
  logs,
  logLines,
  loading,
  onLogLinesChange,
  onLogsChange,
  onError,
}: Props) {
  const { t } = useLanguage();
  const { notify } = useToast();
  const [source, setSource] = useState<SambaLogSource>('auto');
  const [clientFile, setClientFile] = useState('');
  const [query, setQuery] = useState('');
  const [level, setLevel] = useState<SambaLogLevelFilter>('all');
  const [fetching, setFetching] = useState(false);

  useEffect(() => {
    setSource('auto');
    setClientFile('');
    setQuery('');
    setLevel('all');
  }, [profileID]);

  const clientFiles = logs?.clientFiles ?? [];
  const emptyClientSet = new Set(logs?.emptyClientFiles ?? []);
  const rawEntries = logs?.entries ?? [];
  const isFiltered = query.trim() !== '' || level !== 'all';

  const filteredEntries = useMemo(
    () => filterSambaLogEntries(rawEntries, query, level),
    [rawEntries, query, level],
  );

  async function loadLogs(nextSource: SambaLogSource, nextClientFile: string, nextLines = logLines) {
    setFetching(true);
    try {
      const next = await getSambaLogsFromSource(profileID, nextLines, nextSource, nextClientFile);
      onLogsChange(next);
      onError('');
    } catch (logError) {
      onError(formatBackendError(logError, t, t('app.serverSettingsLogError')));
    } finally {
      setFetching(false);
    }
  }

  function handleSourceChange(nextSource: SambaLogSource) {
    setSource(nextSource);
    const nextClient = nextSource === 'client' ? clientFile : '';
    if (nextSource !== 'client') setClientFile('');
    void loadLogs(nextSource, nextClient);
  }

  function handleClientChange(nextClient: string) {
    setClientFile(nextClient);
    void loadLogs('client', nextClient);
  }

  function handleLinesChange(nextLines: number) {
    onLogLinesChange(nextLines);
    void loadLogs(source, source === 'client' ? clientFile : '', nextLines);
  }

  function handleDownload() {
    const entries = isFiltered ? filteredEntries : rawEntries;
    if (!entries.length) return;
    const blob = new Blob([entries.join('\n')], { type: 'text/plain' });
    const url = URL.createObjectURL(blob);
    const anchor = document.createElement('a');
    anchor.href = url;
    anchor.download = `samba-logs-${profileID}-${new Date().toISOString().replace(/[:.]/g, '-')}.log`;
    document.body.appendChild(anchor);
    anchor.click();
    anchor.remove();
    URL.revokeObjectURL(url);
    notify(t('app.logsDownloaded'));
  }

  const busy = loading || fetching;
  const countLabel = isFiltered && rawEntries.length > 0
    ? `${filteredEntries.length} / ${rawEntries.length}`
    : String(rawEntries.length);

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
            <span className="settings-count">{countLabel}</span>
          </div>
        </div>
        <div className="settings-toolbar">
          <div className="toolbar-actions">
            <label className="settings-field">
              <span>{t('app.serverSettingsLogSource')}</span>
              <select
                value={source}
                disabled={busy}
                onChange={(event) => handleSourceChange(event.target.value as SambaLogSource)}
              >
                <option value="auto">{t('app.serverSettingsLogSourceAuto')}</option>
                <option value="journald">{t('app.serverSettingsLogSourceJournald')}</option>
                <option value="smbd">{t('app.serverSettingsLogSourceSmbd')}</option>
                <option value="client">{t('app.serverSettingsLogSourceClient')}</option>
              </select>
            </label>
            {source === 'client' && (
              <label className="settings-field">
                <span>{t('app.serverSettingsLogClient')}</span>
                <select
                  value={clientFile}
                  disabled={busy}
                  onChange={(event) => handleClientChange(event.target.value)}
                >
                  <option value="">{t('app.serverSettingsLogClientAll')}</option>
                  {clientFiles.map((file) => (
                    <option key={file} value={file}>
                      {emptyClientSet.has(file) ? `${file} (${t('app.serverSettingsLogEmptyFile')})` : file}
                    </option>
                  ))}
                </select>
              </label>
            )}
            <label className="settings-field">
              <span>{t('app.serverSettingsLogLines')}</span>
              <select
                value={logLines}
                disabled={busy}
                onChange={(event) => handleLinesChange(Number(event.target.value))}
              >
                {[100, 200, 500, 1000, 2000].map((lines) => (
                  <option key={lines} value={lines}>{lines}</option>
                ))}
              </select>
            </label>
          </div>
          <div className="toolbar-actions">
            <button
              className="secondary-button"
              type="button"
              onClick={() => void loadLogs(source, source === 'client' ? clientFile : '')}
              disabled={busy}
            >
              {t('app.serverSettingsRefresh')}
            </button>
            <button
              className="secondary-button"
              type="button"
              onClick={handleDownload}
              disabled={!filteredEntries.length}
            >
              {t('app.logsDownload')}
            </button>
          </div>
        </div>
        <div className="log-filter-bar">
          <label className="settings-field log-search-field">
            <span>{t('app.serverSettingsLogSearch')}</span>
            <input
              type="search"
              value={query}
              placeholder={t('app.serverSettingsLogSearchPlaceholder')}
              onChange={(event) => setQuery(event.target.value)}
            />
          </label>
          <label className="settings-field">
            <span>{t('app.serverSettingsLogLevel')}</span>
            <select
              value={level}
              onChange={(event) => setLevel(event.target.value as SambaLogLevelFilter)}
            >
              <option value="all">{t('app.serverSettingsLogLevelAll')}</option>
              <option value="warnings">{t('app.serverSettingsLogLevelWarnings')}</option>
              <option value="errors">{t('app.serverSettingsLogLevelErrors')}</option>
            </select>
          </label>
          {isFiltered && (
            <button
              className="secondary-button"
              type="button"
              onClick={() => {
                setQuery('');
                setLevel('all');
              }}
            >
              {t('app.serverSettingsLogClearFilter')}
            </button>
          )}
        </div>
        {logs?.warning && <p className="settings-hint">{translateBackendText(logs.warning, t)}</p>}
        {logs ? (
          <pre className="log-output">
            {filteredEntries.length
              ? filteredEntries.join('\n')
              : rawEntries.length
                ? t('app.serverSettingsLogNoMatches')
                : t('app.serverSettingsNoEntries')}
          </pre>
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
