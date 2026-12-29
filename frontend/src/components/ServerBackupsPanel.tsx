import { useCallback, useEffect, useMemo, useState } from 'react';
import { useLanguage } from '../i18n';
import { formatBackendError } from '../lib/backendMessages';
import { detectChangedShares, groupBackupEntries, type BackupSnapshotGroup } from '../lib/backupGroups';
import type { SambaBackupEntry, SambaBackupPreview } from '../models/sambaApi';
import {
  deleteSambaBackups,
  listSambaBackups,
  previewSambaBackup,
  restoreSambaBackupSnapshot,
} from '../sambaBackupsApi';
import BackupDiffDialog from './BackupDiffDialog';
import ConfirmDialog from './ConfirmDialog';
import TablePagination, { usePagination } from './TablePagination';
import { useToast } from './Toast';

type Props = {
  profileID: string;
  retentionDays: number;
  loading?: boolean;
  onRetentionChange: (days: number) => void;
  onRestored: (entry: SambaBackupEntry) => void;
};

type KindFilter = 'all' | 'global' | 'share' | 'main' | 'manifest';

function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  return `${(bytes / 1024).toFixed(1)} KB`;
}

export default function ServerBackupsPanel({
  profileID,
  retentionDays,
  loading = false,
  onRetentionChange,
  onRestored,
}: Props) {
  const { language, t } = useLanguage();
  const { notify } = useToast();
  const [backups, setBackups] = useState<SambaBackupEntry[]>([]);
  const [listLoading, setListLoading] = useState(true);
  const [error, setError] = useState('');
  const [kindFilter, setKindFilter] = useState<KindFilter>('all');
  const [previewGroup, setPreviewGroup] = useState<{ group: BackupSnapshotGroup; previews: SambaBackupPreview[] } | null>(null);
  const [previewBusy, setPreviewBusy] = useState(false);
  const [restorePrompt, setRestorePrompt] = useState<{ group: BackupSnapshotGroup; warning?: string } | null>(null);
  const [restoring, setRestoring] = useState(false);
  const [restoreError, setRestoreError] = useState('');
  const [deleteGroup, setDeleteGroup] = useState<BackupSnapshotGroup | null>(null);
  const [deleting, setDeleting] = useState(false);
  const [deleteError, setDeleteError] = useState('');

  const refreshBackups = useCallback(async () => {
    setListLoading(true);
    setError('');
    try {
      setBackups(await listSambaBackups(profileID));
    } catch (loadError) {
      setError(formatBackendError(loadError, t, t('app.serverSettingsBackupLoadError')));
    } finally {
      setListLoading(false);
    }
  }, [profileID, t]);

  useEffect(() => {
    void refreshBackups();
  }, [refreshBackups]);

  const groups = useMemo(() => groupBackupEntries(backups), [backups]);
  const visibleGroups = useMemo(
    () => (kindFilter === 'all' ? groups : groups.filter((group) => group.kinds.includes(kindFilter))),
    [groups, kindFilter],
  );
  const pagination = usePagination(visibleGroups, 10);

  function kindLabel(kind: string): string {
    switch (kind) {
      case 'global':
        return t('app.serverSettingsBackupKindGlobal');
      case 'share':
        return t('app.serverSettingsBackupKindShare');
      case 'main':
        return t('app.serverSettingsBackupKindMain');
      case 'manifest':
        return t('app.serverSettingsBackupKindManifest');
      default:
        return kind;
    }
  }

  function snapshotTitle(group: BackupSnapshotGroup): string {
    if (group.primaryKind === 'share') {
      const names = group.entries
        .filter((entry) => entry.kind === 'share')
        .map((entry) => entry.targetName.replace(/\.conf$/i, ''));
      if (names.length === 1) {
        return t('app.serverSettingsBackupTitleShare', { name: names[0] });
      }
      if (names.length > 1) {
        return t('app.serverSettingsBackupTitleShares', { names: names.join(', ') });
      }
    }
    switch (group.primaryKind) {
      case 'global':
        return t('app.serverSettingsBackupTitleGlobal');
      case 'main':
        return t('app.serverSettingsBackupTitleMain');
      case 'manifest':
        return t('app.serverSettingsBackupTitleManifest');
      default:
        return group.targetLabel;
    }
  }

  async function handlePreview(group: BackupSnapshotGroup) {
    if (previewBusy || restoring || deleting) return;
    setPreviewBusy(true);
    setError('');
    try {
      const previews = await Promise.all(
        group.entries.map((entry) => previewSambaBackup(profileID, entry.fileName)),
      );
      setPreviewGroup({ group, previews });
    } catch (previewErr) {
      setError(formatBackendError(previewErr, t, t('app.serverSettingsBackupPreviewError')));
    } finally {
      setPreviewBusy(false);
    }
  }

  async function requestRestore(group: BackupSnapshotGroup, existingPreviews?: SambaBackupPreview[]) {
    if (previewBusy || restoring || deleting) return;
    setRestoreError('');
    let previews = existingPreviews;
    if (!previews && (group.kinds.includes('share') || group.kinds.includes('manifest'))) {
      setPreviewBusy(true);
      try {
        previews = await Promise.all(
          group.entries.map((entry) => previewSambaBackup(profileID, entry.fileName)),
        );
      } catch {
        previews = undefined;
      } finally {
        setPreviewBusy(false);
      }
    }
    const changedShares = detectChangedShares(group.entries, previews);
    let warning: string | undefined;
    if (changedShares.length > 0) {
      warning = t('app.serverSettingsBackupShareWarningNamed', { shares: changedShares.join(', ') });
    } else if (group.kinds.includes('share') || group.kinds.includes('manifest')) {
      warning = t('app.serverSettingsBackupShareWarningGeneric');
    }
    setRestorePrompt({ group, warning });
  }

  async function confirmRestore() {
    if (!restorePrompt || restoring) return;
    const targetGroup = restorePrompt.group;
    setRestoring(true);
    setRestoreError('');
    try {
      const restored = await restoreSambaBackupSnapshot(
        profileID,
        targetGroup.entries.map((entry) => entry.fileName),
      );
      setRestorePrompt(null);
      setPreviewGroup(null);
      notify(t('app.serverSettingsBackupRestored', { target: snapshotTitle(targetGroup) }));
      for (const entry of restored) {
        onRestored(entry);
      }
      await refreshBackups();
    } catch (restoreErr) {
      const msg = formatBackendError(restoreErr, t, t('app.serverSettingsBackupRestoreError'));
      setRestoreError(msg);
      notify(msg, 'error');
    } finally {
      setRestoring(false);
    }
  }

  async function confirmDelete() {
    if (!deleteGroup || deleting) return;
    setDeleting(true);
    setDeleteError('');
    try {
      await deleteSambaBackups(
        profileID,
        deleteGroup.entries.map((entry) => entry.fileName),
      );
      const label = deleteGroup.targetLabel;
      setDeleteGroup(null);
      notify(t('app.serverSettingsBackupDeleted', { target: label }));
      await refreshBackups();
    } catch (deleteErr) {
      const msg = formatBackendError(deleteErr, t, t('app.serverSettingsBackupDeleteError'));
      setDeleteError(msg);
      notify(msg, 'error');
    } finally {
      setDeleting(false);
    }
  }

  const busyAction = previewBusy || restoring || deleting;

  return (
    <div className="settings-stack">
      <div className="settings-card">
        <div className="settings-card-heading">
          <div>
            <h2>{t('app.serverSettingsBackups')}</h2>
            <p>{t('app.serverSettingsBackupsHint')}</p>
          </div>
          <span className="settings-badge">/etc/samba/backups</span>
        </div>
        <div className="settings-toolbar">
          <label className="settings-field">
            <span>{t('app.serverSettingsBackupRetention')}</span>
            <select
              value={retentionDays}
              disabled={loading}
              onChange={(event) => onRetentionChange(Number(event.target.value))}
            >
              {[7, 14, 30, 60, 90, 180, 365].map((days) => (
                <option key={days} value={days}>{days} {t('app.days')}</option>
              ))}
            </select>
          </label>
          <span className="settings-hint">
            {t('app.serverSettingsBackupRetentionHint', { days: retentionDays })}
          </span>
        </div>
      </div>

      <div className="settings-card">
        <div className="settings-card-heading">
          <div>
            <h2>{t('app.serverSettingsBackupHistory')}</h2>
            <p>{t('app.serverSettingsBackupHistoryHint')}</p>
          </div>
          <span className="settings-count">{visibleGroups.length}</span>
        </div>
        <div className="settings-toolbar">
          <label className="settings-field">
            <span>{t('app.serverSettingsBackupFilter')}</span>
            <select
              value={kindFilter}
              disabled={listLoading}
              onChange={(event) => setKindFilter(event.target.value as KindFilter)}
            >
              <option value="all">{t('app.serverSettingsBackupKindAll')}</option>
              <option value="global">{t('app.serverSettingsBackupKindGlobal')}</option>
              <option value="share">{t('app.serverSettingsBackupKindShare')}</option>
              <option value="main">{t('app.serverSettingsBackupKindMain')}</option>
              <option value="manifest">{t('app.serverSettingsBackupKindManifest')}</option>
            </select>
          </label>
          <button
            className="secondary-button"
            type="button"
            disabled={listLoading || busyAction}
            onClick={() => void refreshBackups()}
          >
            {t('app.serverSettingsRefresh')}
          </button>
        </div>
        {error && <p className="form-error" role="alert">{error}</p>}
        {listLoading ? (
          <div className="table-empty"><h3>{t('app.loading')}</h3></div>
        ) : visibleGroups.length === 0 ? (
          <div className="table-empty">
            <div className="empty-symbol" aria-hidden="true">—</div>
            <h3>{t('app.serverSettingsBackupEmpty')}</h3>
          </div>
        ) : (
          <>
            <div className="table-header backup-table" role="row">
              <span>{t('app.serverSettingsBackupTarget')}</span>
              <span>{t('app.serverSettingsBackupKind')}</span>
              <span>{t('app.serverSettingsBackupDate')}</span>
              <span>{t('app.serverSettingsBackupSize')}</span>
              <span>{t('app.sharesActions')}</span>
            </div>
            <div className="table-body" role="rowgroup">
              {pagination.pageItems.map((group) => (
                <div className="table-row backup-table" role="row" key={group.id}>
                  <span role="cell">
                    <div className="backup-title-row">
                      <strong>{snapshotTitle(group)}</strong>
                      {group.entries.length > 1 && (
                        <span className="badge">
                          {t('app.serverSettingsBackupFilesCount', { count: group.entries.length })}
                        </span>
                      )}
                    </div>
                    <div
                      className="backup-files-meta"
                      title={group.entries.map((entry) => entry.fileName).join(', ')}
                    >
                      {group.entries.map((entry) => entry.targetName).join(' · ')}
                    </div>
                  </span>
                  <span role="cell"><span className="badge">{kindLabel(group.primaryKind)}</span></span>
                  <span role="cell">
                    {group.timestamp
                      ? new Date(group.timestamp).toLocaleString(language === 'de' ? 'de-DE' : 'en-US')
                      : '—'}
                  </span>
                  <span role="cell">{formatBytes(group.totalSizeBytes)}</span>
                  <span role="cell" className="row-actions">
                    <button
                      className="table-action"
                      type="button"
                      disabled={busyAction}
                      onClick={() => void handlePreview(group)}
                    >
                      {t('app.serverSettingsBackupCompare')}
                    </button>
                    <button
                      className="table-action"
                      type="button"
                      disabled={busyAction}
                      onClick={() => void requestRestore(group)}
                    >
                      {t('app.serverSettingsBackupRestore')}
                    </button>
                    <button
                      className="table-action danger"
                      type="button"
                      disabled={busyAction}
                      onClick={() => {
                        setDeleteError('');
                        setDeleteGroup(group);
                      }}
                    >
                      {t('app.serverSettingsBackupDelete')}
                    </button>
                  </span>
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

      {previewGroup && (
        <BackupDiffDialog
          previews={previewGroup.previews}
          title={snapshotTitle(previewGroup.group)}
          busy={restoring}
          onClose={() => setPreviewGroup(null)}
          onRestore={() => void requestRestore(previewGroup.group, previewGroup.previews)}
        />
      )}
      {restorePrompt && (
        <ConfirmDialog
          title={t('app.serverSettingsBackupRestoreTitle')}
          message={t('app.serverSettingsBackupRestoreConfirm', {
            file: snapshotTitle(restorePrompt.group),
            target: restorePrompt.group.entries.map((entry) => entry.targetPath).join(', '),
          })}
          warning={restorePrompt.warning}
          confirmLabel={t('app.serverSettingsBackupRestore')}
          destructive={Boolean(restorePrompt.warning)}
          busy={restoring}
          error={restoreError}
          onCancel={() => setRestorePrompt(null)}
          onConfirm={() => void confirmRestore()}
        />
      )}
      {deleteGroup && (
        <ConfirmDialog
          title={t('app.serverSettingsBackupDeleteTitle')}
          message={t('app.serverSettingsBackupDeleteConfirm', {
            file: deleteGroup.entries.map((entry) => entry.fileName).join(', '),
          })}
          confirmLabel={t('app.serverSettingsBackupDelete')}
          destructive={true}
          busy={deleting}
          error={deleteError}
          onCancel={() => setDeleteGroup(null)}
          onConfirm={() => void confirmDelete()}
        />
      )}
    </div>
  );
}
