import type { Share } from '../sshApi';
import { listNetworkDriveLetters } from '../sshApi';
import { useState } from 'react';
import { useLanguage } from '../i18n';
import NetworkDriveDialog from './NetworkDriveDialog';

type Props = {
  profileID: string;
  shares: Share[];
  loading: boolean;
  error?: string;
  showSpecialShares: boolean;
  onRefresh: () => void;
  onCreateShare: () => void;
  onEdit: (share: Share) => void;
  onDelete: (share: Share) => void;
};

function accessLabel(share: Share, t: (key: string) => string) {
  if (!share.available) return t('app.shareDisabled');
  return share.readOnly ? t('app.shareReadOnlyShort') : t('app.shareReadWrite');
}

export default function SharesPanel({ profileID, shares, loading, error, showSpecialShares, onRefresh, onCreateShare, onEdit, onDelete }: Props) {
  const { t } = useLanguage();
  const [driveLetters, setDriveLetters] = useState<string[]>([]);
  const [mappingShare, setMappingShare] = useState('');
  const [dialogOpen, setDialogOpen] = useState(false);
  const [dialogError, setDialogError] = useState('');
  const visibleShares = showSpecialShares ? shares : shares.filter((share) => !share.special);

  async function openMapping(share: Share) {
    setDialogError('');
    setMappingShare(share.name);
    try {
      setDriveLetters(await listNetworkDriveLetters());
      setDialogOpen(true);
    } catch (mappingError) {
      setDialogError(mappingError instanceof Error ? mappingError.message : t('app.networkDriveError'));
    }
  }
  return (
    <div>
      <div className="table-toolbar">
        <div>
          <h2>{t('app.shares')}</h2>
          <span className="table-caption">
            {loading
              ? t('app.sharesLoading')
              : t('app.sharesCount', { count: visibleShares.length })}
          </span>
        </div>
        <div className="toolbar-actions">
          <button className="secondary-button" type="button" onClick={onRefresh} disabled={loading}>
            {loading ? t('app.sharesRefreshing') : t('app.serverSettingsRefresh')}
          </button>
          <button className="primary-button" type="button" onClick={onCreateShare} disabled={loading}>
            {t('app.sharesAdd')}
          </button>
        </div>
      </div>
      {error && <p className="form-error" role="alert">{error}</p>}
      <div className="table-header shares-table" role="row">
        <span>{t('app.shareName')}</span><span>{t('app.sharePath')}</span><span>{t('app.shareComment')}</span><span>{t('app.shareReadOnly')}</span><span>{t('app.sharesActions')}</span>
      </div>
      {!error && visibleShares.length === 0 && (
        <div className="table-empty">
          <div className="empty-symbol" aria-hidden="true">—</div>
          <h3>{loading ? t('app.sharesLoading') : t('app.sharesEmpty')}</h3>
          <p>
            {loading
              ? t('app.sharesLoadingHint')
              : t('app.sharesEmptyHint')}
          </p>
        </div>
      )}
      {!error && visibleShares.length > 0 && (
        <div className="table-body" role="rowgroup">
          {visibleShares.map((share) => (
            <div className="table-row shares-table" role="row" key={share.name}>
              <span role="cell">
                <strong>{share.name}</strong>
                {share.special && <span className="badge">{t('app.shareSpecial')}</span>}
                {!share.available && <span className="badge">{t('app.shareDisabled')}</span>}
              </span>
              <span role="cell" className="monospace">{share.path || '—'}</span>
              <span role="cell">{share.comment || '—'}</span>
              <span role="cell" className="access-cell">
                <strong>{accessLabel(share, t)}</strong>
                <span className="valid-users" title={t('app.peerLabel')}>
                  {share.validUsers
                  ? t('app.shareUsers', { users: share.validUsers })
                  : share.available
                    ? t('app.shareAllUsers')
                    : t('app.shareNoAccess')}
                </span>
              </span>
              <span role="cell" className="row-actions">
                {share.special ? (
                  <span
                    className="special-note"
                    title={t('app.shareSpecialEditHint')}
                  >
                    {t('app.shareSpecialManaged')}
                  </span>
                ) : (
                  <>
                    <button className="table-action" type="button" onClick={() => void openMapping(share)}>
                      {t('app.shareAddNetworkDrive')}
                    </button>
                    <button className="table-action" type="button" onClick={() => onEdit(share)}>
                      {t('app.sharesEdit')}
                    </button>
                    <button
                      className="table-action danger"
                      type="button"
                      onClick={() => onDelete(share)}
                    >
                      {t('app.sharesDelete')}
                    </button>
                  </>
                )}
              </span>
            </div>
          ))}
        </div>
      )}
      {dialogOpen && (
        <NetworkDriveDialog
          profileID={profileID}
          shares={shares}
          driveLetters={driveLetters}
          initialShareName={mappingShare}
          onClose={() => setDialogOpen(false)}
          onMapped={() => setDialogOpen(false)}
        />
      )}
      {dialogError && <p className="form-error" role="alert">{dialogError}</p>}
    </div>
  );
}
