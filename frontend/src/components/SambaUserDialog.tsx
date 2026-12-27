import { useId, useState, type FormEvent } from 'react';
import { useLanguage } from '../i18n';

type Props = {
  mode: 'create' | 'password';
  username: string;
  initialDescription?: string;
  busy: boolean;
  error?: string;
  onCancel: () => void;
  onSubmit: (username: string, password: string, description: string) => void;
};

const usernamePattern = /^[A-Za-z0-9._-]{1,32}$/;

export default function SambaUserDialog({
  mode,
  username,
  initialDescription = '',
  busy,
  error,
  onCancel,
  onSubmit,
}: Props) {
  const { t } = useLanguage();
  const isCreate = mode === 'create';
  const titleId = useId();
  const [value, setValue] = useState(username);
  const [description, setDescription] = useState(initialDescription);
  const [password, setPassword] = useState('');
  const [confirm, setConfirm] = useState('');
  const [localError, setLocalError] = useState('');

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const trimmed = value.trim();
    const trimmedDescription = description.trim();
    if (isCreate && !usernamePattern.test(trimmed)) {
      setLocalError(t('app.userInvalid'));
      return;
    }
    if (trimmedDescription.includes(':')) {
      setLocalError(t('app.descriptionNoColon'));
      return;
    }
    const descriptionChanged = !isCreate && trimmedDescription !== initialDescription.trim();
    if (!isCreate && !password && !confirm && descriptionChanged) {
      setLocalError('');
      onSubmit(username, '', trimmedDescription);
      return;
    }
    if (!password) {
      setLocalError(t('app.passwordRequired'));
      return;
    }
    if (password.length > 128) {
      setLocalError(t('app.passwordTooLong'));
      return;
    }
    if (password !== confirm) {
      setLocalError(t('app.passwordMismatch'));
      return;
    }
    setLocalError('');
    onSubmit(isCreate ? trimmed : username, password, trimmedDescription);
  }

  return (
    <div
      className="dialog-backdrop"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget && !busy) onCancel();
      }}
    >
      <section className="server-dialog user-dialog" role="dialog" aria-modal="true" aria-labelledby={titleId}>
        <div className="dialog-heading">
          <div>
            <span className="section-label">{t('app.usersTitle')}</span>
            <h2 id={titleId}>{isCreate ? t('app.userCreateTitle') : t('app.userPasswordTitle', { username })}</h2>
          </div>
          <button className="icon-button close-button" type="button" aria-label={t('app.closeDialog')} onClick={onCancel} disabled={busy}>
            ×
          </button>
        </div>
        <p className="dialog-description">
          {isCreate
            ? t('app.userCreateDescription')
            : t('app.userPasswordDescription')}
        </p>
        <form onSubmit={submit} noValidate>
          <label className="form-field">
            <span>{t('app.user')}</span>
            <input
              value={value}
              disabled={!isCreate || busy}
              autoComplete="off"
              onChange={(event) => setValue(event.target.value)}
            />
          </label>
          <label className="form-field">
            <span>{t('app.userDescriptionLabel')}</span>
            <input
              value={description}
              disabled={busy}
              maxLength={120}
              autoComplete="off"
              placeholder={t('app.userDescriptionPlaceholder')}
              onChange={(event) => setDescription(event.target.value)}
            />
          </label>
          <label className="form-field">
            <span>{isCreate ? t('app.password') : t('app.newPassword')}</span>
            <input
              type="password"
              value={password}
              autoComplete="new-password"
              disabled={busy}
              onChange={(event) => setPassword(event.target.value)}
            />
          </label>
          <label className="form-field">
            <span>{t('app.confirmPassword')}</span>
            <input
              type="password"
              value={confirm}
              autoComplete="new-password"
              disabled={busy}
              onChange={(event) => setConfirm(event.target.value)}
            />
          </label>
          {(localError || error) && <p className="form-error" role="alert">{localError || error}</p>}
          <div className="dialog-actions">
            <button className="secondary-button" type="button" onClick={onCancel} disabled={busy}>
              {t('app.cancel')}
            </button>
            <button className="primary-button" type="submit" disabled={busy}>
              {busy ? '…' : isCreate ? t('app.userCreateConfirm') : t('app.userPasswordConfirm')}
            </button>
          </div>
        </form>
      </section>
    </div>
  );
}
