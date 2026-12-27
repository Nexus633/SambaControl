import { useEffect, useRef, type FormEvent } from 'react';
import { useLanguage } from '../i18n';
import type { ServerProfile } from '../models/serverProfile';

type Props = {
  profile: ServerProfile;
  busy: boolean;
  error: string;
  onCancel: () => void;
  onSubmit: (password: string) => void;
};

export default function SudoPasswordDialog({ profile, busy, error, onCancel, onSubmit }: Props) {
  const { t } = useLanguage();
  const passwordRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    passwordRef.current?.focus();
  }, []);

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const password = passwordRef.current?.value ?? '';
    if (!password) return;
    onSubmit(password);
  }

  return (
    <div
      className="dialog-backdrop"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget && !busy) onCancel();
      }}
    >
      <section className="server-dialog passphrase-dialog" role="dialog" aria-modal="true" aria-labelledby="sudo-dialog-title">
        <div className="dialog-heading">
          <div>
            <span className="section-label">{t('app.sudoSection')}</span>
            <h2 id="sudo-dialog-title">{t('app.sudoTitle')}</h2>
          </div>
          <button className="icon-button close-button" type="button" aria-label={t('app.closeDialog')} onClick={onCancel} disabled={busy}>
            ×
          </button>
        </div>
        <p className="dialog-description">{t('app.sudoDescription')}</p>
        <div className="connection-target monospace">{profile.username}@{profile.host}:{profile.port}</div>
        <form onSubmit={submit} noValidate>
          <label className="form-field">
            <span>{t('app.sudoPasswordLabel')}</span>
            <input ref={passwordRef} type="password" autoComplete="off" disabled={busy} required />
          </label>
          {error && <p className="form-error" role="alert">{error}</p>}
          <div className="dialog-actions">
            <button className="secondary-button" type="button" onClick={onCancel} disabled={busy}>
              {t('app.cancel')}
            </button>
            <button className="primary-button" type="submit" disabled={busy}>
              {busy ? t('app.sudoVerifying') : t('app.sudoSubmit')}
            </button>
          </div>
        </form>
      </section>
    </div>
  );
}
