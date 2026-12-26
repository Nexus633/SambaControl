import { useId, useState, type FormEvent } from 'react';
import { addNetworkDrive, type Share } from '../sshApi';
import { useLanguage } from '../i18n';

type Props = {
  profileID: string;
  shares: Share[];
  driveLetters: string[];
  initialShareName?: string;
  onClose: () => void;
  onMapped: () => void;
};

export default function NetworkDriveDialog({ profileID, shares, driveLetters, initialShareName = '', onClose, onMapped }: Props) {
  const { t } = useLanguage();
  const titleId = useId();
  const descriptionId = useId();
  const shareOptions = shares.filter((share) => !share.special);
  const [shareName, setShareName] = useState((initialShareName || shareOptions[0]?.name) ?? '');
  const [driveLetter, setDriveLetter] = useState(driveLetters[0] ?? '');
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [savePassword, setSavePassword] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState('');
  const emptyError = shareOptions.length === 0 ? t('app.networkDriveNoShares') : driveLetters.length === 0 ? t('app.networkDriveNoDrives') : '';

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!shareName || !driveLetter || !username.trim() || !password) {
      setError(t('app.networkDriveRequired'));
      return;
    }
    setSubmitting(true);
    setError('');
    try {
      await addNetworkDrive(profileID, shareName, driveLetter, username.trim(), password, savePassword);
      onMapped();
    } catch (submitError) {
      setError(submitError instanceof Error ? submitError.message : t('app.networkDriveError'));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div
      className="dialog-backdrop"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget && !submitting) onClose();
      }}
    >
      <section
        className="server-dialog network-dialog"
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        aria-describedby={descriptionId}
      >
        <div className="dialog-heading">
          <div>
            <span className="section-label">{t('app.networkDriveSection')}</span>
            <h2 id={titleId}>{t('app.networkDriveTitle')}</h2>
          </div>
          <button className="icon-button close-button" type="button" aria-label={t('app.closeDialog')} onClick={onClose} disabled={submitting}>
            ×
          </button>
        </div>
        <p className="dialog-description" id={descriptionId}>{t('app.networkDriveHint')}</p>
        <form onSubmit={submit} noValidate>
          <label className="form-field">
            <span>{t('app.networkDriveShare')}</span>
            <select value={shareName} onChange={(event) => setShareName(event.target.value)} disabled={submitting}>
              {shareOptions.length === 0 && <option value="">{t('app.networkDriveSelect')}</option>}
              {shareOptions.map((share) => (
                <option key={share.name} value={share.name}>{share.name}</option>
              ))}
            </select>
          </label>
          <label className="form-field">
            <span>{t('app.networkDriveDrive')}</span>
            <select value={driveLetter} onChange={(event) => setDriveLetter(event.target.value)} disabled={submitting}>
              {driveLetters.length === 0 && <option value="">{t('app.networkDriveSelect')}</option>}
              {driveLetters.map((letter) => (
                <option key={letter} value={letter}>{letter}</option>
              ))}
            </select>
          </label>
          <label className="form-field">
            <span>{t('app.networkDriveUser')}</span>
            <input
              value={username}
              autoComplete="off"
              disabled={submitting}
              onChange={(event) => setUsername(event.target.value)}
            />
          </label>
          <label className="form-field">
            <span>{t('app.networkDrivePassword')}</span>
            <input
              type="password"
              value={password}
              autoFocus
              autoComplete="new-password"
              disabled={submitting}
              onChange={(event) => setPassword(event.target.value)}
            />
          </label>
          <label className="checkbox-field">
            <input
              type="checkbox"
              checked={savePassword}
              disabled={submitting}
              onChange={(event) => setSavePassword(event.target.checked)}
            />
            <span>{t('app.networkDriveSavePassword')}</span>
          </label>
          {(error || emptyError) && <p className="form-error" role="alert">{error || emptyError}</p>}
          <div className="dialog-actions">
            <button className="secondary-button" type="button" onClick={onClose} disabled={submitting}>
              {t('app.cancel')}
            </button>
            <button className="primary-button" type="submit" disabled={submitting || !shareName || !driveLetter || !username.trim() || !password}>
              {submitting ? t('app.saving') : t('app.networkDriveAdd')}
            </button>
          </div>
        </form>
      </section>
    </div>
  );
}