import { useCallback, useEffect, useId, useState, type FormEvent } from 'react';
import { useMCPRefresh } from '../hooks/useMCPBridge';
import ConfirmDialog from './ConfirmDialog';
import TablePagination, { usePagination } from './TablePagination';
import {
  addSambaGroupMember,
  createSambaGroup,
  deleteSambaGroup,
  listSambaGroups,
  listSambaUsers,
  removeSambaGroupMember,
  updateSambaGroupDescription,
  type Group,
  type SambaUser,
} from '../sshApi';
import { useLanguage } from '../i18n';
import { formatBackendError } from '../lib/backendMessages';

type Props = {
  profileID: string;
  active: boolean;
};

function errorMessage(error: unknown, t: (key: string, vars?: Record<string, string | number>) => string, fallback: string) {
  return formatBackendError(error, t, fallback);
}

function membersOf(group: Group): string[] {
  return group.members ?? [];
}

export default function GroupsSection({ profileID, active }: Props) {
  const { t } = useLanguage();
  const [groups, setGroups] = useState<Group[]>([]);
  const [users, setUsers] = useState<SambaUser[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [createOpen, setCreateOpen] = useState(false);
  const [createName, setCreateName] = useState('');
  const [createDescription, setCreateDescription] = useState('');
  const [createError, setCreateError] = useState('');
  const [managingName, setManagingName] = useState<string | null>(null);
  const [editDescription, setEditDescription] = useState('');
  const [newMember, setNewMember] = useState('');
  const [deleteName, setDeleteName] = useState<string | null>(null);
  const pagination = usePagination(groups, 10);
  const createTitleId = useId();
  const manageTitleId = useId();

  const load = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const [nextGroups, nextUsers] = await Promise.all([listSambaGroups(profileID), listSambaUsers(profileID)]);
      setGroups(nextGroups ?? []);
      setUsers(nextUsers ?? []);
    } catch (err) {
      setError(errorMessage(err, t, t('app.groupsLoadError')));
    } finally {
      setLoading(false);
    }
  }, [profileID]);

  useEffect(() => {
    if (!active) {
      setGroups([]);
      setUsers([]);
      setError('');
      return;
    }
    void load();
  }, [active, profileID, load]);

  useMCPRefresh(profileID, active, ['groups', 'users', 'all'], () => void load());

  async function run(action: () => Promise<void>) {
    setBusy(true);
    setError('');
    try {
      await action();
      await load();
    } catch (err) {
      setError(errorMessage(err, t, t('app.groupActionError')));
    } finally {
      setBusy(false);
    }
  }

  async function submitCreate(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const name = createName.trim();
    if (!name) {
      setCreateError(t('app.groupRequired'));
      return;
    }
    setBusy(true);
    setCreateError('');
    setError('');
    try {
      await createSambaGroup(profileID, name, createDescription.trim());
      setCreateOpen(false);
      setCreateName('');
      setCreateDescription('');
      await load();
    } catch (err) {
      setCreateError(errorMessage(err, t, t('app.groupCreateError')));
    } finally {
      setBusy(false);
    }
  }

  async function addMember(group: string, user: string) {
    if (!user) return;
    await run(() => addSambaGroupMember(profileID, group, user));
    setNewMember('');
  }

  async function removeMember(group: string, user: string) {
    await run(() => removeSambaGroupMember(profileID, group, user));
  }

  async function confirmDelete() {
    if (!deleteName) return;
    await run(() => deleteSambaGroup(profileID, deleteName));
    setDeleteName(null);
  }

  const managingGroup = managingName ? groups.find((group) => group.name === managingName) ?? null : null;
  const managingMembers = managingGroup ? membersOf(managingGroup) : [];
  const deleteTarget = deleteName ? groups.find((group) => group.name === deleteName) ?? null : null;

  if (!active) {
    return (
      <div className="share-panel" aria-label={t('app.groups')}>
        <div className="table-empty">
          <div className="empty-symbol" aria-hidden="true">—</div>
          <h3>{t('app.noServerSelected')}</h3>
          <p>{t('app.selectServerHint')}</p>
        </div>
      </div>
    );
  }

  return (
    <div className="share-panel" aria-label={t('app.groups')}>
      <div className="table-toolbar">
        <div>
          <h2>{t('app.groups')}</h2>
          <span className="table-caption">{loading ? t('app.groupsLoading') : t('app.groupsCount', { count: groups.length })}</span>
        </div>
        <div className="toolbar-actions">
          <button className="secondary-button" type="button" onClick={() => void load()} disabled={busy || loading}>
            {t('app.groupsRefresh')}
          </button>
          <button
            className="primary-button"
            type="button"
            onClick={() => {
              setCreateError('');
              setCreateName('');
              setCreateDescription('');
              setCreateOpen(true);
            }}
            disabled={busy}
          >
            {t('app.groupsCreate')}
          </button>
        </div>
      </div>
      {error && <p className="form-error" role="alert">{error}</p>}
      {loading && groups.length === 0 ? (
        <div className="table-empty">
          <h3>{t('app.groupsLoading')}</h3>
        </div>
      ) : groups.length === 0 ? (
        <div className="table-empty">
          <div className="empty-symbol" aria-hidden="true">—</div>
          <h3>{t('app.groupsEmpty')}</h3>
          <p>{t('app.groupsEmptyHint')}</p>
        </div>
      ) : (
        <>
          <div className="table-header groups" role="row">
            <span>{t('app.groups')}</span><span>{t('app.gid')}</span><span>{t('app.description')}</span><span>{t('app.peerUsers')}</span><span>{t('app.groupMemberCount')}</span><span>{t('app.actions')}</span>
          </div>
          <div className="table-body" role="rowgroup">
            {pagination.pageItems.map((group) => {
              const members = membersOf(group);
              return (
                <div className="table-row groups" role="row" key={group.name}>
                  <span role="cell"><strong>{group.name}</strong></span>
                  <span role="cell" className="monospace">{group.gid}</span>
                  <span role="cell">{group.description || '—'}</span>
                  <span role="cell">{members.length ? members.join(', ') : '—'}</span>
                  <span role="cell">{members.length}</span>
                  <span role="cell" className="row-actions">
                    <button
                      className="table-action"
                      type="button"
                      onClick={() => {
                        setManagingName(group.name);
                        setEditDescription(group.description ?? '');
                        setNewMember('');
                      }}
                    >
                      {t('app.groupMembersAction')}
                    </button>
                    <button className="table-action danger" type="button" onClick={() => setDeleteName(group.name)} disabled={busy}>
                      {t('app.groupDeleteAction')}
                    </button>
                  </span>
                </div>
              );
            })}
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

      {createOpen && (
        <div
          className="dialog-backdrop"
          onMouseDown={(event) => {
            if (event.target === event.currentTarget && !busy) setCreateOpen(false);
          }}
        >
          <section className="server-dialog" role="dialog" aria-modal="true" aria-labelledby={createTitleId}>
            <div className="dialog-heading">
              <div>
                <span className="section-label">{t('app.groups')}</span>
                <h2 id={createTitleId}>{t('app.groupCreateTitle')}</h2>
              </div>
              <button className="icon-button close-button" type="button" aria-label={t('app.closeDialog')} onClick={() => setCreateOpen(false)} disabled={busy}>
                ×
              </button>
            </div>
            <p className="dialog-description">
              {t('app.groupCreateDescription')}
            </p>
            <form onSubmit={submitCreate} noValidate>
              <label className="form-field">
                <span>{t('app.groupName')}</span>
                <input
                  value={createName}
                  disabled={busy}
                  autoComplete="off"
                  placeholder={t('app.exampleGroup')}
                  onChange={(event) => setCreateName(event.target.value)}
                />
              </label>
              <label className="form-field">
                <span>{t('app.groupDescriptionLabel')}</span>
                <input
                  value={createDescription}
                  disabled={busy}
                  maxLength={120}
                  autoComplete="off"
                  placeholder={t('app.groupDescriptionPlaceholder')}
                  onChange={(event) => setCreateDescription(event.target.value)}
                />
              </label>
              {(createError || error) && <p className="form-error" role="alert">{createError || error}</p>}
              <div className="dialog-actions">
                <button className="secondary-button" type="button" onClick={() => setCreateOpen(false)} disabled={busy}>
                  {t('app.cancel')}
                </button>
                <button className="primary-button" type="submit" disabled={busy}>
                  {busy ? '…' : t('app.groupCreateConfirm')}
                </button>
              </div>
            </form>
          </section>
        </div>
      )}

      {managingGroup && (
        <div
          className="dialog-backdrop"
          onMouseDown={(event) => {
            if (event.target === event.currentTarget && !busy) setManagingName(null);
          }}
        >
          <section className="server-dialog" role="dialog" aria-modal="true" aria-labelledby={manageTitleId}>
            <div className="dialog-heading">
              <div>
                <span className="section-label">{t('app.groups')}</span>
                <h2 id={manageTitleId}>{t('app.groupMembersTitle', { group: managingGroup.name })}</h2>
              </div>
              <button className="icon-button close-button" type="button" aria-label={t('app.closeDialog')} onClick={() => setManagingName(null)} disabled={busy}>
                ×
              </button>
            </div>
            <p className="dialog-description">
              {t('app.groupMembersDescription')}
            </p>
            <form
              onSubmit={(event) => {
                event.preventDefault();
                void run(() => updateSambaGroupDescription(profileID, managingGroup.name, editDescription.trim()));
              }}
              noValidate
            >
              <label className="form-field">
                <span>{t('app.groupDescriptionLabel')}</span>
                <div className="path-input-row">
                  <input
                    value={editDescription}
                    disabled={busy}
                    maxLength={120}
                    autoComplete="off"
                    placeholder={t('app.groupDescriptionPlaceholder')}
                    onChange={(event) => setEditDescription(event.target.value)}
                  />
                  <button
                    className="secondary-button"
                    type="submit"
                    disabled={busy || editDescription.trim() === (managingGroup.description ?? '').trim()}
                  >
                    {t('app.save')}
                  </button>
                </div>
              </label>
            </form>
            {managingMembers.length === 0 ? (
              <p className="table-empty">{t('app.groupMembersEmpty')}</p>
            ) : (
              <ul className="member-list">
                {managingMembers.map((member) => (
                  <li className="member-row" key={member}>
                    <span>{member}</span>
                    <button className="table-action" type="button" disabled={busy} onClick={() => void removeMember(managingGroup.name, member)}>
                      {t('app.groupRemove')}
                    </button>
                  </li>
                ))}
              </ul>
            )}
            <form
              onSubmit={(event) => {
                event.preventDefault();
                void addMember(managingGroup.name, newMember);
              }}
              noValidate
            >
              <label className="form-field">
                <span>{t('app.groupAddUser')}</span>
                <select value={newMember} disabled={busy} onChange={(event) => setNewMember(event.target.value)}>
                  <option value="">{t('app.peerSelectUser')}</option>
                  {users.filter((user) => !managingMembers.includes(user.name)).map((user) => (
                    <option key={user.name} value={user.name}>
                      {user.name}
                    </option>
                  ))}
                </select>
              </label>
              <div className="dialog-actions">
                <button className="secondary-button" type="button" onClick={() => setManagingName(null)} disabled={busy}>
                  {t('app.close')}
                </button>
                <button className="primary-button" type="submit" disabled={busy || !newMember}>
                  {t('app.groupAddConfirm')}
                </button>
              </div>
            </form>
          </section>
        </div>
      )}

      {deleteTarget && (
        <ConfirmDialog
          title={t('app.groupDeleteTitle', { group: deleteTarget.name })}
          message={t('app.groupDeleteMessage')}
          confirmLabel={t('app.groupDeleteConfirm')}
          destructive
          busy={busy}
          onCancel={() => setDeleteName(null)}
          onConfirm={() => void confirmDelete()}
        />
      )}
    </div>
  );
}
