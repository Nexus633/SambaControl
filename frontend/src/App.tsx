import { useCallback, useEffect, useState } from 'react';
import { LanguageProvider, useLanguage } from './i18n';
import { formatBackendError } from './lib/backendMessages';
import {
  createSambaShare,
  updateSambaShare,
  deleteSambaShare,
  getServerPassword,
  listServerProfiles,
  recordAppEventWithParams,
  type Share,
} from './sshApi';
import type { View } from './components/PageHeader';
import ErrorBoundary from './components/ErrorBoundary';
import type { ShareForm } from './components/ShareEditDialog';
import { useAppPreferences } from './hooks/useAppPreferences';
import { useAppUpdater } from './hooks/useAppUpdater';
import { useMCPBridge } from './hooks/useMCPBridge';
import { useProfileActions } from './hooks/useProfileActions';
import { useServerWorkspace } from './hooks/useServerWorkspace';
import { useUnsavedChangesGuard } from './hooks/useUnsavedChangesGuard';
import { AuditLogProvider, useAuditLog } from './components/AuditLogProvider';
import AppDialogs, { type ConfirmationAction } from './components/AppDialogs';
import AppSettingsPanel from './components/AppSettingsPanel';
import AppTopbar from './components/AppTopbar';
import ServerSidebar from './components/ServerSidebar';
import ServerWorkspaceView from './components/ServerWorkspaceView';
import { ToastProvider, useToast } from './components/Toast';
import TrayOverlayHost from './components/TrayOverlayHost';
import UpdateBanner from './components/UpdateBanner';
import type { ServerProfile } from './models/serverProfile';
import './App.css';

function AppWorkspace() {
  const { t } = useLanguage();
  const [profiles, setProfiles] = useState<ServerProfile[]>([]);
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [profilesLoading, setProfilesLoading] = useState(true);
  const [profilesError, setProfilesError] = useState('');
  const [credentialsById, setCredentialsById] = useState<Record<string, { hasPassword: boolean; hasKey: boolean; hasAgent?: boolean }>>({});
  const [profileDialog, setProfileDialog] = useState<{ mode: 'create' } | { mode: 'edit'; profile: ServerProfile } | null>(null);
  const [connectDialogOpen, setConnectDialogOpen] = useState(false);
  const [connectedIDs, setConnectedIDs] = useState<string[]>([]);
  const [storageError, setStorageError] = useState('');
  const [connectionError, setConnectionError] = useState('');
  const [confirmation, setConfirmation] = useState<ConfirmationAction | null>(null);
  const [confirmationBusy, setConfirmationBusy] = useState(false);
  const [confirmationError, setConfirmationError] = useState('');
  const [shareDialog, setShareDialog] = useState<{ mode: 'create' | 'edit'; share?: Share } | null>(null);
  const [shareDialogBusy, setShareDialogBusy] = useState(false);
  const [shareDialogError, setShareDialogError] = useState('');
  const [view, setView] = useState<View>('system');
  const [settingsReturnView, setSettingsReturnView] = useState<View>('system');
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
      const message = formatBackendError(error, t, t('app.profilesLoadError'));
      setProfilesError(message);
      addLog('error', 'log.profilesLoadFailed', message);
    } finally {
      setProfilesLoading(false);
    }
  }, [addLog, t]);

  const refreshCredentials = useCallback(async () => {
    const entries = await Promise.all(profiles.map(async (profile) => {
      const password = await getServerPassword(profile.id).catch(() => '');
      return [profile.id, { hasPassword: Boolean(password), hasKey: Boolean(profile.keyPath), hasAgent: Boolean(profile.useSshAgent) }] as const;
    }));
    setCredentialsById(Object.fromEntries(entries));
  }, [profiles]);

  useEffect(() => {
    void refreshCredentials();
  }, [refreshCredentials]);

  useEffect(() => {
    void refreshProfiles();
  }, [refreshProfiles]);

  const preferences = useAppPreferences(addLog);
  const unsavedGuard = useUnsavedChangesGuard();
  const updater = useAppUpdater({
    autoCheckUpdates: preferences.autoCheckUpdates,
    preferencesLoaded: preferences.loaded,
    notify,
  });

  const workspace = useServerWorkspace({
    profiles,
    credentialsById,
    setSelectedId,
    setConnectedIDs,
    setConnectionError,
    notify,
    addLog,
  });

  const selectedConnected = Boolean(selectedProfile && connectedIDs.includes(selectedProfile.id));
  const mcpStatus = useMCPBridge({ selectedProfileId: selectedProfile?.id ?? null, selectedConnected, refreshProfiles, refreshShares: workspace.runSharesList, refreshProbe: workspace.refreshHostProbe, refreshAppSettings: preferences.reloadPreferences });
  const mcpConnectedNames = profiles
    .filter((profile) => mcpStatus.mcpConnectedIDs.includes(profile.id))
    .map((profile) => profile.name || profile.host);
  const confirmationProfile = confirmation
    ? profiles.find((profile) => profile.id === confirmation.profileID) ?? null
    : null;
  const onboardingProfile = workspace.onboardingProfileID
    ? profiles.find((profile) => profile.id === workspace.onboardingProfileID) ?? null
    : null;

  function openAppSettings() {
    unsavedGuard.guardAction(() => {
      if (view === 'appSettings') {
        setView(settingsReturnView);
        return;
      }
      setSettingsReturnView(view);
      setView('appSettings');
    });
  }

  function selectProfile(profileID: string) {
    if (profileID === selectedId && view !== 'appSettings') return;
    unsavedGuard.guardAction(() => {
      setSelectedId(profileID);
      if (view === 'appSettings' || !connectedIDs.includes(profileID)) setView('system');
    });
  }

  function requestDisconnect(profileID: string) {
    unsavedGuard.guardAction(() => {
      setConfirmationError('');
      setConfirmation({ kind: 'disconnect', profileID });
    });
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
    refreshCredentials,
    clearShareData: (profileID) => {
      workspace.clearShareData(profileID);
      if (selectedId === profileID) {
        setShareDialog(null);
        setShareDialogError('');
        setView((current) => (current === 'appSettings' ? current : 'system'));
      }
    },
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
      const message = formatBackendError(error, t, t('app.actionError'));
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
      const isEdit = mode === 'edit' && Boolean(shareDialog?.share);
      const saveShare = isEdit ? updateSambaShare : createSambaShare;
      const targetName = isEdit && shareDialog?.share ? shareDialog.share.name : form.name;
      await saveShare(selectedProfile.id, targetName, form.path, form.comment, form.readOnly, form.validUsers, form.options);
      setShareDialog(null);
      await workspace.runSharesList(selectedProfile.id);
      const label = mode === 'edit' ? t('app.shareUpdated') : t('app.shareCreated');
      notify(t('app.shareSaved', { label }));
      addLog('success', mode === 'edit' ? 'log.shareUpdated' : 'log.shareCreated', selectedProfile.id);
    } catch (error) {
      const message = formatBackendError(error, t, t('app.shareSaveError'));
      setShareDialogError(message);
      addLog('error', 'log.shareSaveFailed', message);
    } finally {
      setShareDialogBusy(false);
    }
  }

  return (
    <div className="app-shell">
      <AppTopbar
        selectedConnected={selectedConnected}
        mcpActive={Boolean(preferences.mcpEnabled && mcpStatus.mcpActive)}
        mcpConnectedNames={preferences.mcpEnabled ? mcpConnectedNames : []}
      />

      <div className="workspace">
        <ServerSidebar
          profiles={profiles}
          selectedId={selectedId}
          profilesLoading={profilesLoading}
          profilesError={profilesError}
          connectedIDs={connectedIDs}
          mcpConnectedIDs={preferences.mcpEnabled ? mcpStatus.mcpConnectedIDs : []}
          credentialsById={credentialsById}
          onAddServer={() => setProfileDialog({ mode: 'create' })}
          onRetryProfiles={() => void refreshProfiles()}
          onSelectProfile={selectProfile}
          onQuickConnect={(profile) => void workspace.quickConnect(profile)}
          onEditProfile={(profile) => setProfileDialog({ mode: 'edit', profile })}
          onRequestDisconnect={requestDisconnect}
          onRequestDeleteProfile={(profileID) => {
            setConfirmationError('');
            setConfirmation({ kind: 'delete-profile', profileID });
          }}
          onOpenAppSettings={openAppSettings}
        />

        <main className="main-content">
          {updater.bannerVisible && updater.status && (
            <UpdateBanner
              status={updater.status}
              installing={updater.installing}
              onRestartAndUpdate={() => void updater.installAndRestart()}
              onDismiss={updater.dismissBanner}
            />
          )}
          {view === 'appSettings' ? (
            <AppSettingsPanel
              onBack={() => unsavedGuard.guardAction(() => setView(settingsReturnView))}
              onDataChanged={() => void refreshProfiles()}
              preferences={preferences}
              onRegisterUnsavedGuard={unsavedGuard.registerGuard}
              updater={updater}
            />
          ) : (
            <ServerWorkspaceView
              view={view}
              onViewChange={(nextView) => unsavedGuard.guardAction(() => setView(nextView))}
              selectedProfile={selectedProfile}
              selectedConnected={selectedConnected}
              hostFacts={selectedProfile ? workspace.hostFactsById[selectedProfile.id] : undefined}
              probeError={selectedProfile ? workspace.probeErrorsById[selectedProfile.id] : undefined}
              probing={Boolean(selectedProfile && workspace.probingIDs.includes(selectedProfile.id))}
              preparing={Boolean(selectedProfile && workspace.preparingIDs.includes(selectedProfile.id))}
              prepareError={selectedProfile ? workspace.prepareErrorsById[selectedProfile.id] : undefined}
              shares={selectedProfile ? workspace.sharesById[selectedProfile.id] ?? [] : []}
              sharesLoading={Boolean(selectedProfile && workspace.shareLoadingIDs.includes(selectedProfile.id))}
              sharesError={selectedProfile ? workspace.shareErrorsById[selectedProfile.id] : undefined}
              showSpecialShares={preferences.showSpecialShares}
              storageFormat={{
                system: preferences.storageUnitSystem,
                scale: preferences.storageUnitScale,
              }}
              connectionError={connectionError}
              storageError={storageError}
              onConnect={() => {
                setConnectionError('');
                setConnectDialogOpen(true);
              }}
              onDisconnect={() => selectedProfile && requestDisconnect(selectedProfile.id)}
              onRefreshProbe={() => selectedProfile && void workspace.refreshHostProbe(selectedProfile.id)}
              onRequestSudo={() => selectedProfile && workspace.openSudoPrompt(selectedProfile)}
              onOpenOnboarding={() => selectedProfile && workspace.openOnboarding(selectedProfile.id)}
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
              onRegisterUnsavedGuard={unsavedGuard.registerGuard}
              onGuardAction={unsavedGuard.guardAction}
            />
          )}
          <footer className="workspace-footer">
            <span>SAMBA CONTROL</span>
            <span>{t('app.footerHint')}</span>
          </footer>
        </main>
      </div>

      <AppDialogs
        profileDialog={profileDialog}
        profileHasSavedPassword={Boolean(profileDialog?.mode === 'edit' && credentialsById[profileDialog.profile.id]?.hasPassword)}
        profileIsConnected={Boolean(profileDialog?.mode === 'edit' && connectedIDs.includes(profileDialog.profile.id))}
        onCloseServerDialog={() => setProfileDialog(null)}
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
        passphrasePrompt={workspace.passphrasePrompt}
        hostKeyPrompt={workspace.hostKeyPrompt}
        sudoPrompt={workspace.sudoPrompt}
        onboardingProfile={onboardingProfile}
        onboardingFacts={onboardingProfile ? workspace.hostFactsById[onboardingProfile.id] : undefined}
        onboardingSteps={onboardingProfile ? workspace.prepareStepsById[onboardingProfile.id] : undefined}
        onboardingPreparing={Boolean(onboardingProfile && workspace.preparingIDs.includes(onboardingProfile.id))}
        onboardingError={onboardingProfile ? workspace.prepareErrorsById[onboardingProfile.id] : undefined}
        onRunOnboarding={() => onboardingProfile && void workspace.runPrepare(onboardingProfile.id)}
        onCloseOnboarding={() => workspace.setOnboardingProfileID(null)}
        unsavedPrompt={unsavedGuard.promptProps}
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
          <TrayOverlayHost><AppWorkspace /></TrayOverlayHost>
        </AuditLogProvider>
      </ToastProvider>
    </ErrorBoundary>
  );
}

export default function App() {
  return <LanguageProvider><LocalizedApp /></LanguageProvider>;
}
