import { useEffect, useState } from 'react';
import { useLanguage } from '../i18n';
import type { ShareOptions } from '../models/sambaApi';
import type { ShareDefaults } from '../models/serverProfile';
import ShareOptionsSection from './ShareOptionsSection';

type Props = {
  value?: ShareDefaults;
  disabled?: boolean;
  onSave: (defaults: ShareDefaults) => Promise<boolean>;
};

function toOptions(value?: ShareDefaults): ShareOptions {
  return {
    hidden: Boolean(value?.hidden),
    recycleBin: Boolean(value?.recycleBin),
    recycleDir: value?.recycleDir || '.recycle',
    recycleExcludeTemp: Boolean(value?.recycleBin && value?.recycleExcludeTemp),
    hideRecycleDir: Boolean(value?.recycleBin && value?.hideRecycleDir),
    macOS: Boolean(value?.macOS),
    timeMachine: Boolean(value?.timeMachine && value?.macOS),
    showDotFiles: Boolean(value?.showDotFiles),
    blockJunkFiles: Boolean(value?.blockJunkFiles),
    guestOK: false,
  };
}

export default function ShareDefaultsCard({ value, disabled = false, onSave }: Props) {
  const { t } = useLanguage();
  const [draft, setDraft] = useState<ShareOptions>(() => toOptions(value));
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    setDraft(toOptions(value));
  }, [value]);

  async function handleSave() {
    if (saving) return;
    setSaving(true);
    try {
      await onSave({
        hidden: draft.hidden,
        recycleBin: draft.recycleBin,
        recycleDir: draft.recycleDir?.trim() || '.recycle',
        recycleExcludeTemp: Boolean(draft.recycleBin && draft.recycleExcludeTemp),
        hideRecycleDir: Boolean(draft.recycleBin && draft.hideRecycleDir),
        macOS: draft.macOS,
        timeMachine: Boolean(draft.macOS && draft.timeMachine),
        showDotFiles: draft.showDotFiles,
        blockJunkFiles: draft.blockJunkFiles,
      });
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="settings-card">
      <div className="settings-card-heading">
        <div>
          <h2>{t('app.serverSettingsShareDefaults')}</h2>
          <p>{t('app.serverSettingsShareDefaultsHint')}</p>
        </div>
      </div>
      <ShareOptionsSection
        value={draft}
        readOnly={false}
        disabled={disabled || saving}
        collapsible={false}
        onChange={setDraft}
      />
      <div className="settings-toolbar">
        <button
          className="primary-button"
          type="button"
          disabled={disabled || saving}
          onClick={() => void handleSave()}
        >
          {saving ? t('app.saving') : t('app.serverSettingsShareDefaultsSave')}
        </button>
      </div>
    </div>
  );
}
