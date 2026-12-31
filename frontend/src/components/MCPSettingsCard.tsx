import { useLanguage } from '../i18n';

type Props = {
  mcpEnabled: boolean;
  onMcpEnabledChange: (value: boolean) => void;
};

export default function MCPSettingsCard({
  mcpEnabled,
  onMcpEnabledChange,
}: Props) {
  const { t } = useLanguage();

  return (
    <div className="settings-card">
      <div className="settings-card-heading">
        <div>
          <h2>{t('app.mcpSettingsTitle')}</h2>
          <p>{t('app.mcpSettingsHint')}</p>
        </div>
      </div>

      <label className="settings-field settings-check">
        <input
          type="checkbox"
          checked={mcpEnabled}
          onChange={(event) => onMcpEnabledChange(event.target.checked)}
        />
        <span>{t('app.mcpEnabled')}</span>
      </label>
      <p className="settings-hint">{t('app.mcpEnabledHint')}</p>
    </div>
  );
}

export function MCPUsageCard() {
  const { t } = useLanguage();

  return (
    <div className="settings-card">
      <div className="settings-card-heading">
        <div>
          <h2>{t('app.mcpUsageTitle')}</h2>
          <p>{t('app.mcpUsageHint')}</p>
        </div>
      </div>
      <div className="settings-field">
        <span className="settings-hint">{t('app.mcpUsageCommandLabel')}</span>
        <code className="monospace">SambaControl.exe mcp</code>
      </div>
      <div className="settings-field">
        <span className="settings-hint">{t('app.mcpUsageWriteLabel')}</span>
        <code className="monospace">SambaControl.exe mcp --allow-write --confirm=dialog</code>
      </div>
      <p className="settings-hint">{t('app.mcpUsageSecurityNote')}</p>
    </div>
  );
}
