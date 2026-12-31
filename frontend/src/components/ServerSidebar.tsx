import { useLanguage } from '../i18n';
import type { ServerProfile } from '../models/serverProfile';

function PlayIcon() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <path d="M8 5.2v13.6L19 12 8 5.2Z" fill="currentColor" />
    </svg>
  );
}

function TrashIcon() {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v6M14 11v6" />
    </svg>
  );
}

function StopIcon() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <rect x="6.5" y="6.5" width="11" height="11" rx="1.5" fill="currentColor" />
    </svg>
  );
}

function EditIcon() {
  return (
    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M12 20h9" />
      <path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4 12.5-12.5Z" />
    </svg>
  );
}

type Props = {
  profiles: ServerProfile[];
  selectedId: string | null;
  profilesLoading: boolean;
  profilesError: string;
  connectedIDs: string[];
  mcpConnectedIDs?: string[];
  credentialsById: Record<string, { hasPassword: boolean; hasKey: boolean; hasAgent?: boolean }>;
  onAddServer: () => void;
  onRetryProfiles: () => void;
  onSelectProfile: (profileID: string) => void;
  onQuickConnect: (profile: ServerProfile) => void;
  onEditProfile: (profile: ServerProfile) => void;
  onRequestDisconnect: (profileID: string) => void;
  onRequestDeleteProfile: (profileID: string) => void;
  onOpenAppSettings: () => void;
};

export default function ServerSidebar({
  profiles,
  selectedId,
  profilesLoading,
  profilesError,
  connectedIDs,
  mcpConnectedIDs = [],
  credentialsById,
  onAddServer,
  onRetryProfiles,
  onSelectProfile,
  onQuickConnect,
  onEditProfile,
  onRequestDisconnect,
  onRequestDeleteProfile,
  onOpenAppSettings,
}: Props) {
  const { t } = useLanguage();

  return (
    <aside className="sidebar" aria-label={t('app.sidebarAria')}>
      <div className="sidebar-title-row">
        <span className="section-label">{t('app.caption')}</span>
        <button className="icon-button" type="button" aria-label={t('app.addServer')} onClick={onAddServer}>+</button>
      </div>
      {profilesLoading ? (
        <div className="server-empty">{t('app.loadingProfiles')}</div>
      ) : profilesError ? (
        <div className="server-empty">
          <div>{t('app.profilesLoadError')}</div>
          <button className="secondary-button" type="button" onClick={onRetryProfiles}>{t('app.retry')}</button>
        </div>
      ) : profiles.length === 0 ? (
        <div className="server-empty">{t('app.noProfiles')}</div>
      ) : (
        <div className="server-list">
          {profiles.map((profile) => {
            const isConnected = connectedIDs.includes(profile.id);
            const isMcpConnected = mcpConnectedIDs.includes(profile.id);
            const isSelected = selectedId === profile.id;
            return (
            <div className={`server-row${isSelected ? ' is-selected' : ''}`} key={profile.id}>
              <button
                className={`server-item${isSelected ? ' selected' : ''}`}
                type="button"
                aria-pressed={isSelected}
                onClick={() => onSelectProfile(profile.id)}
              >
                <span className="server-item-name-row">
                  {isConnected && <span className="status-dot is-connected" aria-hidden="true" />}
                  <span className="server-item-name" title={profile.name}>{profile.name}</span>
                </span>
                <span className="server-item-host-row">
                  <span className="server-item-host" title={profile.host}>{profile.host}</span>
                  {isMcpConnected && (
                    <span className="mcp-profile-badge" title={t('app.mcpProfileConnected')}>
                      MCP
                    </span>
                  )}
                </span>
              </button>
              <div className="server-actions">
                {isConnected ? (
                  <button
                    className="server-action stop"
                    type="button"
                    aria-label={t('app.disconnectProfile', { name: profile.name })}
                    title={t('app.disconnectProfile', { name: profile.name })}
                    onClick={() => onRequestDisconnect(profile.id)}
                  >
                    <StopIcon />
                  </button>
                ) : credentialsById[profile.id]?.hasPassword || credentialsById[profile.id]?.hasKey || credentialsById[profile.id]?.hasAgent ? (
                  <button
                    className="server-action"
                    type="button"
                    aria-label={t('app.quickConnect')}
                    title={t('app.quickConnect')}
                    onClick={() => onQuickConnect(profile)}
                  >
                    <PlayIcon />
                  </button>
                ) : null}
                <button
                  className="server-action"
                  type="button"
                  aria-label={t('app.profileEdit', { name: profile.name })}
                  title={t('app.profileEdit', { name: profile.name })}
                  onClick={() => onEditProfile(profile)}
                >
                  <EditIcon />
                </button>
                <button
                  className="server-action danger"
                  type="button"
                  aria-label={t('app.profileRemove', { name: profile.name })}
                  title={t('app.profileRemove', { name: profile.name })}
                  onClick={() => onRequestDeleteProfile(profile.id)}
                >
                  <TrashIcon />
                </button>
              </div>
            </div>
            );
          })}
        </div>
      )}
      <div className="sidebar-footer">
        <button className="app-settings-entry" type="button" onClick={onOpenAppSettings}>
          <span className="app-settings-icon" aria-hidden="true">⚙</span>
          <span>
            <strong>{t('app.settings')}</strong>
            <small>{t('app.settingsHint')}</small>
          </span>
        </button>
        <span className="section-label">{t('app.localProfiles')}</span>
        <p>{t('app.localProfilesHint')}</p>
      </div>
    </aside>
  );
}
