import { useLanguage } from '../i18n';
import type { ShareOptions } from '../models/sambaApi';

type Props = {
  value: ShareOptions;
  readOnly: boolean;
  disabled?: boolean;
  collapsible?: boolean;
  defaultOpen?: boolean;
  showGuestOption?: boolean;
  onChange: (next: ShareOptions) => void;
};

function ShareOptionsFields({
  value,
  readOnly,
  disabled = false,
  showGuestOption = false,
  onChange,
}: Pick<Props, 'value' | 'readOnly' | 'disabled' | 'showGuestOption' | 'onChange'>) {
  const { t } = useLanguage();
  const timeMachineDisabled = disabled || !value.macOS || readOnly;
  const guestDisabled = disabled || !readOnly;

  return (
    <div className="share-options-body">
      <label className="check-field share-option-row">
        <input
          type="checkbox"
          checked={value.hidden}
          disabled={disabled}
          onChange={(event) => onChange({ ...value, hidden: event.target.checked })}
        />
        <span>
          {t('app.shareOptionHidden')}
          <small className="share-option-hint">{t('app.shareOptionHiddenHint')}</small>
        </span>
      </label>

      <label className="check-field share-option-row">
        <input
          type="checkbox"
          checked={value.recycleBin}
          disabled={disabled}
          onChange={(event) => {
            const recycleBin = event.target.checked;
            onChange({
              ...value,
              recycleBin,
              recycleDir: recycleBin ? (value.recycleDir || '.recycle') : value.recycleDir,
              recycleExcludeTemp: recycleBin ? value.recycleExcludeTemp : false,
              hideRecycleDir: recycleBin ? value.hideRecycleDir : false,
            });
          }}
        />
        <span>
          {t('app.shareOptionRecycle')}
          <small className="share-option-hint">{t('app.shareOptionRecycleHint')}</small>
        </span>
      </label>

      {value.recycleBin && (
        <>
          <label className="form-field share-option-sub share-recycle-dir-field">
            <span>{t('app.shareOptionRecycleDir')}</span>
            <input
              value={value.recycleDir ?? '.recycle'}
              disabled={disabled}
              placeholder=".recycle"
              autoComplete="off"
              onChange={(event) => onChange({ ...value, recycleDir: event.target.value })}
            />
            <small className="share-option-hint">{t('app.shareOptionRecycleDirHint')}</small>
          </label>
          <label className="check-field share-option-row share-option-sub">
            <input
              type="checkbox"
              checked={value.recycleExcludeTemp}
              disabled={disabled}
              onChange={(event) => onChange({ ...value, recycleExcludeTemp: event.target.checked })}
            />
            <span>
              {t('app.shareOptionRecycleExcludeTemp')}
              <small className="share-option-hint">{t('app.shareOptionRecycleExcludeTempHint')}</small>
            </span>
          </label>
          <label className="check-field share-option-row share-option-sub">
            <input
              type="checkbox"
              checked={value.hideRecycleDir}
              disabled={disabled}
              onChange={(event) => onChange({ ...value, hideRecycleDir: event.target.checked })}
            />
            <span>
              {t('app.shareOptionHideRecycleDir')}
              <small className="share-option-hint">{t('app.shareOptionHideRecycleDirHint')}</small>
            </span>
          </label>
        </>
      )}

      <label className="check-field share-option-row">
        <input
          type="checkbox"
          checked={value.macOS}
          disabled={disabled}
          onChange={(event) => {
            const macOS = event.target.checked;
            onChange({
              ...value,
              macOS,
              timeMachine: macOS && !readOnly ? value.timeMachine : false,
            });
          }}
        />
        <span>
          {t('app.shareOptionMacOS')}
          <small className="share-option-hint">{t('app.shareOptionMacOSHint')}</small>
        </span>
      </label>

      <label className="check-field share-option-row share-option-sub">
        <input
          type="checkbox"
          checked={value.timeMachine}
          disabled={timeMachineDisabled}
          onChange={(event) => onChange({ ...value, timeMachine: event.target.checked })}
        />
          <span>
            {t('app.shareOptionTimeMachine')}
            <small className="share-option-hint">
              {value.macOS && readOnly
                ? t('app.shareOptionTimeMachineReadOnlyHint')
                : t('app.shareOptionTimeMachineHint')}
            </small>
          </span>
        </label>

      <label className="check-field share-option-row">
        <input
          type="checkbox"
          checked={value.showDotFiles}
          disabled={disabled}
          onChange={(event) => onChange({ ...value, showDotFiles: event.target.checked })}
        />
        <span>
          {t('app.shareOptionShowDotFiles')}
          <small className="share-option-hint">{t('app.shareOptionShowDotFilesHint')}</small>
        </span>
      </label>

      <label className="check-field share-option-row">
        <input
          type="checkbox"
          checked={value.blockJunkFiles}
          disabled={disabled}
          onChange={(event) => onChange({ ...value, blockJunkFiles: event.target.checked })}
        />
        <span>
          {t('app.shareOptionBlockJunk')}
          <small className="share-option-hint">{t('app.shareOptionBlockJunkHint')}</small>
        </span>
      </label>

      {showGuestOption && (
        <label className="check-field share-option-row">
          <input
            type="checkbox"
            checked={value.guestOK}
            disabled={guestDisabled}
            onChange={(event) => onChange({ ...value, guestOK: event.target.checked })}
          />
          <span>
            {t('app.shareOptionGuest')}
            <small className="share-option-hint">
              {!readOnly ? t('app.shareOptionGuestReadOnlyHint') : t('app.shareOptionGuestHint')}
            </small>
          </span>
        </label>
      )}
    </div>
  );
}

export default function ShareOptionsSection({
  value,
  readOnly,
  disabled = false,
  collapsible = true,
  defaultOpen = false,
  showGuestOption = false,
  onChange,
}: Props) {
  const { t } = useLanguage();

  const activeLabels: string[] = [];
  if (value.hidden) activeLabels.push(t('app.shareBadgeHidden'));
  if (value.recycleBin) {
    const dir = value.recycleDir?.trim() || '.recycle';
    activeLabels.push(`${t('app.shareBadgeRecycle')} (${dir})`);
  }
  if (value.timeMachine) {
    activeLabels.push(t('app.shareBadgeTimeMachine'));
  } else if (value.macOS) {
    activeLabels.push(t('app.shareBadgeMacOS'));
  }
  if (value.showDotFiles) activeLabels.push(t('app.shareBadgeDotFiles'));
  if (value.blockJunkFiles) activeLabels.push(t('app.shareBadgeJunkBlocked'));
  if (showGuestOption && value.guestOK) activeLabels.push(t('app.shareBadgeGuest'));

  if (!collapsible) {
    return (
      <div className="share-options-plain">
        <ShareOptionsFields
          value={value}
          readOnly={readOnly}
          disabled={disabled}
          showGuestOption={showGuestOption}
          onChange={onChange}
        />
      </div>
    );
  }

  return (
    <details className="share-options" open={defaultOpen}>
      <summary className="share-options-summary">
        <span className="share-options-title">{t('app.shareOptionsTitle')}</span>
        <span className="share-options-summary-meta">
          {activeLabels.length > 0 ? activeLabels.join(' · ') : t('app.shareOptionsNoneActive')}
        </span>
      </summary>
      <ShareOptionsFields
        value={value}
        readOnly={readOnly}
        disabled={disabled}
        showGuestOption={showGuestOption}
        onChange={onChange}
      />
    </details>
  );
}
