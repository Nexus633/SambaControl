import { useCallback, useEffect, useState } from 'react';
import { useMCPRefresh } from '../hooks/useMCPBridge';
import type { SambaConnection } from '../sshApi';
import { getSambaConnections } from '../sshApi';
import { useLanguage } from '../i18n';
import { formatBackendError } from '../lib/backendMessages';
import TablePagination, { usePagination } from './TablePagination';

type Props = { profileID: string };

export default function ConnectionsPanel({ profileID }: Props) {
  const { t } = useLanguage();
  const [connections, setConnections] = useState<SambaConnection[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const pagination = usePagination(connections, 10);

  const load = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      setConnections(await getSambaConnections(profileID));
    } catch (loadError) {
      setError(formatBackendError(loadError, t, t('app.connectionsError')));
    } finally {
      setLoading(false);
    }
  }, [profileID, t]);

  useEffect(() => {
    void load();
  }, [load]);

  useMCPRefresh(profileID, true, ['mounts', 'shares', 'users', 'all'], () => void load());

  return (
    <div className="settings-stack">
      <div className="settings-card">
        <div className="settings-card-heading">
          <div>
            <h2>{t('app.connectionsTitle')}</h2>
            <p>{t('app.connectionsHint')}</p>
          </div>
          <span className="settings-count">{connections.length}</span>
        </div>
        <div className="settings-toolbar settings-toolbar-end">
          <button className="secondary-button" type="button" onClick={() => void load()} disabled={loading}>
            {loading ? t('app.loading') : t('app.connectionsRefresh')}
          </button>
        </div>
        {error && <p className="form-error" role="alert">{error}</p>}
        {loading && connections.length === 0 ? (
          <div className="table-empty">
            <div className="empty-symbol" aria-hidden="true">—</div>
            <h3>{t('app.loading')}</h3>
          </div>
        ) : !loading && connections.length === 0 ? (
          <div className="table-empty">
            <div className="empty-symbol" aria-hidden="true">—</div>
            <h3>{t('app.connectionsEmpty')}</h3>
            <p>{t('app.connectionsEmptyHint')}</p>
          </div>
        ) : (
          <>
            <div className="table-header connections-table" role="row">
              <span>{t('app.connectionsUser')}</span>
              <span>{t('app.connectionsHost')}</span>
              <span>{t('app.connectionsName')}</span>
              <span>{t('app.connectionsSince')}</span>
            </div>
            <div className="table-body" role="rowgroup">
              {pagination.pageItems.map((connection) => (
                <div
                  className="table-row connections-table"
                  role="row"
                  key={`${connection.username}-${connection.remote_machine}-${connection.hostname}-${connection.connect_time ?? ''}`}
                >
                  <span role="cell"><strong>{connection.username}</strong></span>
                  <span role="cell" className="monospace">{connection.remote_machine || '—'}</span>
                  <span role="cell">{connection.hostname || '—'}</span>
                  <span role="cell">{connection.connect_time || '—'}</span>
                </div>
              ))}
            </div>
            <TablePagination
              page={pagination.page}
              pageSize={pagination.pageSize}
              totalItems={pagination.totalItems}
              totalPages={pagination.totalPages}
              startIndex={pagination.startIndex}
              endIndex={pagination.endIndex}
              onPageChange={pagination.setPage}
              onPageSizeChange={pagination.setPageSize}
            />
          </>
        )}
      </div>
    </div>
  );
}