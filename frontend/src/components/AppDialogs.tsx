import { useLanguage } from '../i18n';
import type { ServerProfile } from '../models/serverProfile';
import type { HostFacts, Share } from '../sshApi';
import type { PrepareStepsMap } from '../usePrepareServer';
import ConfirmDialog from './ConfirmDialog';
import HostKeyDialog from './HostKeyDialog';
import type { PendingHostKey } from './HostKeyConfirmation';
import PassphraseDialog from './PassphraseDialog';
import ServerOnboardingDialog from './ServerOnboardingDialog';
import ServerProfileDialog, { type ProfilePasswordAction } from './ServerProfileDialog';
import ShareEditDialog, { type ShareForm } from './ShareEditDialog';
import SSHConnectionDialog from './SSHConnectionDialog';
import SudoPasswordDialog from './SudoPasswordDialog';
import UnsavedChangesDialog from './UnsavedChangesDialog';

export type ConfirmationAction =
  | { kind: 'delete-profile'; profileID: string }
  | { kind: 'disconnect'; profileID: string }
  | { kind: 'delete-share'; profileID: string; shareName: string };

type PassphrasePrompt = {
  target: { profile: ServerProfile; keyPath: string } | null;
  busy: boolean;
  error: string;
  onCancel: () => void;
  onSubmit: (passphrase: string) => void;
};

type HostKeyPrompt = {
  target: { profile: ServerProfile; pending: PendingHostKey } | null;
  busy: boolean;
  error: string;
  onCancel: () => void;
  onConfirm: () => void;
};

type SudoPrompt = {
  target: ServerProfile | null;
  busy: boolean;
  error: string;
  onCancel: () => void;
  onSubmit: (password: string) => void;
};

type Props = {
  profileDialog: { mode: 'create' } | { mode: 'edit'; profile: ServerProfile } | null;
  profileHasSavedPassword: boolean;
  profileIsConnected: boolean;
  onCloseServerDialog: () => void;
  onSaveProfile: (profile: ServerProfile, passwordAction: ProfilePasswordAction) => Promise<boolean>;
  connectDialogOpen: boolean;
  selectedProfile: ServerProfile | null;
  onCloseConnectDialog: () => void;
  onConnected: (profileID: string) => void;
  onPasswordSaved: () => void;
  shareDialog: { mode: 'create' | 'edit'; share?: Share } | null;
  shareDialogBusy: boolean;
  shareDialogError: string;
  onCloseShareDialog: () => void;
  onSubmitShare: (form: ShareForm) => void;
  confirmation: ConfirmationAction | null;
  confirmationProfile: ServerProfile | null;
  connectedIDs: string[];
  confirmationBusy: boolean;
  confirmationError: string;
  onCancelConfirmation: () => void;
  onConfirmAction: () => void;
  passphrasePrompt: PassphrasePrompt;
  hostKeyPrompt: HostKeyPrompt;
  sudoPrompt: SudoPrompt;
  onboardingProfile: ServerProfile | null;
  onboardingFacts?: HostFacts;
  onboardingSteps?: PrepareStepsMap;
  onboardingPreparing: boolean;
  onboardingError?: string;
  onRunOnboarding: () => void;
  onCloseOnboarding: () => void;
  unsavedPrompt?: {
    open: boolean;
    busy: boolean;
    onCancel: () => void;
    onDiscard: () => void;
    onSaveAndContinue: () => void;
  };
};

export default function AppDialogs({
  profileDialog,
  profileHasSavedPassword,
  profileIsConnected,
  onCloseServerDialog,
  onSaveProfile,
  connectDialogOpen,
  selectedProfile,
  onCloseConnectDialog,
  onConnected,
  onPasswordSaved,
  shareDialog,
  shareDialogBusy,
  shareDialogError,
  onCloseShareDialog,
  onSubmitShare,
  confirmation,
  confirmationProfile,
  connectedIDs,
  confirmationBusy,
  confirmationError,
  onCancelConfirmation,
  onConfirmAction,
  passphrasePrompt,
  hostKeyPrompt,
  sudoPrompt,
  onboardingProfile,
  onboardingFacts,
  onboardingSteps,
  onboardingPreparing,
  onboardingError,
  onRunOnboarding,
  onCloseOnboarding,
  unsavedPrompt,
}: Props) {
  const { t } = useLanguage();
  const deletingProfile = confirmation?.kind === 'delete-profile';
  const deletingShare = confirmation?.kind === 'delete-share';
  const shareToDeleteName = confirmation?.kind === 'delete-share' ? confirmation.shareName : '';

  return (
    <>
      {profileDialog && (
        <ServerProfileDialog
          initial={profileDialog.mode === 'edit' ? profileDialog.profile : undefined}
          hasSavedPassword={profileHasSavedPassword}
          isConnected={profileIsConnected}
          onClose={onCloseServerDialog}
          onSave={onSaveProfile}
        />
      )}
      {connectDialogOpen && selectedProfile && (
        <SSHConnectionDialog
          profile={selectedProfile}
          onClose={onCloseConnectDialog}
          onConnected={onConnected}
          onPasswordSaved={onPasswordSaved}
        />
      )}
      {shareDialog && selectedProfile && (
        <ShareEditDialog
          profileID={selectedProfile.id}
          mode={shareDialog.mode}
          initial={shareDialog.share}
          busy={shareDialogBusy}
          error={shareDialogError}
          onCancel={onCloseShareDialog}
          onSubmit={onSubmitShare}
        />
      )}
      {confirmation && confirmationProfile && (
        <ConfirmDialog
          title={deletingProfile ? t('app.profileDeleteTitle') : deletingShare ? t('app.shareDeleteTitle') : t('app.disconnectTitle')}
          message={deletingProfile
            ? t('app.profileDeleteMessage', { name: confirmationProfile.name, connected: connectedIDs.includes(confirmationProfile.id) ? t('app.profileDeleteConnected') : '' })
            : deletingShare
              ? t('app.shareDeleteMessage', { name: shareToDeleteName })
              : t('app.disconnectMessage', { name: confirmationProfile.name })}
          confirmLabel={deletingProfile ? t('app.profileDeleteConfirm') : deletingShare ? t('app.shareDeleteConfirm') : t('app.disconnectConfirm')}
          destructive
          busy={confirmationBusy}
          error={confirmationError}
          onCancel={onCancelConfirmation}
          onConfirm={onConfirmAction}
        />
      )}
      {passphrasePrompt.target && (
        <PassphraseDialog
          profile={passphrasePrompt.target.profile}
          keyPath={passphrasePrompt.target.keyPath}
          busy={passphrasePrompt.busy}
          error={passphrasePrompt.error}
          onCancel={passphrasePrompt.onCancel}
          onSubmit={passphrasePrompt.onSubmit}
        />
      )}
      {hostKeyPrompt.target && (
        <HostKeyDialog
          profile={hostKeyPrompt.target.profile}
          pending={hostKeyPrompt.target.pending}
          busy={hostKeyPrompt.busy}
          error={hostKeyPrompt.error}
          onCancel={hostKeyPrompt.onCancel}
          onConfirm={hostKeyPrompt.onConfirm}
        />
      )}
      {sudoPrompt.target && (
        <SudoPasswordDialog
          profile={sudoPrompt.target}
          busy={sudoPrompt.busy}
          error={sudoPrompt.error}
          onCancel={sudoPrompt.onCancel}
          onSubmit={sudoPrompt.onSubmit}
        />
      )}
      {onboardingProfile && (
        <ServerOnboardingDialog
          profile={onboardingProfile}
          facts={onboardingFacts}
          steps={onboardingSteps}
          preparing={onboardingPreparing}
          prepareError={onboardingError}
          onRunPrepare={onRunOnboarding}
          onClose={onCloseOnboarding}
        />
      )}
      {unsavedPrompt?.open && (
        <UnsavedChangesDialog
          busy={unsavedPrompt.busy}
          onCancel={unsavedPrompt.onCancel}
          onDiscard={unsavedPrompt.onDiscard}
          onSaveAndContinue={unsavedPrompt.onSaveAndContinue}
        />
      )}
    </>
  );
}
