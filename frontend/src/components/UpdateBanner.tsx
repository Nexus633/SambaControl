import { useState } from 'react';
import { useLanguage } from '../i18n';
import type { UpdateStatus } from '../sshApi';
import ChangelogDialog from './ChangelogDialog';

type Props = {
  status: UpdateStatus;
  installing: boolean;
  onRestartAndUpdate: () => void;
  onDismiss: () => void;
};

export default function UpdateBanner({ status, installing, onRestartAndUpdate, onDismiss }: Props) {
  const { t } = useLanguage();
  const [changelogOpen, setChangelogOpen] = useState(false);
  const version = status.latestVersion ?? '';
  const changelog = status.releaseNotes?.trim() ?? '';

  return (
    <>
      <div className="update-banner" role="status">
        <div className="update-banner-row">
          <div className="update-banner-body">
            <strong>{t('app.updateReadyTitle', { version })}</strong>
            <span>{t('app.updateReadyMessage')}</span>
          </div>
          <div className="update-banner-actions">
            {changelog && (
              <button
                className="secondary-button"
                type="button"
                disabled={installing}
                onClick={() => setChangelogOpen(true)}
              >
                {t('app.updateShowChangelog')}
              </button>
            )}
            <button
              className="primary-button"
              type="button"
              disabled={installing}
              onClick={onRestartAndUpdate}
            >
              {t('app.updateRestartInstall')}
            </button>
            <button
              className="secondary-button"
              type="button"
              disabled={installing}
              onClick={onDismiss}
            >
              {t('app.updateLater')}
            </button>
          </div>
        </div>
      </div>
      {changelogOpen && changelog && (
        <ChangelogDialog
          version={version}
          notes={changelog}
          releaseUrl={status.releaseUrl}
          onClose={() => setChangelogOpen(false)}
        />
      )}
    </>
  );
}
