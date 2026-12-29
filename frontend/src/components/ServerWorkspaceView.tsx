import { useLanguage } from '../i18n';
import type { ServerProfile } from '../models/serverProfile';
import type { StorageFormatOptions } from '../lib/storageFormat';
import type { UnsavedGuardHandle } from '../hooks/useUnsavedChangesGuard';
import type { HostFacts, Share } from '../sshApi';
import GroupsSection from './GroupsSection';
import FirewallCard from './FirewallCard';
import FirewallNotice from './FirewallNotice';
import HostPreflightPanel from './HostPreflightPanel';
import PageHeader, { type View } from './PageHeader';
import SambaUsersManager from './SambaUsersManager';
import ServerSettingsPanel from './ServerSettingsPanel';
import SharesPanel from './SharesPanel';

type Props = {
  view: View;
  onViewChange: (view: View) => void;
  selectedProfile: ServerProfile | null;
  selectedConnected: boolean;
  hostFacts?: HostFacts;
  probeError?: string;
  probing: boolean;
  preparing: boolean;
  prepareError?: string;
  shares: Share[];
  sharesLoading: boolean;
  sharesError?: string;
  showSpecialShares: boolean;
  storageFormat?: StorageFormatOptions;
  connectionError: string;
  storageError: string;
  onConnect: () => void;
  onDisconnect: () => void;
  onRefreshProbe: () => void;
  onOpenOnboarding: () => void;
  onRequestSudo?: () => void;
  onRefreshShares: () => void;
  onCreateShare: () => void;
  onEditShare: (share: Share) => void;
  onDeleteShare: (share: Share) => void;
  onRegisterUnsavedGuard?: (guard: UnsavedGuardHandle | null) => void;
  onGuardAction?: (action: () => void) => void;
};

export default function ServerWorkspaceView({
  view,
  onViewChange,
  selectedProfile,
  selectedConnected,
  hostFacts,
  probeError,
  probing,
  preparing,
  prepareError,
  shares,
  sharesLoading,
  sharesError,
  showSpecialShares,
  storageFormat,
  connectionError,
  storageError,
  onConnect,
  onDisconnect,
  onRefreshProbe,
  onOpenOnboarding,
  onRequestSudo,
  onRefreshShares,
  onCreateShare,
  onEditShare,
  onDeleteShare,
  onRegisterUnsavedGuard,
  onGuardAction,
}: Props) {
  const { t } = useLanguage();
  const serverReady = Boolean(selectedConnected && hostFacts?.ready);
  const isRootSession = Boolean(selectedConnected && (hostFacts?.privilegeMode === 'root' || selectedProfile?.username.trim().toLowerCase() === 'root'));

  return (
    <>
      {isRootSession && (
        <div className="root-security-banner" role="alert">
          <div>
            <strong>{t('app.rootSecurityTitle')}</strong>
            <p>{t('app.rootSecurityMessage')}</p>
          </div>
        </div>
      )}
      <PageHeader
        view={view}
        onViewChange={onViewChange}
        selectedProfile={selectedProfile}
        selectedConnected={selectedConnected}
        tabsDisabled={!serverReady}
        onConnect={onConnect}
        onDisconnect={onDisconnect}
      />

      <section className="host-summary" aria-label={t('app.selectedServer')}>
        <div className="host-summary-item">
          <span className="summary-label">{t('app.serverLabel')}</span>
          <span className="summary-value">{selectedProfile?.name ?? t('app.noServerSelected')}</span>
        </div>
        <div className="summary-divider" />
        <div className="host-summary-item">
          <span className="summary-label">{t('app.hostLabel')}</span>
          <span className="summary-value monospace">
            {selectedProfile ? `${selectedProfile.username}@${selectedProfile.host}:${selectedProfile.port}` : '—'}
          </span>
        </div>
        <div className="summary-divider" />
        <div className="host-summary-item">
          <span className="summary-label">{t('app.statusLabel')}</span>
          <span className={`summary-value status-muted${selectedConnected ? ' is-connected' : ''}`}>
            <span className="status-dot" />{selectedConnected ? t('app.connected') : t('app.disconnected')}
          </span>
        </div>
      </section>

      {selectedProfile && selectedConnected && !serverReady && view !== 'system' && (
        <HostPreflightPanel
          facts={hostFacts}
          error={probeError}
          loading={probing}
          onRefresh={onRefreshProbe}
          onOpenOnboarding={onOpenOnboarding}
          onRequestSudo={onRequestSudo}
          preparing={preparing}
          prepareError={prepareError}
        />
      )}

      {selectedProfile && selectedConnected && serverReady && view !== 'system' && (
        <FirewallNotice
          profileID={selectedProfile.id}
          facts={hostFacts}
          disabled={probing || preparing}
          hideWhenAllowed
        />
      )}

      {view === 'shares' && (
        <section className="share-panel" aria-label={t('app.shares')}>
          {selectedProfile && selectedConnected ? (
            probing && !hostFacts ? (
              <div className="table-empty">
                <div className="empty-symbol" aria-hidden="true">…</div>
                <h3>{t('app.hostPreflightSystem')}</h3>
              </div>
            ) : hostFacts && !hostFacts.ready ? (
              hostFacts.privilegeMode === 'sudo-password-required' && onRequestSudo ? (
                <div className="table-empty">
                  <div className="empty-symbol" aria-hidden="true">!</div>
                  <h3>{t('app.sudoBannerTitle')}</h3>
                  <p>{t('app.sudoBannerMessage')}</p>
                  <button className="primary-button" type="button" onClick={onRequestSudo} disabled={probing || preparing}>
                    {t('app.sudoEnterPassword')}
                  </button>
                </div>
              ) : hostFacts.privilegeMode === 'sudo-unavailable' ? (
                <div className="table-empty">
                  <div className="empty-symbol" aria-hidden="true">!</div>
                  <h3>{t('app.sudoUnavailableTitle')}</h3>
                  <p>{t('app.sudoUnavailableMessage')}</p>
                  <button className="secondary-button" type="button" onClick={onRefreshProbe} disabled={probing}>
                    {t('app.hostPreflightRefresh')}
                  </button>
                </div>
              ) : (
                <div className="table-empty">
                  <div className="empty-symbol" aria-hidden="true">!</div>
                  <h3>{t('app.onboardingRequiredTitle')}</h3>
                  <p>{t('app.onboardingRequiredHint')}</p>
                  <button className="primary-button" type="button" onClick={onOpenOnboarding} disabled={preparing}>
                    {t('app.onboardingOpenButton')}
                  </button>
                </div>
              )
            ) : (
              <SharesPanel
                profileID={selectedProfile.id}
                host={selectedProfile.host}
                shares={shares}
                loading={sharesLoading}
                error={sharesError}
                showSpecialShares={showSpecialShares}
                storageFormat={storageFormat}
                onRefresh={onRefreshShares}
                onCreateShare={onCreateShare}
                onEdit={onEditShare}
                onDelete={onDeleteShare}
              />
            )
          ) : (
            <>
              <div className="table-toolbar">
                <div>
                  <h2>{t('app.shares')}</h2>
                  <span className="table-caption">
                    {selectedProfile ? t('app.waitingForConnection') : t('app.noActiveConnection')}
                  </span>
                </div>
                <button className="secondary-button" type="button" disabled>{t('app.refresh')}</button>
              </div>
              <div className="table-header shares-table" role="row">
                <span>{t('app.shareName')}</span><span>{t('app.sharePathAndStorage')}</span><span>{t('app.shareCommentColumn')}</span><span>{t('app.shareAccessColumn')}</span><span>{t('app.sharesActions')}</span>
              </div>
              <div className="table-empty">
                <div className="empty-symbol" aria-hidden="true">—</div>
                <h3>{selectedProfile ? t('app.noConnectionYet') : t('app.selectOrAddServer')}</h3>
                <p>{selectedProfile ? t('app.connectHint') : t('app.createProfileHint')}</p>
              </div>
            </>
          )}
        </section>
      )}
      {view === 'users' && selectedProfile && (
        <SambaUsersManager profileID={selectedProfile.id} active={serverReady} />
      )}
      {view === 'groups' && selectedProfile && (
        <GroupsSection profileID={selectedProfile.id} active={serverReady} />
      )}
      {view === 'system' && (
        selectedProfile && selectedConnected ? (
          <>
            <HostPreflightPanel
              facts={hostFacts}
              error={probeError}
              loading={probing}
              onRefresh={onRefreshProbe}
              onOpenOnboarding={onOpenOnboarding}
              onRequestSudo={onRequestSudo}
              preparing={preparing}
              prepareError={prepareError}
            />
            <FirewallCard
              profileID={selectedProfile.id}
              facts={hostFacts}
              disabled={probing || preparing}
            />
          </>
        ) : (
          <section className="share-panel" aria-label={t('app.systemStatus')}>
            <div className="table-empty">
              <div className="empty-symbol" aria-hidden="true">—</div>
              <h3>{selectedProfile ? t('app.noConnectionYet') : t('app.selectOrAddServer')}</h3>
              <p>{selectedProfile ? t('app.connectHint') : t('app.createProfileHint')}</p>
            </div>
          </section>
        )
      )}
      {view === 'serverSettings' && selectedProfile && serverReady && (
        <ServerSettingsPanel
          profileID={selectedProfile.id}
          onRegisterUnsavedGuard={onRegisterUnsavedGuard}
          onGuardAction={onGuardAction}
          onSharesChanged={onRefreshShares}
        />
      )}
      {view !== 'shares' && view !== 'system' && view !== 'serverSettings' && !selectedProfile && (
        <section className="share-panel" aria-label={t('app.noServerSelected')}>
          <div className="table-empty">
            <div className="empty-symbol" aria-hidden="true">—</div>
            <h3>{t('app.noServerSelected')}</h3>
            <p>{t('app.selectServerHint')}</p>
          </div>
        </section>
      )}
      {view === 'serverSettings' && (!selectedProfile || !serverReady) && (
        <section className="share-panel" aria-label={t('app.serverSettings')}>
          <div className="table-empty">
            <div className="empty-symbol" aria-hidden="true">—</div>
            <h3>{t('app.connectionRequired')}</h3>
            <p>{t('app.connectionRequiredHint')}</p>
          </div>
        </section>
      )}
      {connectionError && <p className="storage-error" role="alert">{connectionError}</p>}
      {storageError && <p className="storage-error" role="alert">{storageError}</p>}
    </>
  );
}
