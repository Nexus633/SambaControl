import { useEffect, useRef, type FormEvent } from 'react';
import { useLanguage } from '../i18n';
import type { ServerProfile } from '../models/serverProfile';

type Props = {
  profile: ServerProfile;
  keyPath: string;
  busy: boolean;
  error: string;
  onCancel: () => void;
  onSubmit: (passphrase: string) => void;
};

export default function PassphraseDialog({ profile, keyPath, busy, error, onCancel, onSubmit }: Props) {
  const { t } = useLanguage();
  const passphraseRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    passphraseRef.current?.focus();
  }, []);

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const passphrase = passphraseRef.current?.value ?? '';
    if (!passphrase) return;
    onSubmit(passphrase);
  }

  return (
    <div className="dialog-backdrop">
      <section className="server-dialog passphrase-dialog" role="dialog" aria-modal="true" aria-labelledby="passphrase-dialog-title">
        <div className="dialog-heading">
          <div>
            <span className="section-label">{t('app.sshConnection')}</span>
            <h2 id="passphrase-dialog-title">{t('app.passphraseRequired')}</h2>
          </div>
          <button className="icon-button close-button" type="button" aria-label={t('app.closeDialog')} onClick={onCancel} disabled={busy}>
            ×
          </button>
        </div>
        <p className="dialog-description">{t('app.passphraseRequiredMessage')}</p>
        <div className="connection-target monospace">{profile.username}@{profile.host}:{profile.port}</div>
        <p className="settings-hint monospace break-all">{keyPath}</p>
        <form onSubmit={submit} noValidate>
          <label className="form-field">
            <span>{t('app.passphrase')}</span>
            <input ref={passphraseRef} type="password" autoComplete="off" disabled={busy} required />
          </label>
          {error && <p className="form-error" role="alert">{error}</p>}
          <div className="dialog-actions">
            <button className="secondary-button" type="button" onClick={onCancel} disabled={busy}>
              {t('app.cancel')}
            </button>
            <button className="primary-button" type="submit" disabled={busy}>
              {busy ? t('app.connecting') : t('app.passphraseConnect')}
            </button>
          </div>
        </form>
      </section>
    </div>
  );
}