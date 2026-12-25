import { useCallback, useEffect, useState } from 'react';
import { LanguageProvider, useLanguage } from './i18n';
import { listShares, probeServer, createSambaShare, updateSambaShare, type HostFacts, type Share } from './sshApi';
import ServerProfileDialog from './components/ServerProfileDialog';
import ConfirmDialog from './components/ConfirmDialog';
import HostPreflightPanel from './components/HostPreflightPanel';
import SharesPanel from './components/SharesPanel';
import SambaUsersManager from './components/SambaUsersManager';
import GroupsSection from './components/GroupsSection';
import PageHeader, { type View } from './components/PageHeader';
import ErrorBoundary from './components/ErrorBoundary';
import SSHConnectionDialog from './components/SSHConnectionDialog';
import ShareEditDialog, { type ShareForm } from './components/ShareEditDialog';
import { usePrepareServer } from './usePrepareServer';
import { useProfileActions } from './hooks/useProfileActions';
import { AuditLogProvider, useAuditLog } from './components/AuditLogProvider';
import { recordAppEvent } from './sshApi';
import AppSettingsPanel from './components/AppSettingsPanel';
import ServerSettingsPanel from './components/ServerSettingsPanel';
import { ToastProvider, useToast } from './components/Toast';
import { listServerProfiles } from './sshApi';
import type { ServerProfile } from './models/serverProfile';
import './App.css';
type ConfirmationAction =
  | { kind: 'delete-profile'; profileID: string }
  | { kind: 'disconnect'; profileID: string };
function AppWorkspace() {
  const { t } = useLanguage();
  const [profiles, setProfiles] = useState<ServerProfile[]>([]);
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [profilesLoading, setProfilesLoading] = useState(true);
  const [profilesError, setProfilesError] = useState('');
  const [serverDialogOpen, setServerDialogOpen] = useState(false);
  const [connectDialogOpen, setConnectDialogOpen] = useState(false);
  const [connectedIDs, setConnectedIDs] = useState<string[]>([]);
  const [storageError, setStorageError] = useState('');
  const [connectionError, setConnectionError] = useState('');
  const [confirmation, setConfirmation] = useState<ConfirmationAction | null>(null);
  const [confirmationBusy, setConfirmationBusy] = useState(false);
  const [hostFactsById, setHostFactsById] = useState<Record<string, HostFacts>>({});
  const [probeErrorsById, setProbeErrorsById] = useState<Record<string, string>>({});
  const [probingIDs, setProbingIDs] = useState<string[]>([]);
  const [sharesById, setSharesById] = useState<Record<string, Share[]>>({});
  const [shareErrorsById, setShareErrorsById] = useState<Record<string, string>>({});
  const [shareLoadingIDs, setShareLoadingIDs] = useState<string[]>([]);
  const [shareDialog, setShareDialog] = useState<{ mode: 'create' | 'edit'; share?: Share } | null>(null);
  const [shareDialogBusy, setShareDialogBusy] = useState(false);
  const [shareDialogError, setShareDialogError] = useState('');
  const [view, setView] = useState<View>('shares');
  const selectedProfile = profiles.find((profile) => profile.id === selectedId) ?? null;
  const { notify } = useToast();
  const { add: addLog } = useAuditLog();
  const refreshProfiles = useCallback(async () => {
    setProfilesLoading(true);
    setProfilesError('');
    try {
      const items = await listServerProfiles();
      setProfiles(items);
      setSelectedId((current) => current && items.some((profile) => profile.id === current)
        ? current
        : items[0]?.id ?? null);
    } catch (error) {
      const message = error instanceof Error ? error.message : t('app.profilesLoadError');
      setProfilesError(message);
      addLog('error', t('app.profilesLoadError'), message);
    } finally {
      setProfilesLoading(false);
    }
  }, [addLog]);

  useEffect(() => {
    void refreshProfiles();
  }, [refreshProfiles]);

  const { preparingIDs, prepareErrorsById, runPrepare } = usePrepareServer(setHostFactsById, {
    onSuccess: () => {
      notify(t('app.serverPrepared'));
      addLog('success', t('app.serverPrepared'));
    },
    onError: (message) => {
      notify(message, 'error');
      addLog('error', t('app.serverPrepareFailed'), message);
    },
  });
  const selectedConnected = Boolean(selectedProfile && connectedIDs.includes(selectedProfile.id));
  const confirmationProfile = confirmation
    ? profiles.find((profile) => profile.id === confirmation.profileID) ?? null
    : null;
  const deletingProfile = confirmation?.kind === 'delete-profile';
  const { saveServerProfile, removeServer, disconnectProfile } = useProfileActions({
    profiles,
    setProfiles,
    selectedId,
    setSelectedId,
    connectedIDs,
    setConnectedIDs,
    setStorageError,
    setConnectionError,
    notify,
    refreshProfiles,
    clearShareData,
    addLog,
  });

  async function confirmAction() {
    if (!confirmation || confirmationBusy) return;
    setConfirmationBusy(true);
    try {
      if (confirmation.kind === 'delete-profile') {
        const profile = profiles.find((item) => item.id === confirmation.profileID);
        if (profile) await removeServer(profile);
      } else {
        await disconnectProfile(confirmation.profileID);
      }
    } finally {
      setConfirmationBusy(false);
      setConfirmation(null);
    }
  }
  async function runHostProbe(profileID: string) {
    setProbingIDs((current) => current.includes(profileID) ? current : [...current, profileID]);
    setProbeErrorsById((current) => ({ ...current, [profileID]: '' }));
    try {
      const facts = await probeServer(profileID);
      setHostFactsById((current) => ({ ...current, [profileID]: facts }));
    } catch (error) {
      const message = error instanceof Error ? error.message : t('app.hostProbeError');
      setProbeErrorsById((current) => ({ ...current, [profileID]: message }));
      addLog('error', t('app.hostProbeError'), message);
    } finally {
      setProbingIDs((current) => current.filter((id) => id !== profileID));
    }
  }
  async function runSharesList(profileID: string) {
    setShareLoadingIDs((current) => current.includes(profileID) ? current : [...current, profileID]);
    setShareErrorsById((current) => ({ ...current, [profileID]: '' }));
    try {
      const shares = await listShares(profileID);
      setSharesById((current) => ({ ...current, [profileID]: shares }));
    } catch (error) {
      setShareErrorsById((current) => ({
        ...current,
        [profileID]: error instanceof Error ? error.message : t('app.sharesLoadError'),
      }));
      addLog('error', t('app.sharesLoadError'), error instanceof Error ? error.message : undefined);
    } finally {
      setShareLoadingIDs((current) => current.filter((id) => id !== profileID));
    }
  }

  async function handleSaveShare(form: ShareForm) {
    if (!selectedProfile) throw new Error(t('app.noServerSelected'));
    const mode = shareDialog?.mode === 'edit' ? 'edit' : 'create';
    setShareDialogBusy(true);
    setShareDialogError('');
    try {
      if (mode === 'edit' && shareDialog?.share) {
        await updateSambaShare(selectedProfile.id, shareDialog.share.name, form.path, form.comment, form.readOnly, form.validUsers);
      } else {
        await createSambaShare(selectedProfile.id, form.name, form.path, form.comment, form.readOnly, form.validUsers);
      }
      setShareDialog(null);
      await runSharesList(selectedProfile.id);
      const label = mode === 'edit' ? t('app.shareUpdated') : t('app.shareCreated');
      notify(t('app.shareSaved', { label }));
      addLog('success', t('app.shareSaved', { label }), selectedProfile.id);
    } catch (error) {
      const message = error instanceof Error ? error.message : t('app.shareSaveError');
      setShareDialogError(message);
      addLog('error', t('app.shareSaveError'), message);
    } finally {
      setShareDialogBusy(false);
    }
  }

  function clearShareData(profileID: string) {
    setSharesById((current) => {
      const next = { ...current };
      delete next[profileID];
      return next;
    });
    setShareErrorsById((current) => {
      const next = { ...current };
      delete next[profileID];
      return next;
    });
    setShareLoadingIDs((current) => current.filter((id) => id !== profileID));
  }

  function markConnected(profileID: string) {
    setConnectedIDs((current) => current.includes(profileID) ? current : [...current, profileID]);
    setConnectionError('');
    const profile = profiles.find((item) => item.id === profileID);
    addLog('info', t('app.connectionMade', { host: profile?.host ?? profileID }));
    void runHostProbe(profileID);
    void runSharesList(profileID);
  }

  return (
    <div className="app-shell">
      <header className="topbar">
        <div className="brand-block">
          <div className="brand-mark" aria-hidden="true">SC</div>
          <div>
            <div className="brand-name">Samba Control</div>
            <div className="brand-caption">{t('app.caption')}</div>
          </div>
        </div>
        <div className="topbar-right">
          <span className="environment-label">{t('app.sshConnection')}</span>
          <span className={`connection-state${selectedConnected ? ' is-connected' : ''}`}>
            <span className="status-dot" />{selectedConnected ? t('app.connected') : t('app.disconnected')}
          </span>
        </div>
      </header>

      <div className="workspace">
        <aside className="sidebar" aria-label={t('app.sidebarAria')}>
          <div className="sidebar-title-row">
            <span className="section-label">{t('app.caption')}</span>
            <button className="icon-button" type="button" aria-label={t('app.addServer')} onClick={() => setServerDialogOpen(true)}>+</button>
          </div>
          {profilesLoading ? (
            <div className="server-empty">{t('app.loadingProfiles')}</div>
          ) : profilesError ? (
            <div className="server-empty">
              <div>{t('app.profilesLoadError')}</div>
              <button className="secondary-button" type="button" onClick={() => void refreshProfiles()}>{t('app.retry')}</button>
            </div>
          ) : profiles.length === 0 ? (
            <div className="server-empty">{t('app.noProfiles')}</div>
          ) : (
            <div className="server-list">
              {profiles.map((profile) => (
                <div className="server-row" key={profile.id}>
                  <button
                    className={`server-item${selectedId === profile.id ? ' selected' : ''}`}
                    type="button"
                    aria-pressed={selectedId === profile.id}
                    onClick={() => setSelectedId(profile.id)}
                  >
                    <span className="server-item-name">{profile.name}</span>
                    <span className="server-item-host">{profile.host}</span>
                  </button>
                  <button
                    className="remove-server"
                    type="button"
                    aria-label={t('app.profileRemove', { name: profile.name })}
                    onClick={() => setConfirmation({ kind: 'delete-profile', profileID: profile.id })}
                  >×</button>
                </div>
              ))}
            </div>
          )}
          <div className="sidebar-footer">
            <button className="app-settings-entry" type="button" onClick={() => setView('appSettings')}>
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

        <main className="main-content">
          {view === 'appSettings' ? (
            <AppSettingsPanel onDataChanged={() => void refreshProfiles()} />
          ) : (
            <>
          <PageHeader
            view={view}
            onViewChange={setView}
            selectedProfile={selectedProfile}
            selectedConnected={selectedConnected}
            tabsDisabled={!selectedConnected}
            onConnect={() => {
              setConnectionError('');
              setConnectDialogOpen(true);
            }}
            onDisconnect={() => {
              if (selectedProfile) setConfirmation({ kind: 'disconnect', profileID: selectedProfile.id });
            }}
          />

          <section className="host-summary" aria-label={t('app.selectedServer')}>
            <div className="host-summary-item">
              <span className="summary-label">{t('app.serverLabel')}</span>
              <span className="summary-value">{selectedProfile?.name ?? t('app.noServerSelected')}</span>
            </div>
            <div className="summary-divider" />
            <div className="host-summary-item">
              <span className="summary-label">{t('app.hostLabel')}</span>
              <span className="summary-value monospace">{selectedProfile ? `${selectedProfile.username}@${selectedProfile.host}:${selectedProfile.port}` : '—'}</span>
            </div>
            <div className="summary-divider" />
            <div className="host-summary-item">
              <span className="summary-label">{t('app.statusLabel')}</span>
              <span className={`summary-value status-muted${selectedConnected ? ' is-connected' : ''}`}>
                <span className="status-dot" />{selectedConnected ? t('app.connected') : t('app.disconnected')}
              </span>
            </div>
          </section>

          {selectedProfile && selectedConnected && (
            <HostPreflightPanel
              facts={hostFactsById[selectedProfile.id]}
              error={probeErrorsById[selectedProfile.id]}
              loading={probingIDs.includes(selectedProfile.id)}
              onRefresh={() => void runHostProbe(selectedProfile.id)}
              onPrepare={() => void runPrepare(selectedProfile.id)}
              preparing={preparingIDs.includes(selectedProfile.id)}
              prepareError={prepareErrorsById[selectedProfile.id]}
            />
          )}

          {view === 'shares' && (
            <section className="share-panel" aria-label={t('app.shares')}>
              {selectedProfile && selectedConnected ? (
                <SharesPanel
                  shares={sharesById[selectedProfile.id] ?? []}
                  loading={shareLoadingIDs.includes(selectedProfile.id)}
                  error={shareErrorsById[selectedProfile.id]}
                  onRefresh={() => void runSharesList(selectedProfile.id)}
                  onCreateShare={() => {
                    setShareDialogError('');
                    setShareDialog({ mode: 'create' });
                  }}
                  onEdit={(share) => {
                    setShareDialogError('');
                    setShareDialog({ mode: 'edit', share });
                  }}
                />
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
                  <div className="table-header" role="row">
                    <span>{t('app.shareName')}</span><span>{t('app.sharePath')}</span><span>{t('app.shareComment')}</span><span>{t('app.shareReadOnly')}</span>
                  </div>
                  <div className="table-empty">
                    <div className="empty-symbol" aria-hidden="true">—</div>
                    <h3>{selectedProfile ? t('app.noConnectionYet') : t('app.selectOrAddServer')}</h3>
                    <p>{selectedProfile
                      ? t('app.connectHint')
                      : t('app.createProfileHint')}</p>
                  </div>
                </>
              )}
            </section>
          )}
          {view === 'users' && selectedProfile && (
            <SambaUsersManager profileID={selectedProfile.id} active={selectedConnected} />
          )}
          {view === 'groups' && selectedProfile && <GroupsSection profileID={selectedProfile.id} active={selectedConnected} />}
          {view === 'serverSettings' && selectedProfile && selectedConnected && (
            <ServerSettingsPanel profileID={selectedProfile.id} />
          )}
          {view !== 'shares' && view !== 'serverSettings' && !selectedProfile && (
            <section className="share-panel" aria-label={t('app.noServerSelected')}>
              <div className="table-empty">
                <div className="empty-symbol" aria-hidden="true">—</div>
                <h3>{t('app.noServerSelected')}</h3>
                <p>{t('app.selectServerHint')}</p>
              </div>
            </section>
          )}
          {view === 'serverSettings' && (!selectedProfile || !selectedConnected) && (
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
          )}
          <footer className="workspace-footer">
            <span>SAMBA CONTROL</span>
            <span>{t('app.footerHint')}</span>
          </footer>
        </main>
      </div>

      {serverDialogOpen && (
        <ServerProfileDialog
          onClose={() => setServerDialogOpen(false)}
          onSave={saveServerProfile}
        />
      )}
      {connectDialogOpen && selectedProfile && (
        <SSHConnectionDialog
          profile={selectedProfile}
          onClose={() => setConnectDialogOpen(false)}
          onConnected={markConnected}
        />
      )}
      {shareDialog && selectedProfile && (
        <ShareEditDialog
          profileID={selectedProfile.id}
          mode={shareDialog.mode}
          initial={shareDialog.share}
          busy={shareDialogBusy}
          error={shareDialogError}
          onCancel={() => {
            if (!shareDialogBusy) setShareDialog(null);
          }}
          onSubmit={(form) => void handleSaveShare(form)}
        />
      )}
      {confirmation && confirmationProfile && (
        <ConfirmDialog
          title={deletingProfile ? t('app.profileDeleteTitle') : t('app.disconnectTitle')}
          message={deletingProfile
            ? t('app.profileDeleteMessage', { name: confirmationProfile.name, connected: connectedIDs.includes(confirmationProfile.id) ? t('app.profileDeleteConnected') : '' })
            : t('app.disconnectMessage', { name: confirmationProfile.name })}
          confirmLabel={deletingProfile ? t('app.profileDeleteConfirm') : t('app.disconnectConfirm')}
          destructive
          busy={confirmationBusy}
          onCancel={() => setConfirmation(null)}
          onConfirm={() => void confirmAction()}
        />
      )}
    </div>
  );
}

function LocalizedApp() {
  const { t } = useLanguage();
  return (
    <ErrorBoundary t={t}>
      <ToastProvider>
        <AuditLogProvider
          record={(entry) => {
            void recordAppEvent(entry.level === 'error' ? 'error' : 'info', entry.message, entry.detail ?? '').catch(() => undefined);
          }}
        >
          <AppWorkspace />
        </AuditLogProvider>
      </ToastProvider>
    </ErrorBoundary>
  );
}

export default function App() {
  return (
    <LanguageProvider>
      <LocalizedApp />
    </LanguageProvider>
  );
}
