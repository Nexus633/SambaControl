import { useId } from 'react';
import { useLanguage } from '../i18n';

type Props = {
  busy: boolean;
  onCancel: () => void;
  onDiscard: () => void;
  onSaveAndContinue: () => void;
};

export default function UnsavedChangesDialog({
  busy,
  onCancel,
  onDiscard,
  onSaveAndContinue,
}: Props) {
  const { t } = useLanguage();
  const titleId = useId();
  const descId = useId();

  return (
    <div
      className="dialog-backdrop"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget && !busy) {
          onCancel();
        }
      }}
    >
      <section
        className="confirm-dialog"
        role="alertdialog"
        aria-modal="true"
        aria-labelledby={titleId}
        aria-describedby={descId}
      >
        <span className="section-label">{t('app.unsavedChangesSection')}</span>
        <h2 id={titleId}>{t('app.unsavedChangesTitle')}</h2>
        <p id={descId}>{t('app.unsavedChangesMessage')}</p>
        <div className="confirm-actions">
          <button
            className="secondary-button"
            type="button"
            onClick={onCancel}
            disabled={busy}
          >
            {t('app.cancel')}
          </button>
          <button
            className="danger-button"
            type="button"
            onClick={onDiscard}
            disabled={busy}
          >
            {t('app.unsavedChangesDiscard')}
          </button>
          <button
            className="primary-button"
            type="button"
            onClick={onSaveAndContinue}
            disabled={busy}
          >
            {busy ? t('app.saving') : t('app.unsavedChangesSaveAndContinue')}
          </button>
        </div>
      </section>
    </div>
  );
}
