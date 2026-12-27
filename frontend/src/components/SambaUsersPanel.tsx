import type { SambaUser } from '../sshApi';
import { useLanguage } from '../i18n';

type Props = {
  users: SambaUser[];
  loading: boolean;
  error?: string;
  busy: boolean;
  onRefresh: () => void;
  onCreate: () => void;
  onChangePassword: (user: SambaUser) => void;
  onDelete: (username: string) => void;
};

export default function SambaUsersPanel({ users, loading, error, busy, onRefresh, onCreate, onChangePassword, onDelete }: Props) {
  const { t } = useLanguage();
  return (
    <div className="share-panel">
      <div className="table-toolbar">
        <div>
          <h2>{t('app.usersTitle')}</h2>
          <span className="table-caption">
            {loading ? t('app.usersLoading') : t('app.usersCount', { count: users.length })}
          </span>
        </div>
        <div className="toolbar-actions">
          <button className="secondary-button" type="button" onClick={onRefresh} disabled={loading || busy}>
            {loading ? t('app.usersRefreshing') : t('app.serverSettingsRefresh')}
          </button>
          <button className="primary-button" type="button" onClick={onCreate} disabled={loading || busy}>
            {t('app.usersCreate')}
          </button>
        </div>
      </div>
      {error && <p className="form-error" role="alert">{error}</p>}
      <div className="table-header users-table" role="row">
        <span>{t('app.user')}</span><span>{t('app.uid')}</span><span>{t('app.description')}</span><span>{t('app.actions')}</span>
      </div>
      {!error && users.length === 0 && (
        <div className="table-empty">
          <div className="empty-symbol" aria-hidden="true">—</div>
          <h3>{loading ? t('app.usersLoading') : t('app.usersEmpty')}</h3>
          <p>
            {loading
              ? t('app.usersLoadingHint')
              : t('app.usersEmptyHint')}
          </p>
        </div>
      )}
      {!error && users.length > 0 && (
        <div className="table-body" role="rowgroup">
          {users.map((user) => (
            <div className="table-row user-row users-table" role="row" key={user.name}>
              <span role="cell"><strong>{user.name}</strong></span>
              <span role="cell" className="monospace">{user.uid || '—'}</span>
              <span role="cell">{user.description || '—'}</span>
              <span role="cell" className="row-actions">
                <button className="tiny-button" type="button" disabled={busy} onClick={() => onChangePassword(user)}>
                  {t('app.userPassword')}
                </button>
                <button className="tiny-button danger-text" type="button" disabled={busy} onClick={() => onDelete(user.name)}>
                  {t('app.userDelete')}
                </button>
              </span>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
