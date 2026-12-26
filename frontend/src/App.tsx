import { useCallback, useEffect, useState } from 'react';
import { LanguageProvider, useLanguage } from './i18n';
import { listShares, probeServer, createSambaShare, updateSambaShare, deleteSambaShare, connectServer, connectServerWithSavedPassword, getServerPassword, type HostFacts, type Share, type SSHAuth } from './sshApi';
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
import PassphraseDialog from './components/PassphraseDialog';
import { ToastProvider, useToast } from './components/Toast';
import { listServerProfiles } from './sshApi';
import appIcon from './assets/images/app-icon.png';
import { toSSHProfile, SHOW_SPECIAL_SHARES_STORAGE_KEY, type ServerProfile } from './models/serverProfile';
import './App.css';
type ConfirmationAction =
  | { kind: 'delete-profile'; profileID: string }
  | { kind: 'disconnect'; profileID: string }
  | { kind: 'delete-share'; profileID: string; shareName: string };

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
function AppWorkspace() {
  const { t } = useLanguage();
  const [profiles, setProfiles] = useState<ServerProfile[]>([]);
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [profilesLoading, setProfilesLoading] = useState(true);
  const [profilesError, setProfilesError] = useState('');
  const [credentialsById, setCredentialsById] = useState<Record<string, { hasPassword: boolean; hasKey: boolean }>>({});
  const [serverDialogOpen, setServerDialogOpen] = useState(false);
  const [connectDialogOpen, setConnectDialogOpen] = useState(false);
  const [connectedIDs, setConnectedIDs] = useState<string[]>([]);
  const [storageError, setStorageError] = useState('');
  const [connectionError, setConnectionError] = useState('');
  const [confirmation, setConfirmation] = useState<ConfirmationAction | null>(null);
  const [confirmationBusy, setConfirmationBusy] = useState(false);
  const [confirmationError, setConfirmationError] = useState('');
  const [passphraseTarget, setPassphraseTarget] = useState<{ profile: ServerProfile; keyPath: string } | null>(null);
  const [passphraseBusy, setPassphraseBusy] = useState(false);
  const [passphraseError, setPassphraseError] = useState('');
  const [showSpecialShares, setShowSpecialShares] = useState(
    () => localStorage.getItem(SHOW_SPECIAL_SHARES_STORAGE_KEY) === 'true',
  );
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
  const [settingsReturnView, setSettingsReturnView] = useState<View>('shares');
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

  const refreshCredentials = useCallback(async () => {
    const entries = await Promise.all(profiles.map(async (profile) => {
      const password = await getServerPassword(profile.id).catch(() => '');
      return [profile.id, { hasPassword: Boolean(password), hasKey: Boolean(profile.keyPath) }] as const;
    }));
    setCredentialsById(Object.fromEntries(entries));
  }, [profiles]);

  useEffect(() => {
    void refreshCredentials();
  }, [refreshCredentials]);

  useEffect(() => {
    void refreshProfiles();
  }, [refreshProfiles]);

  useEffect(() => {
    localStorage.setItem(SHOW_SPECIAL_SHARES_STORAGE_KEY, String(showSpecialShares));
  }, [showSpecialShares]);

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
  const deletingShare = confirmation?.kind === 'delete-share';
  const shareToDeleteName = confirmation?.kind === 'delete-share' ? confirmation.shareName : '';
  function openAppSettings() {
    if (view === 'appSettings') {
      setView(settingsReturnView);
      return;
    }
    setSettingsReturnView(view);
    setView('appSettings');
  }
  function selectProfile(profileID: string) {
    setSelectedId(profileID);
    if (view === 'appSettings') setView('shares');
  }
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
    const action = confirmation;
    const isShareDelete = action.kind === 'delete-share';
    setConfirmationBusy(true);
    setConfirmationError('');
    let failed = false;
    try {
      if (action.kind === 'delete-profile') {
        const profile = profiles.find((item) => item.id === action.profileID);
        if (profile) await removeServer(profile);
      } else if (isShareDelete) {
        await deleteSambaShare(action.profileID, action.shareName);
        await runSharesList(action.profileID);
        const message = t('app.shareDeleted', { name: action.shareName });
        notify(message);
        addLog('success', message, action.profileID);
      } else {
        await disconnectProfile(action.profileID);
      }
    } catch (error) {
      failed = true;
      const message = error instanceof Error ? error.message : t('app.actionError');
      setConfirmationError(message);
      notify(message, 'error');
      addLog('error', isShareDelete ? t('app.shareDeleteError') : t('app.actionError'), message);
    } finally {
      setConfirmationBusy(false);
      if (!failed) {
        setConfirmation(null);
        setConfirmationError('');
      }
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

  async function quickConnect(profile: ServerProfile) {
    setSelectedId(profile.id);
    setConnectionError('');
    const credentials = credentialsById[profile.id];
    const usePassword = Boolean(credentials?.hasPassword);
    const auth: SSHAuth = usePassword
      ? { method: 'password', password: '' }
      : { method: 'private-key', privateKeyPath: profile.keyPath ?? '' };
    try {
      const result = usePassword
        ? await connectServerWithSavedPassword(profile.id, toSSHProfile(profile), auth)
        : await connectServer(profile.id, toSSHProfile(profile), auth);
      if (result.requiresPassphrase) {
        setPassphraseTarget({ profile, keyPath: profile.keyPath ?? '' });
        setPassphraseError('');
        return;
      }
      if (!result.connected) throw new Error(t('app.connectionError'));
      markConnected(profile.id);
    } catch (error) {
      const message = error instanceof Error ? error.message : t('app.connectionError');
      setConnectionError(message);
      addLog('error', t('app.connectionError'), message);
      notify(message, 'error');
    }
  }

  async function submitPassphrase(passphrase: string) {
    if (!passphraseTarget || passphraseBusy) return;
    setPassphraseBusy(true);
    setPassphraseError('');
    try {
      const result = await connectServer(passphraseTarget.profile.id, toSSHProfile(passphraseTarget.profile), {
        method: 'private-key',
        privateKeyPath: passphraseTarget.keyPath,
        privateKeyPassphrase: passphrase,
      });
      if (result.requiresPassphrase) {
        setPassphraseError(t('app.passphraseError'));
        return;
      }
      if (!result.connected) throw new Error(t('app.connectionError'));
      const profileID = passphraseTarget.profile.id;
      setPassphraseTarget(null);
      setPassphraseError('');
      markConnected(profileID);
    } catch (error) {
      setPassphraseError(error instanceof Error ? error.message : t('app.passphraseError'));
    } finally {
      setPassphraseBusy(false);
    }
  }

  return (
    <div className="app-shell">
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
                    onClick={() => selectProfile(profile.id)}
                  >
                    <span className="server-item-name">{profile.name}</span>
                    <span className="server-item-host">{profile.host}</span>
                  </button>
                  <div className="server-actions">
                    {connectedIDs.includes(profile.id) ? (
                      <button
                        className="server-action stop"
                        type="button"
                        aria-label={t('app.disconnectProfile', { name: profile.name })}
                        title={t('app.disconnectProfile', { name: profile.name })}
                        onClick={() => {
                          setConfirmationError('');
                          setConfirmation({ kind: 'disconnect', profileID: profile.id });
                        }}
                      >
                        <StopIcon />
                      </button>
                    ) : credentialsById[profile.id]?.hasPassword || credentialsById[profile.id]?.hasKey ? (
                      <button
                        className="server-action"
                        type="button"
                        aria-label={t('app.quickConnect')}
                        title={t('app.quickConnect')}
                        onClick={() => void quickConnect(profile)}
                      >
                        <PlayIcon />
                      </button>
                    ) : null}
                    <button
                      className="server-action danger"
                      type="button"
                      aria-label={t('app.profileRemove', { name: profile.name })}
                      title={t('app.profileRemove', { name: profile.name })}
                      onClick={() => {
                        setConfirmationError('');
                        setConfirmation({ kind: 'delete-profile', profileID: profile.id });
                      }}
                    >
                      <TrashIcon />
                    </button>
                  </div>
                </div>
              ))}
            </div>
          )}
          <div className="sidebar-footer">
            <button className="app-settings-entry" type="button" onClick={openAppSettings}>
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
            <AppSettingsPanel
              onBack={() => setView(settingsReturnView)}
              onDataChanged={() => void refreshProfiles()}
              showSpecialShares={showSpecialShares}
              onShowSpecialSharesChange={setShowSpecialShares}
            />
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
              if (selectedProfile) {
                setConfirmationError('');
                setConfirmation({ kind: 'disconnect', profileID: selectedProfile.id });
              }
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
                  profileID={selectedProfile.id}
                  host={selectedProfile.host}
                  shares={sharesById[selectedProfile.id] ?? []}
                  loading={shareLoadingIDs.includes(selectedProfile.id)}
                  error={shareErrorsById[selectedProfile.id]}
                  showSpecialShares={showSpecialShares}
                  onRefresh={() => void runSharesList(selectedProfile.id)}
                  onCreateShare={() => {
                    setShareDialogError('');
                    setShareDialog({ mode: 'create' });
                  }}
                  onEdit={(share) => {
                    setShareDialogError('');
                    setShareDialog({ mode: 'edit', share });
                  }}
                  onDelete={(share) => {
                    if (!selectedProfile) return;
                    setConfirmationError('');
                    setConfirmation({ kind: 'delete-share', profileID: selectedProfile.id, shareName: share.name });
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
          onPasswordSaved={() => void refreshCredentials()}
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
          title={deletingProfile
            ? t('app.profileDeleteTitle')
            : deletingShare
              ? t('app.shareDeleteTitle')
              : t('app.disconnectTitle')}
          message={deletingProfile
            ? t('app.profileDeleteMessage', { name: confirmationProfile.name, connected: connectedIDs.includes(confirmationProfile.id) ? t('app.profileDeleteConnected') : '' })
            : deletingShare
              ? t('app.shareDeleteMessage', { name: shareToDeleteName })
              : t('app.disconnectMessage', { name: confirmationProfile.name })}
          confirmLabel={deletingProfile
            ? t('app.profileDeleteConfirm')
            : deletingShare
              ? t('app.shareDeleteConfirm')
              : t('app.disconnectConfirm')}
          destructive
          busy={confirmationBusy}
          error={confirmationError}
          onCancel={() => setConfirmation(null)}
          onConfirm={() => void confirmAction()}
        />
      )}
      {passphraseTarget && (
        <PassphraseDialog
          profile={passphraseTarget.profile}
          keyPath={passphraseTarget.keyPath}
          busy={passphraseBusy}
          error={passphraseError}
          onCancel={() => {
            if (passphraseBusy) return;
            setPassphraseTarget(null);
            setPassphraseError('');
          }}
          onSubmit={(passphrase) => void submitPassphrase(passphrase)}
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
