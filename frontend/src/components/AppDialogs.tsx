import { useLanguage } from '../i18n';
import type { ServerProfile } from '../models/serverProfile';
import type { HostFacts, Share } from '../sshApi';
import type { PrepareStepsMap } from '../usePrepareServer';
import ConfirmDialog from './ConfirmDialog';
import PassphraseDialog from './PassphraseDialog';
import ServerOnboardingDialog from './ServerOnboardingDialog';
import ServerProfileDialog from './ServerProfileDialog';
import ShareEditDialog, { type ShareForm } from './ShareEditDialog';
import SSHConnectionDialog from './SSHConnectionDialog';

export type ConfirmationAction =
  | { kind: 'delete-profile'; profileID: string }
  | { kind: 'disconnect'; profileID: string }
  | { kind: 'delete-share'; profileID: string; shareName: string };

type Props = {
  serverDialogOpen: boolean;
  onCloseServerDialog: () => void;
  onSaveProfile: (profile: ServerProfile) => Promise<boolean>;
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
  passphraseTarget: { profile: ServerProfile; keyPath: string } | null;
  passphraseBusy: boolean;
  passphraseError: string;
  onCancelPassphrase: () => void;
  onSubmitPassphrase: (passphrase: string) => void;
  onboardingProfile: ServerProfile | null;
  onboardingFacts?: HostFacts;
  onboardingSteps?: PrepareStepsMap;
  onboardingPreparing: boolean;
  onboardingError?: string;
  onRunOnboarding: () => void;
  onCloseOnboarding: () => void;
};

export default function AppDialogs({
  serverDialogOpen,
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
  passphraseTarget,
  passphraseBusy,
  passphraseError,
  onCancelPassphrase,
  onSubmitPassphrase,
  onboardingProfile,
  onboardingFacts,
  onboardingSteps,
  onboardingPreparing,
  onboardingError,
  onRunOnboarding,
  onCloseOnboarding,
}: Props) {
  const { t } = useLanguage();
  const deletingProfile = confirmation?.kind === 'delete-profile';
  const deletingShare = confirmation?.kind === 'delete-share';
  const shareToDeleteName = confirmation?.kind === 'delete-share' ? confirmation.shareName : '';

  return (
    <>
      {serverDialogOpen && (
        <ServerProfileDialog onClose={onCloseServerDialog} onSave={onSaveProfile} />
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
      {passphraseTarget && (
        <PassphraseDialog
          profile={passphraseTarget.profile}
          keyPath={passphraseTarget.keyPath}
          busy={passphraseBusy}
          error={passphraseError}
          onCancel={onCancelPassphrase}
          onSubmit={onSubmitPassphrase}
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
    </>
  );
}
