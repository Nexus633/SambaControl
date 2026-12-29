import { useEffect, useId, type MouseEvent } from "react";
import { useLanguage } from "../i18n";

type Props = {
  title: string;
  message: string;
  confirmLabel: string;
  busy: boolean;
  destructive?: boolean;
  warning?: string;
  error?: string;
  sectionLabel?: string;
  showCancel?: boolean;
  onCancel: () => void;
  onConfirm: () => void;
};

export default function ConfirmDialog({
  title,
  message,
  confirmLabel,
  busy,
  destructive = true,
  warning,
  error,
  sectionLabel,
  showCancel = true,
  onCancel,
  onConfirm,
}: Props) {
  const { t } = useLanguage();
  const titleId = useId();
  const descriptionId = useId();
  const label = sectionLabel ?? t("app.securityQuestion");

  function handleBackdropMouseDown(event: MouseEvent<HTMLDivElement>) {
    if (event.target === event.currentTarget && !busy) onCancel();
  }

  useEffect(() => {
    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape" && !busy) onCancel();
    }
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [busy, onCancel]);

  return (
    <div className="dialog-backdrop" onMouseDown={handleBackdropMouseDown}>
      <section
        className="confirm-dialog"
        role="alertdialog"
        aria-modal="true"
        aria-labelledby={titleId}
        aria-describedby={descriptionId}
      >
        {label && <span className="section-label">{label}</span>}
        <h2 id={titleId}>{title}</h2>
        <p id={descriptionId}>{message}</p>
        {warning && (
          <div className="confirm-warning" role="alert">
            {warning}
          </div>
        )}
        {error && (
          <p className="form-error" role="alert">
            {error}
          </p>
        )}
        <div className="confirm-actions">
          {showCancel && (
            <button
              className="secondary-button"
              type="button"
              autoFocus
              disabled={busy}
              onClick={onCancel}
            >
              {t("app.cancel")}
            </button>
          )}
          <button
            className={destructive ? "danger-button" : "primary-button"}
            type="button"
            disabled={busy}
            onClick={onConfirm}
          >
            {busy ? t("app.busy") : confirmLabel}
          </button>
        </div>
      </section>
    </div>
  );
}
