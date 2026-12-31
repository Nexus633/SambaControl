import appIcon from '../assets/images/app-icon.png';
import { useLanguage } from '../i18n';

type Props = {
  selectedConnected: boolean;
  mcpActive: boolean;
  mcpConnectedNames: string[];
};

export default function AppTopbar({
  selectedConnected,
  mcpActive,
  mcpConnectedNames,
}: Props) {
  const { t } = useLanguage();

  return (
    <header className="topbar">
      <div className="brand-block">
        <div className="brand-mark" aria-hidden="true">
          <img src={appIcon} alt="" width={34} height={34} />
        </div>
        <div>
          <div className="brand-name">Samba Control</div>
          <div className="brand-caption">{t('app.caption')}</div>
        </div>
      </div>
      <div className="topbar-right">
        {mcpActive && (
          <span
            className="mcp-status-badge"
            title={
              mcpConnectedNames.length > 0
                ? t('app.mcpStatusConnectedTooltip', {
                    servers: mcpConnectedNames.join(', '),
                  })
                : t('app.mcpStatusTooltip')
            }
          >
            <span className="mcp-status-dot" aria-hidden="true" />
            {t('app.mcpStatusActive')}
          </span>
        )}
        <span className="environment-label">{t('app.sshConnection')}</span>
        <span className={`connection-state${selectedConnected ? ' is-connected' : ''}`}>
          <span className="status-dot" />
          {selectedConnected ? t('app.connected') : t('app.disconnected')}
        </span>
      </div>
    </header>
  );
}
