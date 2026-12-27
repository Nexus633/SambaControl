import { useEffect, useState } from 'react';
import { useLanguage } from '../i18n';

export type PendingHostKey = {
  fingerprint: string;
  previousFingerprints?: string[];
  publicKey: string;
  changed: boolean;
  useSavedPassword?: boolean;
};

type Props = {
  pending: PendingHostKey;
  busy: boolean;
  error: string;
  onCancel: () => void;
  onConfirm: () => void;
};

export default function HostKeyConfirmation({ pending, busy, error, onCancel, onConfirm }: Props) {
  const { t } = useLanguage();
  const [acknowledged, setAcknowledged] = useState(false);

  useEffect(() => {
    setAcknowledged(false);
  }, [pending.publicKey, pending.changed]);

  return (
    <div className="host-key-confirmation">
      <div className={`host-key-warning${pending.changed ? ' is-danger' : ''}`}>
        <strong>{pending.changed ? t('app.hostKeyChanged') : t('app.hostKeyUnknown')}</strong>
        <p>{pending.changed ? t('app.hostKeyChangedMessage') : t('app.hostKeyMessage')}</p>

        {pending.changed ? (
          <div className="host-key-fingerprints">
            {pending.previousFingerprints && pending.previousFingerprints.length > 0 && (
              <div className="host-key-fingerprint-group">
                <span className="host-key-fingerprint-label">{t('app.hostKeyPreviousLabel')}</span>
                {pending.previousFingerprints.map((fp) => (
                  <code key={fp}>{fp}</code>
                ))}
              </div>
            )}
            <div className="host-key-fingerprint-group">
              <span className="host-key-fingerprint-label">{t('app.hostKeyNewLabel')}</span>
              <code>{pending.fingerprint}</code>
            </div>
          </div>
        ) : (
          <code>{pending.fingerprint}</code>
        )}
      </div>

      {pending.changed && (
        <label className="checkbox-field">
          <input
            type="checkbox"
            checked={acknowledged}
            disabled={busy}
            onChange={(event) => setAcknowledged(event.target.checked)}
          />
          <span>{t('app.hostKeyChangedAcknowledge')}</span>
        </label>
      )}

      {error && <p className="form-error" role="alert">{error}</p>}

      <div className="dialog-actions">
        <button className="secondary-button" type="button" disabled={busy} onClick={onCancel}>
          {t('app.cancel')}
        </button>
        <button
          className={pending.changed ? 'danger-button' : 'primary-button'}
          type="button"
          disabled={busy || (pending.changed && !acknowledged)}
          onClick={onConfirm}
        >
          {busy ? t('app.connecting') : pending.changed ? t('app.hostKeyReplace') : t('app.hostKeyTrust')}
        </button>
      </div>
    </div>
  );
}
