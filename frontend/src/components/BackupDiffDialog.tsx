import { useEffect, useId, useMemo, useState } from 'react';
import { useLanguage } from '../i18n';
import { computeLineDiff, summarizeDiff } from '../lib/lineDiff';
import type { SambaBackupPreview } from '../models/sambaApi';

type Props = {
  previews: SambaBackupPreview[];
  title?: string;
  busy?: boolean;
  onClose: () => void;
  onRestore: () => void;
};

export default function BackupDiffDialog({ previews, title, busy = false, onClose, onRestore }: Props) {
  const { language, t } = useLanguage();
  const titleId = useId();
  const [activeIndex, setActiveIndex] = useState(0);

  useEffect(() => {
    setActiveIndex(0);
  }, [previews]);

  useEffect(() => {
    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape' && !busy) onClose();
    }
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [busy, onClose]);

  const active = previews[Math.min(activeIndex, Math.max(0, previews.length - 1))];
  const diffLines = useMemo(
    () => (active ? computeLineDiff(active.currentContent, active.backupContent) : []),
    [active],
  );
  const summary = useMemo(() => summarizeDiff(diffLines), [diffLines]);
  if (!active) return null;

  const hasChanges = !active.currentExists || summary.added > 0 || summary.removed > 0;
  const formattedTime = active.entry.timestamp
    ? new Date(active.entry.timestamp).toLocaleString(language === 'de' ? 'de-DE' : 'en-US')
    : '—';
  const targetTitle = previews.length > 1
    ? previews.map((item) => item.entry.targetName).join(' + ')
    : active.entry.targetName;

  return (
    <div
      className="dialog-backdrop"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget && !busy) onClose();
      }}
    >
      <section className="server-dialog backup-diff-dialog" role="dialog" aria-modal="true" aria-labelledby={titleId}>
        <div className="dialog-heading">
          <div>
            <span className="section-label">{t('app.serverSettingsBackups')}</span>
            <h2 id={titleId}>{t('app.serverSettingsBackupDiffTitle', { target: title || targetTitle })}</h2>
          </div>
          <button
            className="icon-button close-button"
            type="button"
            aria-label={t('app.closeDialog')}
            onClick={onClose}
            disabled={busy}
          >
            ×
          </button>
        </div>
        <p className="dialog-description">
          {active.entry.targetPath} · {formattedTime}
        </p>
        {previews.length > 1 && (
          <div className="view-tabs diff-file-tabs" role="tablist">
            {previews.map((item, index) => (
              <button
                key={item.entry.fileName}
                role="tab"
                type="button"
                aria-selected={index === activeIndex}
                className={index === activeIndex ? 'is-active' : ''}
                onClick={() => setActiveIndex(index)}
              >
                {item.entry.targetName}
              </button>
            ))}
          </div>
        )}
        <div className="diff-summary-row">
          {!active.currentExists ? (
            <span className="settings-badge">{t('app.serverSettingsBackupTargetMissing')}</span>
          ) : !hasChanges ? (
            <span className="settings-badge">{t('app.serverSettingsBackupIdentical')}</span>
          ) : (
            <span className="settings-badge">
              <span className="diff-count-add">+{summary.added}</span>
              {' / '}
              <span className="diff-count-remove">-{summary.removed}</span>
            </span>
          )}
        </div>
        <div className="diff-view" role="region" aria-label={active.entry.fileName}>
          {diffLines.length === 0 ? (
            <div className="diff-empty">{t('app.serverSettingsBackupEmptyFile')}</div>
          ) : (
            diffLines.map((line, index) => {
              const prefix = line.kind === 'add' ? '+' : line.kind === 'remove' ? '-' : ' ';
              return (
                <div key={index} className={`diff-line diff-line-${line.kind}`}>
                  <span className="diff-prefix">{prefix}</span>
                  <span className="diff-text">{line.text || ' '}</span>
                </div>
              );
            })
          )}
        </div>
        <div className="dialog-actions">
          <button className="secondary-button" type="button" onClick={onClose} disabled={busy}>
            {t('app.closeDialog')}
          </button>
          <button className="primary-button" type="button" onClick={onRestore} disabled={busy}>
            {busy ? t('app.busy') : t('app.serverSettingsBackupRestore')}
          </button>
        </div>
      </section>
    </div>
  );
}
