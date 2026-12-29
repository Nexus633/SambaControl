import type { HostFacts } from '../sshApi';
import { useLanguage } from '../i18n';
import { translateBackendText } from '../lib/backendMessages';

type Props = {
  facts?: HostFacts;
  loading: boolean;
  error?: string;
  onRefresh: () => void;
  onOpenOnboarding: () => void;
  onRequestSudo?: () => void;
  preparing: boolean;
  prepareError?: string;
};

export default function HostPreflightPanel({
  facts,
  loading,
  error,
  onRefresh,
  onOpenOnboarding,
  onRequestSudo,
  preparing,
  prepareError,
}: Props) {
  const { t } = useLanguage();
  const status = facts?.ready
    ? t('app.hostPreflightReady')
    : facts?.preflightPassed
      ? t('app.hostPreflightNeedsPrepare')
      : t('app.hostPreflightIncomplete');
  const warnings = facts?.warnings ?? [];
  const binaries = facts?.binaries ?? {};
  const serviceNames = facts?.serviceNames ?? [];
  const needsSudoPassword = facts?.privilegeMode === 'sudo-password-required';
  const sudoUnavailable = facts?.privilegeMode === 'sudo-unavailable';
  const showOnboarding = !!facts && !facts.ready && !needsSudoPassword && !sudoUnavailable;

  function formatPrivilegeMode(hostFacts: HostFacts): string {
    switch (hostFacts.privilegeMode) {
      case 'root':
        return t('app.hostPreflightPrivilegeRoot');
      case 'sudo-nopasswd':
        return t('app.hostPreflightPrivilegeSudoNoPasswd');
      case 'sudo-password':
        return t('app.hostPreflightPrivilegeSudoPassword');
      case 'sudo-password-required':
        return t('app.hostPreflightPrivilegeSudoRequired');
      case 'sudo-unavailable':
        return t('app.hostPreflightPrivilegeSudoUnavailable');
      default:
        return t('app.hostPreflightUnknown');
    }
  }

  function formatAclStatus(hostFacts: HostFacts): string {
    switch (hostFacts.aclStatus) {
      case 'ok':
        return t('app.hostPreflightAclOk');
      case 'missing':
        return t('app.hostPreflightAclMissing');
      case 'unsupported':
        return t('app.hostPreflightAclUnsupported');
      default:
        return t('app.hostPreflightUnknown');
    }
  }

  function formatSELinuxStatus(hostFacts: HostFacts): string {
    switch (hostFacts.selinuxMode) {
      case 'enforcing':
        return hostFacts.binaries?.semanage && hostFacts.binaries?.restorecon
          ? t('app.hostPreflightSelinuxEnforcingManaged')
          : t('app.hostPreflightSelinuxEnforcingMissing');
      case 'permissive':
        return t('app.hostPreflightSelinuxPermissive');
      case 'disabled':
        return t('app.hostPreflightSelinuxDisabled');
      default:
        return t('app.hostPreflightSelinuxInactive');
    }
  }

  return (
    <section className="host-facts" aria-label={t('app.hostPreflight')}>
      <div className="host-facts-heading">
        <div>
          <h2>{t('app.hostPreflight')}</h2>
          <span className={`preflight-state${facts?.preflightPassed ? ' passed' : ''}`}>
            {loading ? t('app.hostPreflightRefreshing') : facts ? status : t('app.hostPreflightNotChecked')}
          </span>
        </div>
        <button className="secondary-button" type="button" disabled={loading} onClick={onRefresh}>
          {loading ? t('app.hostPreflightRefreshing') : t('app.hostPreflightRefresh')}
        </button>
      </div>
      <p className="host-facts-description">{t('app.hostPreflightHint')}</p>
      {error && <p className="form-error" role="alert">{error}</p>}
      {needsSudoPassword && onRequestSudo && (
        <div className="onboarding-banner">
          <div>
            <strong>{t('app.sudoBannerTitle')}</strong>
            <p>{t('app.sudoBannerMessage')}</p>
          </div>
          <button className="primary-button" type="button" onClick={onRequestSudo} disabled={loading || preparing}>
            {t('app.sudoEnterPassword')}
          </button>
        </div>
      )}
      {sudoUnavailable && (
        <div className="onboarding-banner is-danger" role="alert">
          <div>
            <strong>{t('app.sudoUnavailableTitle')}</strong>
            <p>{t('app.sudoUnavailableMessage')}</p>
          </div>
        </div>
      )}
      {showOnboarding && facts && (
        <div className="onboarding-banner">
          <div>
            <strong>{t('app.hostPreflightPrepare')}</strong>
            <p>{t('app.hostPreflightNotReady')}</p>
          </div>
          <button className="primary-button" type="button" onClick={onOpenOnboarding} disabled={loading || preparing}>
            {preparing ? t('app.hostPreflightRunning') : t('app.onboardingOpenButton')}
          </button>
        </div>
      )}
      {prepareError && !needsSudoPassword && !sudoUnavailable && <p className="form-error" role="alert">{prepareError}</p>}
      {!facts && !error && (
        <p className="host-probe-pending">{loading ? t('app.hostPreflightSystem') : t('app.hostPreflightConnectHint')}</p>
      )}
      {facts && (
        <>
          <div className="host-facts-grid">
            <div className="host-fact"><span>{t('app.hostPreflightOs')}</span><strong>{facts.osName} {facts.osVersion}</strong></div>
            <div className="host-fact"><span>{t('app.hostPreflightFamily')}</span><strong>{facts.osFamily} · {facts.initSystem}</strong></div>
            <div className="host-fact"><span>{t('app.hostPreflightSambaVersion')}</span><strong className="monospace">{facts.sambaVersion || t('app.hostPreflightUnknown')}</strong></div>
            <div className="host-fact"><span>{t('app.hostPreflightConfig')}</span><strong className="monospace">{facts.configPath || t('app.hostPreflightNotFound')}</strong></div>
            <div className="host-fact"><span>{t('app.hostPreflightTestparm')}</span><strong>{facts.configValid ? t('app.hostPreflightConfigValid') : t('app.hostPreflightConfigInvalid')}</strong></div>
            <div className="host-fact"><span>{t('app.hostPreflightServices')}</span><strong className="monospace">{serviceNames.join(', ') || t('app.hostPreflightUnknown')}</strong></div>
            <div className="host-fact"><span>{t('app.hostPreflightPrivilege')}</span><strong>{formatPrivilegeMode(facts)}</strong></div>
            <div className="host-fact"><span>{t('app.hostPreflightAcl')}</span><strong>{formatAclStatus(facts)}</strong></div>
            <div className="host-fact"><span>{t('app.hostPreflightSelinux')}</span><strong>{formatSELinuxStatus(facts)}</strong></div>
          </div>
          {Object.keys(binaries).length > 0 && (
            <details className="binary-paths">
              <summary>{t('app.hostPreflightCommands', { count: Object.keys(binaries).length })}</summary>
              <div className="binary-list">
                {Object.entries(binaries).map(([name, path]) => (
                  <div className="binary-row" key={name}><span>{name}</span><code>{path}</code></div>
                ))}
              </div>
            </details>
          )}
          {warnings.length > 0 && (
            <ul className="host-probe-warnings">
              {warnings.map((warning) => <li key={warning}>{translateBackendText(warning, t)}</li>)}
            </ul>
          )}
        </>
      )}
    </section>
  );
}
