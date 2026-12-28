import { useLanguage } from '../i18n';
import { formatStorageBytes, unitLabelForScale } from '../lib/storageFormat';
import type { StorageUnitScale, StorageUnitSystem } from '../models/serverProfile';

type Props = {
  storageUnitSystem: StorageUnitSystem;
  storageUnitScale: StorageUnitScale;
  onStorageUnitSystemChange: (value: StorageUnitSystem) => void;
  onStorageUnitScaleChange: (value: StorageUnitScale) => void;
};

const SAMPLE_BYTES = 10 * 1024 ** 3;

export default function StorageUnitSettingsCard({
  storageUnitSystem,
  storageUnitScale,
  onStorageUnitSystemChange,
  onStorageUnitScaleChange,
}: Props) {
  const { language, t } = useLanguage();
  const preview = formatStorageBytes(
    SAMPLE_BYTES,
    { system: storageUnitSystem, scale: storageUnitScale },
    language,
  );

  return (
    <div className="settings-card">
      <div className="settings-card-heading">
        <div>
          <h2>{t('app.storageUnitsTitle')}</h2>
          <p>{t('app.storageUnitsHint')}</p>
        </div>
      </div>
      <div className="settings-stack-fields">
        <label className="settings-field">
          <span>{t('app.storageUnitSystem')}</span>
          <select
            value={storageUnitSystem}
            onChange={(event) => onStorageUnitSystemChange(event.target.value as StorageUnitSystem)}
          >
            <option value="binary">{t('app.storageUnitSystemBinary')}</option>
            <option value="decimal">{t('app.storageUnitSystemDecimal')}</option>
            <option value="windows">{t('app.storageUnitSystemWindows')}</option>
          </select>
        </label>
        <label className="settings-field">
          <span>{t('app.storageUnitScale')}</span>
          <select
            value={storageUnitScale}
            onChange={(event) => onStorageUnitScaleChange(event.target.value as StorageUnitScale)}
          >
            <option value="auto">{t('app.storageUnitScaleAuto')}</option>
            <option value="k">{unitLabelForScale(storageUnitSystem, 'k')}</option>
            <option value="m">{unitLabelForScale(storageUnitSystem, 'm')}</option>
            <option value="g">{unitLabelForScale(storageUnitSystem, 'g')}</option>
            <option value="t">{unitLabelForScale(storageUnitSystem, 't')}</option>
          </select>
        </label>
      </div>
      <p className="settings-hint">
        {t('app.storageUnitPreview', { value: preview })}
      </p>
    </div>
  );
}
