import { useCallback, useEffect, useState } from 'react';
import { getSSHAgentStatus, type SSHAgentStatus } from '../sshAgentApi';
import { useLanguage } from '../i18n';

export default function SSHAgentStatusBanner() {
  const { t } = useLanguage();
  const [status, setStatus] = useState<SSHAgentStatus | null>(null);
  const [checking, setChecking] = useState(true);

  const load = useCallback(() => {
    setChecking(true);
    getSSHAgentStatus()
      .then(setStatus)
      .catch(() => setStatus({ available: false, keyCount: 0, keys: [] }))
      .finally(() => setChecking(false));
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  if (checking) {
    return <div className="settings-hint">{t('app.sshAgentChecking')}</div>;
  }

  const source =
    status?.source === 'openssh'
      ? t('app.sshAgentSourceOpenSSH')
      : status?.source === 'pageant'
        ? t('app.sshAgentSourcePageant')
        : t('app.sshAgentSourceGeneric');

  const message = !status || !status.available
    ? t('app.sshAgentUnavailable')
    : status.keyCount > 0
      ? t('app.sshAgentAvailable', { source, count: status.keyCount })
      : t('app.sshAgentNoKeys', { source });

  return (
    <div className="ssh-agent-status" role="status" aria-live="polite">
      <span>{message}</span>
      <button className="secondary-button" type="button" onClick={load}>
        {t('app.sshAgentRefresh')}
      </button>
    </div>
  );
}