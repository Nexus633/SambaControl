import { useLanguage } from '../i18n';
import type { Group, SambaUser } from '../models/sambaApi';
import type { CachedShare, QuickMountConnectRequest } from '../models/tray';
import type { ServerProfile } from '../models/serverProfile';
import QuickMountServerAuth, { type AuthPromptKind } from './QuickMountServerAuth';

type Props = {
  profiles: ServerProfile[];
  selectedProfileId: string;
  selectedProfile?: ServerProfile;
  manualProfileKey: string;
  manualHost: string;
  manualShareMode: boolean;
  shareName: string;
  shareOptions: CachedShare[];
  freeDrives: string[];
  driveLetter: string;
  useGuest: boolean;
  username: string;
  password: string;
  savePassword: boolean;
  peersLoaded: boolean;
  allowedUsers: SambaUser[];
  users: SambaUser[];
  groups: Group[];
  sharesLoading: boolean;
  authPrompt: AuthPromptKind;
  hostKeyChanged: boolean;
  authError: string;
  busy: boolean;
  onProfileChange: (id: string) => void;
  onRefreshShares: () => void;
  onManualHostChange: (host: string) => void;
  onManualShare: () => void;
  onSubmitAuthSecret: (req: QuickMountConnectRequest) => void;
  onShareChange: (name: string) => void;
  onDriveChange: (drive: string) => void;
  onUseGuestChange: (guest: boolean) => void;
  onUsernameChange: (user: string) => void;
  onPasswordChange: (pw: string) => void;
  onSavePasswordChange: (save: boolean) => void;
};

export default function QuickMountFormFields(props: Props) {
  const { t } = useLanguage();
  const {
    profiles,
    selectedProfileId,
    selectedProfile,
    manualProfileKey,
    manualHost,
    manualShareMode,
    shareName,
    shareOptions,
    freeDrives,
    driveLetter,
    useGuest,
    username,
    password,
    savePassword,
    peersLoaded,
    allowedUsers,
    sharesLoading,
    authPrompt,
    hostKeyChanged,
    authError,
    busy,
  } = props;

  return (
    <>
      <label className="form-field">
        <span>{t('app.quickMountServer')}</span>
        <div className="quick-mount-inline-row">
          <select value={selectedProfileId} disabled={busy} onChange={(e) => props.onProfileChange(e.target.value)}>
            {profiles.map((profile) => (
              <option key={profile.id} value={profile.id}>{profile.name} ({profile.host})</option>
            ))}
            <option value={manualProfileKey}>{t('app.quickMountManualHost')}</option>
          </select>
          {selectedProfile && (
            <button
              className="secondary-button"
              type="button"
              disabled={busy}
              onClick={props.onRefreshShares}
            >
              {sharesLoading ? t('app.loading') : t('app.quickMountRefreshShares')}
            </button>
          )}
        </div>
      </label>

      {selectedProfileId === manualProfileKey && (
        <label className="form-field">
          <span>{t('app.host')}</span>
          <input value={manualHost} disabled={busy} placeholder="192.168.1.20" onChange={(e) => props.onManualHostChange(e.target.value)} />
        </label>
      )}

      {selectedProfile && !authPrompt && authError && (
        <p className="form-error" role="alert">{authError}</p>
      )}

      {selectedProfile && authPrompt && !manualShareMode && shareOptions.length === 0 ? (
        <QuickMountServerAuth
          kind={authPrompt}
          hostKeyChanged={hostKeyChanged}
          busy={sharesLoading}
          error={authError}
          onManualShare={props.onManualShare}
          onSubmitSecret={(secret) => {
            const req: QuickMountConnectRequest = { profileId: selectedProfile.id };
            if (authPrompt === 'passphrase') req.passphrase = secret;
            else if (authPrompt === 'sudo') req.sudoPassword = secret;
            else req.password = secret;
            props.onSubmitAuthSecret(req);
          }}
        />
      ) : (
        <label className="form-field">
          <span>{t('app.networkDriveShare')}</span>
          {!manualShareMode && shareOptions.length > 0 ? (
            <select value={shareName} disabled={busy} onChange={(e) => props.onShareChange(e.target.value)}>
              {shareOptions.map((share) => (
                <option key={share.name} value={share.name}>{share.name}</option>
              ))}
            </select>
          ) : (
            <input
              value={shareName}
              disabled={busy}
              placeholder={sharesLoading ? t('app.quickMountLoadingShares') : 'media'}
              onChange={(e) => props.onShareChange(e.target.value)}
            />
          )}
        </label>
      )}

      <label className="form-field">
        <span>{t('app.networkDriveDrive')}</span>
        <select value={driveLetter} disabled={busy || freeDrives.length === 0} onChange={(e) => props.onDriveChange(e.target.value)}>
          {freeDrives.map((drive) => <option key={drive} value={drive}>{drive}</option>)}
        </select>
      </label>

      <label className="checkbox-field">
        <input type="checkbox" checked={useGuest} disabled={busy} onChange={(e) => props.onUseGuestChange(e.target.checked)} />
        <span>{t('app.networkDriveGuest')}</span>
      </label>

      {useGuest ? (
        <p className="form-note">{t('app.networkDriveGuestHint')}</p>
      ) : (
        <>
          <label className="form-field">
            <span>{t('app.networkDriveUser')}</span>
            {peersLoaded && allowedUsers.length > 0 ? (
              <select value={username} disabled={busy} onChange={(e) => props.onUsernameChange(e.target.value)}>
                <option value="">{t('app.networkDriveSelectUser')}</option>
                {allowedUsers.map((user) => (
                  <option key={user.name} value={user.name}>{user.name}</option>
                ))}
              </select>
            ) : (
              <input value={username} autoComplete="off" disabled={busy} onChange={(e) => props.onUsernameChange(e.target.value)} />
            )}
          </label>
          <label className="form-field">
            <span>{t('app.networkDrivePassword')}</span>
            <input type="password" value={password} autoFocus={Boolean(username)} autoComplete="new-password" disabled={busy} onChange={(e) => props.onPasswordChange(e.target.value)} />
          </label>
        </>
      )}

      <label className="checkbox-field">
        <input type="checkbox" checked={savePassword} disabled={busy} onChange={(e) => props.onSavePasswordChange(e.target.checked)} />
        <span>{useGuest ? t('app.networkDrivePersistGuest') : t('app.networkDriveSavePassword')}</span>
      </label>
    </>
  );
}
