import { useCallback, useEffect, useState } from 'react';
import { useMCPRefresh } from '../hooks/useMCPBridge';
import SambaUsersSection from './SambaUsersSection';
import {
  changeSambaUserPassword,
  createSambaUser,
  deleteSambaUser,
  listSambaUsers,
  updateSambaUserDescription,
  type SambaUser,
} from '../sshApi';
import { useLanguage } from '../i18n';

type Props = {
  profileID: string;
  active: boolean;
};

export default function SambaUsersManager({ profileID, active }: Props) {
  const { t } = useLanguage();
  const [users, setUsers] = useState<SambaUser[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  const runList = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      setUsers(await listSambaUsers(profileID));
    } catch (err) {
      setError(err instanceof Error ? err.message : t('app.usersLoadError'));
    } finally {
      setLoading(false);
    }
  }, [profileID]);

  useEffect(() => {
    if (!active) {
      setUsers([]);
      setError('');
      setLoading(false);
      return;
    }
    void runList();
  }, [active, profileID, runList]);

  useMCPRefresh(profileID, active, ['users', 'all'], () => void runList());

  async function create(username: string, password: string, description: string) {
    await createSambaUser(profileID, username, password, description);
    await runList();
  }

  async function change(username: string, password: string) {
    await changeSambaUserPassword(profileID, username, password);
    await runList();
  }

  async function updateDescription(username: string, description: string) {
    await updateSambaUserDescription(profileID, username, description);
    await runList();
  }

  async function remove(username: string) {
    await deleteSambaUser(profileID, username);
    await runList();
  }

  return (
    <SambaUsersSection
      active={active}
      users={users}
      loading={loading}
      error={error || undefined}
      onRefresh={() => void runList()}
      onCreate={(username, password, description) => create(username, password, description)}
      onChangePassword={(username, password) => change(username, password)}
      onUpdateDescription={(username, description) => updateDescription(username, description)}
      onDeleteUser={(username) => remove(username)}
    />
  );
}
