import { useCallback, useEffect, useId, useState, type FormEvent } from 'react';
import { useLanguage } from '../i18n';
import { formatBackendError } from '../lib/backendMessages';
import { sendNativeNotification } from '../lib/notifications';
import type { Group, SambaUser } from '../models/sambaApi';
import type {
  CachedShare,
  QuickMountConnectRequest,
  QuickMountData,
  QuickMountRequest,
} from '../models/tray';
import {
  cleanupHostNetworkSessions,
  getQuickMountData,
  loadQuickMountServerShares,
  quickConnectNetworkDrive,
} from '../trayApi';
import { allowedUsersFor, isNetworkDrive1219Error } from './NetworkDriveCredentials';
import QuickMountFormFields from './QuickMountFormFields';
import { type AuthPromptKind } from './QuickMountServerAuth';
import { useOptionalToast } from './Toast';

type Props = {
  request: QuickMountRequest;
  compact: boolean;
  onClose: () => void;
};

const MANUAL_PROFILE = '__manual__';

export default function QuickMountDialog({ request, compact, onClose }: Props) {
  const { t } = useLanguage();
  const toast = useOptionalToast();
  const titleId = useId();
  const descriptionId = useId();

  const [data, setData] = useState<QuickMountData | null>(null);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState('');
  const [selectedProfileId, setSelectedProfileId] = useState(
    request.profileId || (request.host ? MANUAL_PROFILE : ''),
  );
  const [manualHost, setManualHost] = useState(request.host ?? '');
  const [manualShareMode, setManualShareMode] = useState(false);
  const [shareName, setShareName] = useState(request.shareName ?? '');
  const [driveLetter, setDriveLetter] = useState(request.driveLetter ?? '');
  const [useGuest, setUseGuest] = useState(Boolean(request.guest));
  const [username, setUsername] = useState(request.username ?? '');
  const [password, setPassword] = useState('');
  const [savePassword, setSavePassword] = useState(false);
  const [liveShares, setLiveShares] = useState<CachedShare[] | null>(null);
  const [users, setUsers] = useState<SambaUser[]>([]);
  const [groups, setGroups] = useState<Group[]>([]);
  const [peersLoaded, setPeersLoaded] = useState(false);
  const [sharesLoading, setSharesLoading] = useState(false);
  const [authPrompt, setAuthPrompt] = useState<AuthPromptKind>(null);
  const [hostKeyChanged, setHostKeyChanged] = useState(false);
  const [authError, setAuthError] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [cleaningUp, setCleaningUp] = useState(false);
  const [canCleanup1219, setCanCleanup1219] = useState(false);
  const [error, setError] = useState('');

  const busy = submitting || cleaningUp || sharesLoading;

  const applyShareSelection = useCallback((shares: CachedShare[], preferredShare?: string) => {
    if (shares.length === 0) return;
    const match = preferredShare ? shares.find((s) => s.name === preferredShare) : undefined;
    const target = match ?? shares[0];
    setShareName(target.name);
    if (!request.guest) {
      setUseGuest(Boolean(target.guestOK && !target.validUsers?.trim()));
    }
  }, [request.guest]);

  const fetchServerShares = useCallback(async (
    req: QuickMountConnectRequest,
    preferredShare?: string,
  ) => {
    setSharesLoading(true);
    setAuthError('');
    try {
      const res = await loadQuickMountServerShares(req);
      if (res.requiresTrust) {
        setAuthPrompt('trust');
        setHostKeyChanged(Boolean(res.hostKeyChanged));
        return;
      }
      if (res.requiresPassphrase) {
        setAuthPrompt('passphrase');
        return;
      }
      if (res.requiresPassword) {
        setAuthPrompt('password');
        return;
      }
      if (res.requiresSudo) {
        setAuthPrompt('sudo');
        return;
      }
      setAuthPrompt(null);
      setLiveShares(res.shares ?? []);
      setUsers(res.users ?? []);
      setGroups(res.groups ?? []);
      setPeersLoaded(true);
      setManualShareMode(false);
      applyShareSelection(res.shares ?? [], preferredShare);
    } catch (err) {
      setAuthError(formatBackendError(err, t, t('app.connectionError')));
    } finally {
      setSharesLoading(false);
    }
  }, [applyShareSelection, t]);

  useEffect(() => {
    let active = true;
    setLoading(true);
    setLoadError('');
    void getQuickMountData()
      .then((loaded) => {
        if (!active) return;
        setData(loaded);
        const profiles = loaded.profiles ?? [];
        const matchedProfile =
          profiles.find((p) => p.id === request.profileId) ??
          (request.host ? profiles.find((p) => p.host === request.host) : undefined);

        const initialProfileId = matchedProfile
          ? matchedProfile.id
          : request.host
            ? MANUAL_PROFILE
            : profiles[0]?.id ?? MANUAL_PROFILE;

        setSelectedProfileId(initialProfileId);
        if (matchedProfile) setManualHost(matchedProfile.host);
        else if (request.host) setManualHost(request.host);
        else if (profiles[0]) setManualHost(profiles[0].host);

        const free = loaded.freeDrives ?? [];
        const preferredDrive = request.driveLetter?.toUpperCase() ?? '';
        if (preferredDrive && free.includes(preferredDrive)) setDriveLetter(preferredDrive);
        else if (free.length > 0) setDriveLetter(free[0]);

        if (initialProfileId !== MANUAL_PROFILE) {
          const cached = loaded.sharesByProfile?.[initialProfileId] ?? [];
          if (cached.length > 0) applyShareSelection(cached, request.shareName);
          void fetchServerShares({ profileId: initialProfileId }, request.shareName);
        } else {
          setManualShareMode(true);
        }
      })
      .catch((err: unknown) => {
        if (!active) return;
        setLoadError(formatBackendError(err, t, t('app.quickMountLoadError')));
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [applyShareSelection, fetchServerShares, request, t]);

  const profiles = data?.profiles ?? [];
  const selectedProfile =
    selectedProfileId && selectedProfileId !== MANUAL_PROFILE
      ? profiles.find((p) => p.id === selectedProfileId)
      : undefined;
  const effectiveHost = selectedProfile ? selectedProfile.host : manualHost.trim();
  const cachedShares = selectedProfile
    ? (data?.sharesByProfile?.[selectedProfile.id] ?? [])
    : [];
  const shareOptions = liveShares ?? cachedShares;
  const freeDrives = data?.freeDrives ?? [];
  const activeShare = shareOptions.find((s) => s.name === shareName);
  const allowedUsers = allowedUsersFor(users, groups, activeShare?.validUsers ?? '');
  const allowedUsersKey = allowedUsers.map((u) => u.name).join('\0');

  useEffect(() => {
    if (!peersLoaded) return;
    const names = allowedUsersKey ? allowedUsersKey.split('\0') : [];
    if (names.length === 1) {
      setUsername(names[0]);
      return;
    }
    setUsername((current) => (current && !names.includes(current) ? '' : current));
  }, [peersLoaded, allowedUsersKey]);

  function handleProfileChange(nextId: string) {
    setSelectedProfileId(nextId);
    setError('');
    setAuthError('');
    setCanCleanup1219(false);
    setLiveShares(null);
    setUsers([]);
    setGroups([]);
    setPeersLoaded(false);
    setAuthPrompt(null);
    setUsername('');
    setPassword('');
    setUseGuest(false);
    if (nextId === MANUAL_PROFILE) {
      setManualShareMode(true);
      setShareName('');
      return;
    }
    setManualShareMode(false);
    const profile = profiles.find((p) => p.id === nextId);
    if (profile) {
      setManualHost(profile.host);
      const cached = data?.sharesByProfile?.[profile.id] ?? [];
      if (cached.length > 0) applyShareSelection(cached);
      else setShareName('');
      void fetchServerShares({ profileId: profile.id });
    }
  }

  async function connectDrive() {
    setError('');
    setCanCleanup1219(false);
    if (!effectiveHost) return setError(t('app.quickMountHostRequired'));
    if (!shareName.trim()) return setError(t('app.quickMountShareRequired'));
    if (!driveLetter) return setError(t('app.networkDriveNoDrives'));
    if (!useGuest && !username.trim()) return setError(t('backend.networkDriveUserRequired'));
    if (!useGuest && !password) return setError(t('backend.networkDrivePasswordRequired'));

    setSubmitting(true);
    try {
      await quickConnectNetworkDrive({
        profileId: selectedProfile?.id,
        host: effectiveHost,
        shareName: shareName.trim(),
        driveLetter,
        username: useGuest ? '' : username.trim(),
        password: useGuest ? '' : password,
        savePassword,
        guest: useGuest,
      });
      toast?.notify(t('app.networkDriveAdded', { drive: driveLetter, share: shareName.trim() }));
      sendNativeNotification({
        id: 'network-drive-connected',
        title: t('app.networkDriveAddedTitle'),
        body: t('app.networkDriveAddedBody', { drive: driveLetter, share: shareName.trim() }),
      });
      onClose();
    } catch (err) {
      setCanCleanup1219(isNetworkDrive1219Error(err));
      setError(formatBackendError(err, t, t('app.networkDriveError')));
    } finally {
      setSubmitting(false);
    }
  }

  async function cleanupAndRetry() {
    if (!effectiveHost) return;
    setCleaningUp(true);
    setError('');
    try {
      await cleanupHostNetworkSessions(effectiveHost);
      setCanCleanup1219(false);
      await connectDrive();
    } catch (err) {
      setError(formatBackendError(err, t, t('backend.networkDriveCleanupFailed')));
    } finally {
      setCleaningUp(false);
    }
  }

  function handleSubmit(event: FormEvent) {
    event.preventDefault();
    void connectDrive();
  }

  const card = (
    <section
      className={compact ? 'server-dialog compact-tray-dialog' : 'server-dialog network-dialog'}
      role="dialog"
      aria-modal="true"
      aria-labelledby={titleId}
      aria-describedby={descriptionId}
    >
      <div className="dialog-heading">
        <div>
          <span className="section-label">{t('app.quickMountSection')}</span>
          <h2 id={titleId}>{t('app.networkDriveTitle')}</h2>
        </div>
        {!compact && (
          <button
            className="icon-button close-button"
            type="button"
            onClick={onClose}
            disabled={busy}
            aria-label={t('app.closeDialog')}
          >
            ×
          </button>
        )}
      </div>
      <p id={descriptionId} className="dialog-description">{t('app.quickMountDescription')}</p>
      <form onSubmit={handleSubmit}>
        {loading ? (
          <p className="dialog-description">{t('app.loading')}</p>
        ) : loadError ? (
          <p className="form-error" role="alert">{loadError}</p>
        ) : (
          <>
            <QuickMountFormFields
              profiles={profiles}
              selectedProfileId={selectedProfileId}
              selectedProfile={selectedProfile}
              manualProfileKey={MANUAL_PROFILE}
              manualHost={manualHost}
              manualShareMode={manualShareMode}
              shareName={shareName}
              shareOptions={shareOptions}
              freeDrives={freeDrives}
              driveLetter={driveLetter}
              useGuest={useGuest}
              username={username}
              password={password}
              savePassword={savePassword}
              peersLoaded={peersLoaded}
              allowedUsers={allowedUsers}
              users={users}
              groups={groups}
              sharesLoading={sharesLoading}
              authPrompt={authPrompt}
              hostKeyChanged={hostKeyChanged}
              authError={authError}
              busy={busy}
              onProfileChange={handleProfileChange}
              onRefreshShares={() => selectedProfile && void fetchServerShares({ profileId: selectedProfile.id }, shareName)}
              onManualHostChange={setManualHost}
              onManualShare={() => setManualShareMode(true)}
              onSubmitAuthSecret={(req) => void fetchServerShares(req, shareName)}
              onShareChange={(next) => {
                setShareName(next);
                const matched = shareOptions.find((s) => s.name === next);
                if (matched) setUseGuest(Boolean(matched.guestOK && !matched.validUsers?.trim()));
              }}
              onDriveChange={setDriveLetter}
              onUseGuestChange={setUseGuest}
              onUsernameChange={setUsername}
              onPasswordChange={setPassword}
              onSavePasswordChange={setSavePassword}
            />
            {freeDrives.length === 0 && <p className="form-error" role="alert">{t('app.networkDriveNoDrives')}</p>}
            {error && <p className="form-error" role="alert">{error}</p>}
          </>
        )}
        <div className="dialog-actions">
          <button className="secondary-button" type="button" onClick={onClose} disabled={busy}>{t('app.cancel')}</button>
          {canCleanup1219 && (
            <button className="secondary-button" type="button" onClick={() => void cleanupAndRetry()} disabled={busy}>
              {cleaningUp ? t('app.networkDrive1219Cleaning') : t('app.networkDrive1219Action')}
            </button>
          )}
          <button className="primary-button" type="submit" disabled={busy || loading || Boolean(loadError) || freeDrives.length === 0 || !shareName.trim()}>
            {submitting ? t('app.connecting') : t('app.networkDriveAdd')}
          </button>
        </div>
      </form>
    </section>
  );

  return compact ? (
    <div className="compact-tray-shell">{card}</div>
  ) : (
    <div
      className="dialog-backdrop"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget && !busy) onClose();
      }}
    >
      {card}
    </div>
  );
}
