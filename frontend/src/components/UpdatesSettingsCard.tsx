import { REPOSITORY_URL, SPONSORS_URL } from '../constants';
import { useLanguage } from '../i18n';
import type { AppUpdaterState } from '../hooks/useAppUpdater';
import { handleExternalLinkClick } from '../lib/externalLinks';

type Props = {
  autoCheckUpdates: boolean;
  onAutoCheckUpdatesChange: (value: boolean) => void;
  updater: AppUpdaterState;
  onOpenChangelog: () => void;
};

export default function UpdatesSettingsCard({
  autoCheckUpdates,
  onAutoCheckUpdatesChange,
  updater,
  onOpenChangelog,
}: Props) {
  const { t } = useLanguage();
  const changelog = updater.status?.releaseNotes?.trim() ?? '';

  return (
    <div className="settings-card">
      <div className="settings-card-heading">
        <div>
          <h2>{t('app.updates')}</h2>
          <p>{t('app.updatesHint')}</p>
        </div>
        <span className="settings-badge">{t('app.versionValue', { version: updater.appVersion })}</span>
      </div>
      <div className="settings-repository">
        <span>{t('app.repository')}</span>
        <a
          className="text-link"
          href={REPOSITORY_URL}
          target="_blank"
          rel="noreferrer"
          onClick={(event) => handleExternalLinkClick(event, REPOSITORY_URL)}
        >
          {REPOSITORY_URL}
        </a>
      </div>
      <div className="settings-repository">
        <span>{t('app.supportProject')}</span>
        <a
          className="text-link"
          href={SPONSORS_URL}
          target="_blank"
          rel="noreferrer"
          onClick={(event) => handleExternalLinkClick(event, SPONSORS_URL)}
        >
          {t('app.githubSponsors')}
        </a>
      </div>
      <label className="settings-field settings-check">
        <input
          type="checkbox"
          checked={autoCheckUpdates}
          onChange={(event) => onAutoCheckUpdatesChange(event.target.checked)}
        />
        <span>{t('app.autoCheckUpdates')}</span>
      </label>
      <p className="settings-hint">{t('app.autoCheckUpdatesHint')}</p>
      <div className="settings-toolbar">
        <button
          className="secondary-button"
          type="button"
          onClick={() => void updater.checkNow()}
          disabled={updater.checking || updater.downloading || updater.installing}
        >
          {updater.checking ? t('app.updateChecking') : t('app.checkUpdates')}
        </button>
        {updater.status?.updateAvailable && !updater.status.downloaded && (
          <button
            className="secondary-button"
            type="button"
            onClick={() => void updater.downloadNow()}
            disabled={updater.downloading || updater.installing}
          >
            {updater.downloading ? t('app.updateDownloading') : t('app.updateDownload')}
          </button>
        )}
        {updater.status?.updateAvailable && changelog && (
          <button
            className="secondary-button"
            type="button"
            onClick={onOpenChangelog}
          >
            {t('app.updateShowChangelog')}
          </button>
        )}
        {updater.status?.downloaded && (
          <button
            className="primary-button"
            type="button"
            onClick={() => void updater.installAndRestart()}
            disabled={updater.installing}
          >
            {t('app.updateRestartInstall')}
          </button>
        )}
      </div>
      {updater.error ? (
        <p className="form-error" role="alert">{updater.error}</p>
      ) : updater.status?.downloaded && updater.status.latestVersion ? (
        <p className="settings-hint">{t('app.updateReadyTitle', { version: updater.status.latestVersion })}</p>
      ) : updater.status?.updateAvailable && updater.status.latestVersion ? (
        <p className="settings-hint">{`${t('app.updatesNew')} v${updater.status.latestVersion}`}</p>
      ) : updater.checkedUpToDate ? (
        <p className="settings-hint">{t('app.updatesCurrent')}</p>
      ) : null}
    </div>
  );
}
