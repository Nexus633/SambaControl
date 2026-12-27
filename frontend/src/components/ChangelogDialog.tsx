import { useEffect, type MouseEvent } from 'react';
import { useLanguage } from '../i18n';
import { handleExternalLinkClick } from '../lib/externalLinks';
import { renderMarkdownNotes } from '../lib/markdownNotes';

type Props = {
  version: string;
  notes: string;
  releaseUrl?: string;
  onClose: () => void;
};

export default function ChangelogDialog({ version, notes, releaseUrl, onClose }: Props) {
  const { t } = useLanguage();

  useEffect(() => {
    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') onClose();
    }
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [onClose]);

  function handleBackdropMouseDown(event: MouseEvent<HTMLDivElement>) {
    if (event.target === event.currentTarget) onClose();
  }

  return (
    <div className="dialog-backdrop" onMouseDown={handleBackdropMouseDown}>
      <section
        className="server-dialog changelog-dialog"
        role="dialog"
        aria-modal="true"
        aria-labelledby="changelog-dialog-title"
      >
        <div className="dialog-heading">
          <div>
            <span className="section-label">{t('app.updates')}</span>
            <h2 id="changelog-dialog-title">{`${t('app.updateChangelog')} — v${version}`}</h2>
          </div>
          <button
            className="icon-button close-button"
            type="button"
            aria-label={t('app.closeDialog')}
            onClick={onClose}
          >
            ×
          </button>
        </div>

        <div className="changelog-modal-body">{renderMarkdownNotes(notes)}</div>

        <div className="dialog-actions">
          {releaseUrl && releaseUrl.startsWith('https://') && (
            <a
              className="text-link changelog-github-link"
              href={releaseUrl}
              target="_blank"
              rel="noreferrer"
              onClick={(event) => handleExternalLinkClick(event, releaseUrl)}
            >
              GitHub
            </a>
          )}
          <button className="primary-button" type="button" onClick={onClose}>
            {t('app.close')}
          </button>
        </div>
      </section>
    </div>
  );
}
