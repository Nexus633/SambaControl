import { useId } from 'react';
import { useLanguage } from '../i18n';
import { translateBackendText } from '../lib/backendMessages';
import type { ServerProfile } from '../models/serverProfile';
import type { HostFacts } from '../sshApi';
import FirewallNotice from './FirewallNotice';
import {
  PREPARE_STEP_IDS,
  type PrepareStepID,
  type PrepareStepsMap,
  type PrepareStepStatus,
} from '../usePrepareServer';

type Props = {
  profile: ServerProfile;
  facts?: HostFacts;
  steps?: PrepareStepsMap;
  preparing: boolean;
  prepareError?: string;
  onRunPrepare: () => void;
  onClose: () => void;
};

const STEP_LABEL_KEY: Record<PrepareStepID, string> = {
  probe: 'app.onboardingStepProbe',
  packages: 'app.onboardingStepPackages',
  services: 'app.onboardingStepServices',
  config: 'app.onboardingStepConfig',
  verify: 'app.onboardingStepVerify',
};

const STATUS_LABEL_KEY: Record<PrepareStepStatus, string> = {
  pending: 'app.onboardingStatusPending',
  running: 'app.onboardingStatusRunning',
  done: 'app.onboardingStatusDone',
  skipped: 'app.onboardingStatusSkipped',
  error: 'app.onboardingStatusError',
};

function stepMarker(status: PrepareStepStatus): string {
  switch (status) {
    case 'done':
      return '✓';
    case 'running':
      return '●';
    case 'error':
      return '!';
    case 'skipped':
      return '–';
    default:
      return '○';
  }
}

export default function ServerOnboardingDialog({
  profile,
  facts,
  steps,
  preparing,
  prepareError,
  onRunPrepare,
  onClose,
}: Props) {
  const { t } = useLanguage();
  const titleId = useId();
  const missingPackages = facts?.missingPackages ?? [];
  const missingCommands = facts?.missingCommands ?? [];
  const installCommands = facts?.installCommands ?? [];
  const serviceCommands = facts?.serviceCommands ?? [];
  const issues = facts?.issues ?? [];
  const needsConfigSetup = facts?.configPrepared === false && missingPackages.length === 0 && missingCommands.length === 0;
  const canPrepare = !!facts && (installCommands.length > 0 || serviceCommands.length > 0 || needsConfigSetup);
  const configPlan = facts?.configPrepared === false
    ? ['mkdir -p /etc/samba/smb.d /etc/samba/backups', 'smb.conf -> include 00-global.conf & managed-includes.conf']
    : [];
  const plan = facts ? [...installCommands, ...serviceCommands, ...configPlan] : [];
  const isReady = Boolean(facts?.ready);

  function defaultDetailFor(stepID: PrepareStepID): string | undefined {
    if (stepID === 'packages' && missingPackages.length > 0) {
      return missingPackages.join(', ');
    }
    if (stepID === 'services' && serviceCommands.length > 0) {
      return serviceCommands.join(' && ');
    }
    if (stepID === 'config' && facts?.configPrepared === false) {
      return '/etc/samba/smb.d, /etc/samba/backups';
    }
    return undefined;
  }

  function formatStepDetail(state: { detail?: string; detailKey?: string }, stepID: PrepareStepID): string | undefined {
    if (state.detailKey === 'services-already-active') {
      return t('app.onboardingDetailServicesAlreadyActive', { services: state.detail ?? '' });
    }
    if (state.detailKey === 'services-no-systemd') {
      return t('app.onboardingDetailServicesManual');
    }
    if (state.detailKey === 'packages-already-installed') {
      return t('app.onboardingDetailPackagesAlreadyInstalled');
    }
    return state.detail || defaultDetailFor(stepID);
  }

  return (
    <div
      className="dialog-backdrop"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget && !preparing) onClose();
      }}
    >
      <section className="server-dialog onboarding-dialog" role="dialog" aria-modal="true" aria-labelledby={titleId}>
        <div className="dialog-heading">
          <div>
            <span className="section-label">{t('app.onboardingSection')}</span>
            <h2 id={titleId}>{t('app.onboardingTitle', { name: profile.name })}</h2>
          </div>
          <button
            className="icon-button close-button"
            type="button"
            aria-label={t('app.closeDialog')}
            disabled={preparing}
            onClick={onClose}
          >
            ×
          </button>
        </div>
        <p className="dialog-description">{t('app.onboardingIntro')}</p>
        <div className="connection-target monospace">
          {profile.username}@{profile.host}:{profile.port}
          {facts?.osName ? ` · ${facts.osName} ${facts.osVersion}` : ''}
        </div>

        <ol className="onboarding-steps">
          {PREPARE_STEP_IDS.map((stepID, index) => {
            const state = steps?.[stepID] ?? { status: 'pending' as const };
            const detail = formatStepDetail(state, stepID);
            return (
              <li key={stepID} className={`onboarding-step is-${state.status}`}>
                <span className={`step-indicator is-${state.status}`} aria-hidden="true">
                  {stepMarker(state.status)}
                </span>
                <div className="step-content">
                  <div className="step-header">
                    <strong>{index + 1}. {t(STEP_LABEL_KEY[stepID])}</strong>
                    <span className="step-status">{t(STATUS_LABEL_KEY[state.status])}</span>
                  </div>
                  {detail && <div className={state.detailKey ? 'step-detail' : 'step-detail monospace'}>{detail}</div>}
                </div>
              </li>
            );
          })}
        </ol>

        {!isReady && (issues.length > 0 || plan.length > 0) && (
          <details className="onboarding-plan" open={!preparing}>
            <summary>{t('app.onboardingPlanSummary')}</summary>
            {issues.length > 0 && (
              <ul>
                {issues.map((issue) => <li key={issue}>{translateBackendText(issue, t)}</li>)}
              </ul>
            )}
            {plan.length > 0 && <pre className="command-plan">{plan.join('\n')}</pre>}
          </details>
        )}

        {!isReady && !canPrepare && (
          <p className="dialog-description">{t('app.hostPreflightManual')}</p>
        )}
        {prepareError && <p className="form-error" role="alert">{prepareError}</p>}
        {isReady && (
          <div className="onboarding-success" role="status">
            {t('app.onboardingSuccess')}
          </div>
        )}
        <FirewallNotice profileID={profile.id} facts={facts} disabled={preparing} hideWhenAllowed />

        <div className="dialog-actions">
          {isReady ? (
            <button className="primary-button" type="button" onClick={onClose}>
              {t('app.onboardingFinish')}
            </button>
          ) : (
            <>
              <button className="secondary-button" type="button" disabled={preparing} onClick={onClose}>
                {t('app.cancel')}
              </button>
              <button
                className="primary-button"
                type="button"
                disabled={preparing || !canPrepare}
                onClick={onRunPrepare}
              >
                {preparing
                  ? t('app.hostPreflightRunning')
                  : !canPrepare
                    ? t('app.hostPreflightManualButton')
                    : prepareError
                      ? t('app.onboardingRetry')
                      : t('app.hostPreflightRun')}
              </button>
            </>
          )}
        </div>
      </section>
    </div>
  );
}
