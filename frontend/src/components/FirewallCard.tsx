import { useEffect, useState } from 'react';
import { allowSambaFirewall, removeSambaFirewall } from '../firewallApi';
import { useLanguage } from '../i18n';
import { formatBackendError } from '../lib/backendMessages';
import type { HostFacts } from '../sshApi';

type Props = {
  profileID: string;
  facts?: HostFacts;
  disabled?: boolean;
};

function formatBackendLabel(backend: string): string {
  return backend === 'ufw' ? 'UFW' : 'firewalld';
}

export default function FirewallCard({ profileID, facts, disabled = false }: Props) {
  const { t } = useLanguage();
  const [busy, setBusy] = useState<'allow' | 'remove' | null>(null);
  const [error, setError] = useState('');

  const backend = facts?.firewallBackend ?? '';
  const status = facts?.firewallStatus ?? '';
  const command = facts?.firewallCommand ?? '';

  useEffect(() => {
    setError('');
  }, [profileID, status]);

  const hasActiveFirewall = Boolean(backend && status && status !== 'inactive');
  const backendLabel = backend ? formatBackendLabel(backend) : '';

  async function handleAllow() {
    if (busy) return;
    setBusy('allow');
    setError('');
    try {
      await allowSambaFirewall(profileID);
    } catch (err) {
      setError(formatBackendError(err, t, t('app.firewallAllowError')));
    } finally {
      setBusy(null);
    }
  }

  async function handleRemove() {
    if (busy) return;
    setBusy('remove');
    setError('');
    try {
      await removeSambaFirewall(profileID);
    } catch (err) {
      setError(formatBackendError(err, t, t('app.firewallRemoveError')));
    } finally {
      setBusy(null);
    }
  }

  const badgeClass =
    status === 'allowed'
      ? 'firewall-pill is-active'
      : status === 'blocked'
        ? 'firewall-pill is-warning'
        : 'firewall-pill is-muted';

  const badgeText =
    status === 'allowed'
      ? t('app.firewallBadgeActive')
      : status === 'blocked'
        ? t('app.firewallBadgeBlocked')
        : t('app.firewallBadgeInactive');

  return (
    <section className="host-facts firewall-card" aria-label={t('app.firewallTitle')}>
      <div className="host-facts-heading firewall-card-head">
        <div className="firewall-card-title-row">
          <h2>
            {backendLabel
              ? t('app.firewallTitleWithBackend', { backend: backendLabel })
              : t('app.firewallTitle')}
          </h2>
          <span className={badgeClass}>{badgeText}</span>
        </div>
      </div>
      <div className="firewall-card-body">
        <div className="firewall-card-info">
          {!hasActiveFirewall && <p className="firewall-rule-hint">{t('app.firewallInactiveSummary')}</p>}
          {status === 'allowed' && (
            <>
              <strong>{t('app.firewallAllowedSummary')}</strong>
              <p className="firewall-rule-hint">
                {backend === 'ufw' ? t('app.firewallRuleHintUfw') : t('app.firewallRuleHintFirewalld')}
              </p>
            </>
          )}
          {status === 'blocked' && (
            <>
              <strong>{t('app.firewallBlockedSummary')}</strong>
              <p className="firewall-rule-hint">{t('app.firewallBlockedMessage', { backend: backendLabel })}</p>
              {command && <code className="firewall-command">{command}</code>}
            </>
          )}
          {status === 'unknown' && (
            <p className="firewall-rule-hint">{t('app.firewallUnknownStrip', { backend: backendLabel })}</p>
          )}
          {error && <p className="form-error" role="alert">{error}</p>}
        </div>
        {hasActiveFirewall && status === 'allowed' && (
          <div className="firewall-banner-actions">
            <button
              className="secondary-button"
              type="button"
              disabled={disabled || busy !== null}
              onClick={() => void handleRemove()}
            >
              {busy === 'remove' ? t('app.firewallRemoving') : t('app.firewallRemoveButton')}
            </button>
          </div>
        )}
        {hasActiveFirewall && status === 'blocked' && (
          <div className="firewall-banner-actions">
            <button
              className="primary-button"
              type="button"
              disabled={disabled || busy !== null}
              onClick={() => void handleAllow()}
            >
              {busy === 'allow' ? t('app.firewallAllowing') : t('app.firewallAllowButton')}
            </button>
          </div>
        )}
      </div>
    </section>
  );
}
