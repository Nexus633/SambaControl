import { useCallback, useEffect, useState } from 'react';
import { LanguageProvider, useLanguage } from './i18n';
import {
  createSambaShare,
  updateSambaShare,
  deleteSambaShare,
  getAppSettings,
  getServerPassword,
  listServerProfiles,
  recordAppEventWithParams,
  saveAppSettings,
  type Share,
} from './sshApi';
import type { View } from './components/PageHeader';
import ErrorBoundary from './components/ErrorBoundary';
import type { ShareForm } from './components/ShareEditDialog';
import { usePrepareServer } from './usePrepareServer';
import { useProfileActions } from './hooks/useProfileActions';
import { useServerWorkspace } from './hooks/useServerWorkspace';
import { AuditLogProvider, useAuditLog } from './components/AuditLogProvider';
import AppDialogs, { type ConfirmationAction } from './components/AppDialogs';
import AppSettingsPanel from './components/AppSettingsPanel';
import ServerSidebar from './components/ServerSidebar';
import ServerWorkspaceView from './components/ServerWorkspaceView';
import { ToastProvider, useToast } from './components/Toast';
import appIcon from './assets/images/app-icon.png';
import type { ServerProfile } from './models/serverProfile';
import './App.css';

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
  const [showSpecialShares, setShowSpecialShares] = useState(false);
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
      addLog('error', 'log.profilesLoadFailed', message);
    } finally {
      setProfilesLoading(false);
    }
  }, [addLog, t]);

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
    let active = true;
    void getAppSettings()
      .then((saved) => {
        if (active) setShowSpecialShares(Boolean(saved.showSpecialShares));
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, []);

  const handleShowSpecialSharesChange = useCallback((next: boolean) => {
    setShowSpecialShares(next);
    void getAppSettings()
      .then((current) => saveAppSettings({ ...current, showSpecialShares: next }))
      .catch((error: unknown) => {
        const message = error instanceof Error ? error.message : String(error);
        addLog('error', 'log.appSettingsSaveFailed', message);
      });
  }, [addLog]);

  const workspace = useServerWorkspace({
    profiles,
    credentialsById,
    setSelectedId,
    setConnectedIDs,
    setConnectionError,
    notify,
    addLog,
  });

  const { preparingIDs, prepareErrorsById, prepareStepsById, runPrepare, resetPrepareState } = usePrepareServer(
    workspace.setHostFactsById,
    {
      onSuccess: (profileID, facts) => {
        notify(t('app.serverPrepared'));
        addLog('success', 'log.serverPrepareFinished');
        if (facts.ready) {
          void workspace.runSharesList(profileID);
        }
      },
      onError: (message) => {
        notify(message, 'error');
        addLog('error', 'log.serverPrepareFailed', message);
      },
    },
  );

  const selectedConnected = Boolean(selectedProfile && connectedIDs.includes(selectedProfile.id));
  const confirmationProfile = confirmation
    ? profiles.find((profile) => profile.id === confirmation.profileID) ?? null
    : null;
  const onboardingProfile = workspace.onboardingProfileID
    ? profiles.find((profile) => profile.id === workspace.onboardingProfileID) ?? null
    : null;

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
    clearShareData: workspace.clearShareData,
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
        await workspace.runSharesList(action.profileID);
        notify(t('app.shareDeleted', { name: action.shareName }));
        addLog('success', 'log.shareDeleted', action.profileID, { name: action.shareName });
      } else {
        await disconnectProfile(action.profileID);
      }
    } catch (error) {
      failed = true;
      const message = error instanceof Error ? error.message : t('app.actionError');
      setConfirmationError(message);
      notify(message, 'error');
      addLog('error', isShareDelete ? 'log.shareDeleteFailed' : 'log.actionFailed', message);
    } finally {
      setConfirmationBusy(false);
      if (!failed) {
        setConfirmation(null);
        setConfirmationError('');
      }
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
      await workspace.runSharesList(selectedProfile.id);
      const label = mode === 'edit' ? t('app.shareUpdated') : t('app.shareCreated');
      notify(t('app.shareSaved', { label }));
      addLog('success', mode === 'edit' ? 'log.shareUpdated' : 'log.shareCreated', selectedProfile.id);
    } catch (error) {
      const message = error instanceof Error ? error.message : t('app.shareSaveError');
      setShareDialogError(message);
      addLog('error', 'log.shareSaveFailed', message);
    } finally {
      setShareDialogBusy(false);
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
        <ServerSidebar
          profiles={profiles}
          selectedId={selectedId}
          profilesLoading={profilesLoading}
          profilesError={profilesError}
          connectedIDs={connectedIDs}
          credentialsById={credentialsById}
          onAddServer={() => setServerDialogOpen(true)}
          onRetryProfiles={() => void refreshProfiles()}
          onSelectProfile={selectProfile}
          onQuickConnect={(profile) => void workspace.quickConnect(profile)}
          onRequestDisconnect={(profileID) => {
            setConfirmationError('');
            setConfirmation({ kind: 'disconnect', profileID });
          }}
          onRequestDeleteProfile={(profileID) => {
            setConfirmationError('');
            setConfirmation({ kind: 'delete-profile', profileID });
          }}
          onOpenAppSettings={openAppSettings}
        />

        <main className="main-content">
          {view === 'appSettings' ? (
            <AppSettingsPanel
              onBack={() => setView(settingsReturnView)}
              onDataChanged={() => void refreshProfiles()}
              showSpecialShares={showSpecialShares}
              onShowSpecialSharesChange={handleShowSpecialSharesChange}
            />
          ) : (
            <ServerWorkspaceView
              view={view}
              onViewChange={setView}
              selectedProfile={selectedProfile}
              selectedConnected={selectedConnected}
              hostFacts={selectedProfile ? workspace.hostFactsById[selectedProfile.id] : undefined}
              probeError={selectedProfile ? workspace.probeErrorsById[selectedProfile.id] : undefined}
              probing={Boolean(selectedProfile && workspace.probingIDs.includes(selectedProfile.id))}
              preparing={Boolean(selectedProfile && preparingIDs.includes(selectedProfile.id))}
              prepareError={selectedProfile ? prepareErrorsById[selectedProfile.id] : undefined}
              shares={selectedProfile ? workspace.sharesById[selectedProfile.id] ?? [] : []}
              sharesLoading={Boolean(selectedProfile && workspace.shareLoadingIDs.includes(selectedProfile.id))}
              sharesError={selectedProfile ? workspace.shareErrorsById[selectedProfile.id] : undefined}
              showSpecialShares={showSpecialShares}
              connectionError={connectionError}
              storageError={storageError}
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
              onRefreshProbe={() => selectedProfile && void workspace.runHostProbe(selectedProfile.id)}
              onOpenOnboarding={() => {
                if (!selectedProfile) return;
                resetPrepareState(selectedProfile.id);
                workspace.setOnboardingProfileID(selectedProfile.id);
              }}
              onRefreshShares={() => selectedProfile && void workspace.runSharesList(selectedProfile.id)}
              onCreateShare={() => {
                setShareDialogError('');
                setShareDialog({ mode: 'create' });
              }}
              onEditShare={(share) => {
                setShareDialogError('');
                setShareDialog({ mode: 'edit', share });
              }}
              onDeleteShare={(share) => {
                if (!selectedProfile) return;
                setConfirmationError('');
                setConfirmation({ kind: 'delete-share', profileID: selectedProfile.id, shareName: share.name });
              }}
            />
          )}
          <footer className="workspace-footer">
            <span>SAMBA CONTROL</span>
            <span>{t('app.footerHint')}</span>
          </footer>
        </main>
      </div>

      <AppDialogs
        serverDialogOpen={serverDialogOpen}
        onCloseServerDialog={() => setServerDialogOpen(false)}
        onSaveProfile={saveServerProfile}
        connectDialogOpen={connectDialogOpen}
        selectedProfile={selectedProfile}
        onCloseConnectDialog={() => setConnectDialogOpen(false)}
        onConnected={workspace.markConnected}
        onPasswordSaved={() => void refreshCredentials()}
        shareDialog={shareDialog}
        shareDialogBusy={shareDialogBusy}
        shareDialogError={shareDialogError}
        onCloseShareDialog={() => {
          if (!shareDialogBusy) setShareDialog(null);
        }}
        onSubmitShare={(form) => void handleSaveShare(form)}
        confirmation={confirmation}
        confirmationProfile={confirmationProfile}
        connectedIDs={connectedIDs}
        confirmationBusy={confirmationBusy}
        confirmationError={confirmationError}
        onCancelConfirmation={() => setConfirmation(null)}
        onConfirmAction={() => void confirmAction()}
        passphraseTarget={workspace.passphraseTarget}
        passphraseBusy={workspace.passphraseBusy}
        passphraseError={workspace.passphraseError}
        onCancelPassphrase={() => {
          if (workspace.passphraseBusy) return;
          workspace.setPassphraseTarget(null);
          workspace.setPassphraseError('');
        }}
        onSubmitPassphrase={(passphrase) => void workspace.submitPassphrase(passphrase)}
        onboardingProfile={onboardingProfile}
        onboardingFacts={onboardingProfile ? workspace.hostFactsById[onboardingProfile.id] : undefined}
        onboardingSteps={onboardingProfile ? prepareStepsById[onboardingProfile.id] : undefined}
        onboardingPreparing={Boolean(onboardingProfile && preparingIDs.includes(onboardingProfile.id))}
        onboardingError={onboardingProfile ? prepareErrorsById[onboardingProfile.id] : undefined}
        onRunOnboarding={() => onboardingProfile && void runPrepare(onboardingProfile.id)}
        onCloseOnboarding={() => workspace.setOnboardingProfileID(null)}
      />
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
            void recordAppEventWithParams(entry.level === 'error' ? 'error' : 'info', entry.message, entry.detail ?? '', entry.params).catch(() => undefined);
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
