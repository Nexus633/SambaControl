import { useLanguage } from '../i18n';

type Props = {
  startWithWindows: boolean;
  minimizeToTrayOnClose: boolean;
  onStartWithWindowsChange: (value: boolean) => void;
  onMinimizeToTrayOnCloseChange: (value: boolean) => void;
};

export default function TraySettingsCard({
  startWithWindows,
  minimizeToTrayOnClose,
  onStartWithWindowsChange,
  onMinimizeToTrayOnCloseChange,
}: Props) {
  const { t } = useLanguage();

  return (
    <div className="settings-card">
      <div className="settings-card-heading">
        <div>
          <h2>{t('app.traySettingsTitle')}</h2>
          <p>{t('app.traySettingsHint')}</p>
        </div>
      </div>

      <label className="settings-field settings-check">
        <input
          type="checkbox"
          checked={startWithWindows}
          onChange={(event) => onStartWithWindowsChange(event.target.checked)}
        />
        <span>{t('app.startWithWindows')}</span>
      </label>
      <p className="settings-hint">{t('app.startWithWindowsHint')}</p>

      <label className="settings-field settings-check">
        <input
          type="checkbox"
          checked={minimizeToTrayOnClose}
          onChange={(event) => onMinimizeToTrayOnCloseChange(event.target.checked)}
        />
        <span>{t('app.minimizeToTrayOnClose')}</span>
      </label>
      <p className="settings-hint">{t('app.minimizeToTrayOnCloseHint')}</p>
    </div>
  );
}
