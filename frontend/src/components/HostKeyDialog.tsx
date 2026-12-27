import type { MouseEvent } from 'react';
import { useLanguage } from '../i18n';
import type { ServerProfile } from '../models/serverProfile';
import HostKeyConfirmation, { type PendingHostKey } from './HostKeyConfirmation';

type Props = {
  profile: ServerProfile;
  pending: PendingHostKey;
  busy: boolean;
  error: string;
  onCancel: () => void;
  onConfirm: () => void;
};

export default function HostKeyDialog({ profile, pending, busy, error, onCancel, onConfirm }: Props) {
  const { t } = useLanguage();

  function handleBackdropMouseDown(event: MouseEvent<HTMLDivElement>) {
    if (!busy && event.target === event.currentTarget) onCancel();
  }

  return (
    <div className="dialog-backdrop" onMouseDown={handleBackdropMouseDown}>
      <section
        className="server-dialog connection-dialog"
        role="dialog"
        aria-modal="true"
        aria-labelledby="host-key-dialog-title"
      >
        <div className="dialog-heading">
          <div>
            <span className="section-label">{t('app.sshConnection')}</span>
            <h2 id="host-key-dialog-title">{t('app.connectingTo', { name: profile.name })}</h2>
          </div>
          <button
            className="icon-button close-button"
            type="button"
            aria-label={t('app.closeDialog')}
            disabled={busy}
            onClick={onCancel}
          >
            ×
          </button>
        </div>
        <div className="connection-target monospace">
          {profile.username}@{profile.host}:{profile.port}
        </div>
        <HostKeyConfirmation
          pending={pending}
          busy={busy}
          error={error}
          onCancel={onCancel}
          onConfirm={onConfirm}
        />
      </section>
    </div>
  );
}
