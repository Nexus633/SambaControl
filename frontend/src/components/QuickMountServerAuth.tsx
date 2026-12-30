import { useState } from 'react';
import { useLanguage } from '../i18n';
import { showMainWindow } from '../trayApi';

export type AuthPromptKind = 'password' | 'passphrase' | 'sudo' | 'trust' | null;

type Props = {
  kind: Exclude<AuthPromptKind, null>;
  hostKeyChanged?: boolean;
  busy: boolean;
  error: string;
  onSubmitSecret: (secret: string) => void;
  onManualShare: () => void;
};

export default function QuickMountServerAuth({
  kind,
  hostKeyChanged,
  busy,
  error,
  onSubmitSecret,
  onManualShare,
}: Props) {
  const { t } = useLanguage();
  const [secret, setSecret] = useState('');

  if (kind === 'trust') {
    return (
      <div className="quick-mount-auth-box" role="region">
        <p>{hostKeyChanged ? t('app.hostKeyChanged') : t('app.quickMountHostKeyNotice')}</p>
        <div className="quick-mount-auth-actions">
          <button
            className="secondary-button"
            type="button"
            onClick={() => void showMainWindow()}
            disabled={busy}
          >
            {t('app.quickMountOpenMainApp')}
          </button>
          <button
            className="secondary-button"
            type="button"
            onClick={onManualShare}
            disabled={busy}
          >
            {t('app.quickMountManualShare')}
          </button>
        </div>
      </div>
    );
  }

  const label =
    kind === 'passphrase'
      ? t('app.passphrase')
      : kind === 'sudo'
        ? t('app.sudoPassword')
        : t('app.sshPassword');
  const promptText =
    kind === 'passphrase'
      ? t('app.quickMountPassphrasePrompt')
      : kind === 'sudo'
        ? t('app.quickMountSudoPrompt')
        : t('app.quickMountConnectPrompt');

  return (
    <div className="quick-mount-auth-box" role="region">
      <p>{promptText}</p>
      <label className="form-field">
        <span>{label}</span>
        <input
          type="password"
          value={secret}
          autoFocus
          autoComplete="current-password"
          disabled={busy}
          onChange={(event) => setSecret(event.target.value)}
          onKeyDown={(event) => {
            if (event.key === 'Enter' && secret) {
              event.preventDefault();
              onSubmitSecret(secret);
            }
          }}
        />
      </label>
      {error && <p className="form-error" role="alert">{error}</p>}
      <div className="quick-mount-auth-actions">
        <button
          className="secondary-button"
          type="button"
          disabled={busy || !secret}
          onClick={() => onSubmitSecret(secret)}
        >
          {busy ? t('app.connecting') : t('app.quickMountConnectButton')}
        </button>
        <button
          className="secondary-button"
          type="button"
          disabled={busy}
          onClick={onManualShare}
        >
          {t('app.quickMountManualShare')}
        </button>
      </div>
    </div>
  );
}
