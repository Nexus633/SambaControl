import type { HostFacts } from '../sshApi';
import { useLanguage } from '../i18n';

type Props = {
  facts?: HostFacts;
  loading: boolean;
  error?: string;
  onRefresh: () => void;
  onPrepare: () => void;
  preparing: boolean;
  prepareError?: string;
};

export default function HostPreflightPanel({ facts, loading, error, onRefresh, onPrepare, preparing, prepareError }: Props) {
  const { t } = useLanguage();
  const status = facts?.ready
    ? t('app.hostPreflightReady')
    : facts?.preflightPassed
      ? t('app.hostPreflightNeedsPrepare')
      : t('app.hostPreflightIncomplete');
  const warnings = facts?.warnings ?? [];
  const binaries = facts?.binaries ?? {};
  const serviceNames = facts?.serviceNames ?? [];
  const missingPackages = facts?.missingPackages ?? [];
  const missingCommands = facts?.missingCommands ?? [];
  const installCommands = facts?.installCommands ?? [];
  const serviceCommands = facts?.serviceCommands ?? [];
  const issues = facts?.issues ?? [];
  const canPrepare = !!facts && (installCommands.length > 0 || serviceCommands.length > 0);
  const showOnboarding = !!facts && !facts.ready && (canPrepare || missingPackages.length > 0 || missingCommands.length > 0 || issues.length > 0);
  const plan = facts ? [...installCommands, ...serviceCommands] : [];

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
      <p className="host-facts-description">
        {t('app.hostPreflightHint')}
      </p>
      {error && <p className="form-error" role="alert">{error}</p>}
      {showOnboarding && facts && (
        <div className="onboarding">
          <div className="onboarding-heading">
            <h3>{t('app.hostPreflightPrepare')}</h3>
            <span>{t('app.hostPreflightPrepareHint')}</span>
          </div>
          <p>
            {t('app.hostPreflightNotReady')}
          </p>
          {facts.issues.length > 0 && (
            <ul>
              {issues.map((issue) => <li key={issue}>{issue}</li>)}
            </ul>
          )}
          {missingPackages.length > 0 && <p><strong>{t('app.hostPreflightPackages')}:</strong> {missingPackages.join(', ')}</p>}
          {missingCommands.length > 0 && <p><strong>{t('app.hostPreflightCommands', { count: missingCommands.length })}:</strong> {missingCommands.join(', ')}</p>}
          {plan.length > 0 && (
            <pre className="command-plan">{plan.join('\n')}</pre>
          )}
          {!canPrepare && (
            <p>
              {t('app.hostPreflightManual')}
            </p>
          )}
          <button className="primary-button" type="button" onClick={onPrepare} disabled={loading || preparing || !canPrepare}>
            {preparing ? t('app.hostPreflightRunning') : canPrepare ? t('app.hostPreflightRun') : t('app.hostPreflightManualButton')}
          </button>
          {prepareError && <p className="form-error" role="alert">{prepareError}</p>}
        </div>
      )}
      {!facts && !error && <p className="host-probe-pending">{loading ? t('app.hostPreflightSystem') : t('app.hostPreflightConnectHint')}</p>}
      {facts && (
        <>
          <div className="host-facts-grid">
            <div className="host-fact"><span>{t('app.hostPreflightOs')}</span><strong>{facts.osName} {facts.osVersion}</strong></div>
            <div className="host-fact"><span>{t('app.hostPreflightFamily')}</span><strong>{facts.osFamily} · {facts.initSystem}</strong></div>
            <div className="host-fact"><span>{t('app.hostPreflightSambaVersion')}</span><strong className="monospace">{facts.sambaVersion || t('app.hostPreflightUnknown')}</strong></div>
            <div className="host-fact"><span>{t('app.hostPreflightConfig')}</span><strong className="monospace">{facts.configPath || t('app.hostPreflightNotFound')}</strong></div>
            <div className="host-fact"><span>{t('app.hostPreflightTestparm')}</span><strong>{facts.configValid ? t('app.hostPreflightConfigValid') : t('app.hostPreflightConfigInvalid')}</strong></div>
            <div className="host-fact"><span>{t('app.hostPreflightServices')}</span><strong className="monospace">{serviceNames.join(', ') || t('app.hostPreflightUnknown')}</strong></div>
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
              {warnings.map((warning) => <li key={warning}>{warning}</li>)}
            </ul>
          )}
        </>
      )}
    </section>
  );
}
