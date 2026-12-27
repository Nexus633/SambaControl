import { useState } from 'react';
import ConfirmDialog from './ConfirmDialog';
import SambaUserDialog from './SambaUserDialog';
import SambaUsersPanel from './SambaUsersPanel';
import { useAuditLog } from './AuditLogProvider';
import { useToast } from './Toast';
import { useLanguage } from '../i18n';
import { formatBackendError } from '../lib/backendMessages';
import type { SambaUser } from '../sshApi';

type Props = {
  active: boolean;
  users: SambaUser[];
  loading: boolean;
  error?: string;
  onRefresh: () => void;
  onCreate: (username: string, password: string) => Promise<void>;
  onChangePassword: (username: string, password: string) => Promise<void>;
  onDeleteUser: (username: string) => Promise<void>;
};

type DialogState = { mode: 'create' | 'password'; username: string } | null;

export default function SambaUsersSection({
  active,
  users,
  loading,
  error,
  onRefresh,
  onCreate,
  onChangePassword,
  onDeleteUser,
}: Props) {
  const { t } = useLanguage();
  const [dialog, setDialog] = useState<DialogState>(null);
  const [dialogError, setDialogError] = useState('');
  const [dialogBusy, setDialogBusy] = useState(false);
  const [deleting, setDeleting] = useState<string | null>(null);
  const { notify } = useToast();
  const { add: addLog } = useAuditLog();

  async function submit(username: string, password: string) {
    if (!dialog || dialogBusy) return;
    setDialogBusy(true);
    setDialogError('');
    try {
      if (dialog.mode === 'create') {
        await onCreate(username, password);
        notify(t('app.userCreated', { username }));
        addLog('success', 'log.userCreated', undefined, { username });
      } else {
        await onChangePassword(dialog.username, password);
        notify(t('app.userPasswordChanged'));
        addLog('success', 'log.userPasswordChanged');
      }
      setDialog(null);
    } catch (error) {
      setDialogError(formatBackendError(error, t, t('app.actionFailed')));
    } finally {
      setDialogBusy(false);
    }
  }

  async function confirmDelete() {
    if (!deleting) return;
    try {
      await onDeleteUser(deleting);
      notify(t('app.userDeleted'));
      addLog('success', 'log.userDeleted');
      setDeleting(null);
    } catch (error) {
      const message = formatBackendError(error, t, t('app.userDeleteError'));
      notify(message, 'error');
      addLog('error', 'log.userDeleteFailed', message);
    }
  }

  return (
    <section aria-label={t('app.usersTitle')}>
      {!active ? (
        <div className="table-empty">
          <div className="empty-symbol" aria-hidden="true">—</div>
          <h3>{t('app.noServerSelected')}</h3>
          <p>{t('app.selectServerHint')}</p>
        </div>
      ) : (
        <>
          <SambaUsersPanel
            users={users}
            loading={loading}
            error={error}
            busy={dialogBusy}
            onRefresh={onRefresh}
            onCreate={() => {
              setDialogError('');
              setDialog({ mode: 'create', username: '' });
            }}
            onChangePassword={(username) => {
              setDialogError('');
              setDialog({ mode: 'password', username });
            }}
            onDelete={(username) => {
              setDeleting(username);
            }}
          />
          {dialog && (
            <SambaUserDialog
              mode={dialog.mode}
              username={dialog.username}
              busy={dialogBusy}
              error={dialogError}
              onCancel={() => {
                if (!dialogBusy) setDialog(null);
              }}
              onSubmit={(username, password) => void submit(username, password)}
            />
          )}
          {deleting && (
            <ConfirmDialog
              title={t('app.userDeleteTitle')}
              message={t('app.userDeleteMessage', { username: deleting })}
              confirmLabel={t('app.userDeleteConfirm')}
              destructive
              busy={false}
              onCancel={() => setDeleting(null)}
              onConfirm={() => void confirmDelete()}
            />
          )}
        </>
      )}
    </section>
  );
}
