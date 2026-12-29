import { useEffect, useState } from 'react';
import { allowSambaFirewall } from '../firewallApi';
import { useLanguage } from '../i18n';
import { formatBackendError } from '../lib/backendMessages';
import type { HostFacts } from '../sshApi';

type Props = {
  profileID?: string;
  facts?: HostFacts;
  disabled?: boolean;
  hideWhenAllowed?: boolean;
};

function formatBackendLabel(backend: string): string {
  return backend === 'ufw' ? 'UFW' : 'firewalld';
}

export default function FirewallNotice({
  profileID,
  facts,
  disabled = false,
  hideWhenAllowed = false,
}: Props) {
  const { t } = useLanguage();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [declinedByProfile, setDeclinedByProfile] = useState<Record<string, boolean>>({});

  const backend = facts?.firewallBackend ?? '';
  const status = facts?.firewallStatus ?? '';
  const command = facts?.firewallCommand ?? '';
  const declined = Boolean(profileID && declinedByProfile[profileID]);

  useEffect(() => {
    setError('');
  }, [profileID, status]);

  useEffect(() => {
    if (profileID && status === 'allowed') {
      setDeclinedByProfile((current) => {
        if (!current[profileID]) return current;
        const next = { ...current };
        delete next[profileID];
        return next;
      });
    }
  }, [profileID, status]);

  if (!backend || !status || status === 'inactive') {
    return null;
  }

  const backendLabel = formatBackendLabel(backend);

  async function handleAllow() {
    if (!profileID || busy) return;
    setBusy(true);
    setError('');
    try {
      await allowSambaFirewall(profileID);
    } catch (err) {
      setError(formatBackendError(err, t, t('app.firewallAllowError')));
    } finally {
      setBusy(false);
    }
  }

  function handleDecline() {
    if (!profileID) return;
    setError('');
    setDeclinedByProfile((current) => ({ ...current, [profileID]: true }));
  }

  if (status === 'allowed') {
    if (hideWhenAllowed) return null;
    return (
      <div className="firewall-strip is-allowed" role="status">
        <span>{t('app.firewallAllowedStrip', { backend: backendLabel })}</span>
      </div>
    );
  }

  if (status === 'unknown') {
    return (
      <div className="firewall-strip" role="status">
        <span>{t('app.firewallUnknownStrip', { backend: backendLabel })}</span>
      </div>
    );
  }

  if (declined) {
    return (
      <div className="firewall-strip" role="status">
        <span>{t('app.firewallDeclinedStrip', { backend: backendLabel })}</span>
        {profileID && (
          <button
            className="secondary-button firewall-strip-action"
            type="button"
            disabled={disabled || busy}
            onClick={() => void handleAllow()}
          >
            {busy ? t('app.firewallAllowing') : t('app.firewallAllowRetry')}
          </button>
        )}
      </div>
    );
  }

  return (
    <div className="firewall-banner" role="status">
      <div className="firewall-banner-body">
        <strong>{t('app.firewallBlockedTitle', { backend: backendLabel })}</strong>
        <p>{t('app.firewallBlockedMessage', { backend: backendLabel })}</p>
        {command && <code className="firewall-command">{command}</code>}
        {error && <p className="form-error" role="alert">{error}</p>}
      </div>
      {profileID && (
        <div className="firewall-banner-actions">
          <button
            className="primary-button"
            type="button"
            disabled={disabled || busy}
            onClick={() => void handleAllow()}
          >
            {busy ? t('app.firewallAllowing') : t('app.firewallAllowButton')}
          </button>
          <button
            className="secondary-button"
            type="button"
            disabled={disabled || busy}
            onClick={handleDecline}
          >
            {t('app.firewallDeclineButton')}
          </button>
        </div>
      )}
    </div>
  );
}
