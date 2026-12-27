import { useCallback, useState, type Dispatch, type SetStateAction } from 'react';
import { useLanguage } from '../i18n';
import { formatBackendError } from '../lib/backendMessages';
import type { AuditLevel } from '../components/AuditLogProvider';
import type { PendingHostKey } from '../components/HostKeyConfirmation';
import type { ToastTone } from '../components/Toast';
import { toSSHProfile, type ServerProfile } from '../models/serverProfile';
import {
  connectServer,
  connectServerWithSavedPassword,
  listShares,
  probeServer,
  replaceServerHostKey,
  trustServerHostKey,
  type HostFacts,
  type Share,
  type SSHAuth,
  type SSHConnectResult,
} from '../sshApi';

type HostKeyTarget = {
  profile: ServerProfile;
  auth: SSHAuth;
  useSavedPassword: boolean;
  pending: PendingHostKey;
};

type Deps = {
  profiles: ServerProfile[];
  credentialsById: Record<string, { hasPassword: boolean; hasKey: boolean }>;
  setSelectedId: Dispatch<SetStateAction<string | null>>;
  setConnectedIDs: Dispatch<SetStateAction<string[]>>;
  setConnectionError: Dispatch<SetStateAction<string>>;
  notify: (message: string, tone?: ToastTone) => void;
  addLog: (level: AuditLevel, message: string, detail?: string, params?: Record<string, string>) => void;
};

export function useServerWorkspace({
  profiles,
  credentialsById,
  setSelectedId,
  setConnectedIDs,
  setConnectionError,
  notify,
  addLog,
}: Deps) {
  const { t } = useLanguage();
  const [hostFactsById, setHostFactsById] = useState<Record<string, HostFacts>>({});
  const [probeErrorsById, setProbeErrorsById] = useState<Record<string, string>>({});
  const [probingIDs, setProbingIDs] = useState<string[]>([]);
  const [sharesById, setSharesById] = useState<Record<string, Share[]>>({});
  const [shareErrorsById, setShareErrorsById] = useState<Record<string, string>>({});
  const [shareLoadingIDs, setShareLoadingIDs] = useState<string[]>([]);
  const [onboardingProfileID, setOnboardingProfileID] = useState<string | null>(null);
  const [passphraseTarget, setPassphraseTarget] = useState<{ profile: ServerProfile; keyPath: string } | null>(null);
  const [passphraseBusy, setPassphraseBusy] = useState(false);
  const [passphraseError, setPassphraseError] = useState('');
  const [hostKeyTarget, setHostKeyTarget] = useState<HostKeyTarget | null>(null);
  const [hostKeyBusy, setHostKeyBusy] = useState(false);
  const [hostKeyError, setHostKeyError] = useState('');

  const clearShareData = useCallback((profileID: string) => {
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
    setOnboardingProfileID((current) => (current === profileID ? null : current));
  }, []);

  const runHostProbe = useCallback(async (profileID: string): Promise<HostFacts | null> => {
    setProbingIDs((current) => current.includes(profileID) ? current : [...current, profileID]);
    setProbeErrorsById((current) => ({ ...current, [profileID]: '' }));
    try {
      const facts = await probeServer(profileID);
      setHostFactsById((current) => ({ ...current, [profileID]: facts }));
      return facts;
    } catch (error) {
      const message = formatBackendError(error, t, t('app.hostProbeError'));
      setProbeErrorsById((current) => ({ ...current, [profileID]: message }));
      addLog('error', 'log.hostProbeFailed', message);
      return null;
    } finally {
      setProbingIDs((current) => current.filter((id) => id !== profileID));
    }
  }, [addLog, t]);

  const runSharesList = useCallback(async (profileID: string) => {
    setShareLoadingIDs((current) => current.includes(profileID) ? current : [...current, profileID]);
    setShareErrorsById((current) => ({ ...current, [profileID]: '' }));
    try {
      const shares = await listShares(profileID);
      setSharesById((current) => ({ ...current, [profileID]: shares }));
    } catch (error) {
      const message = formatBackendError(error, t, t('app.sharesLoadError'));
      setShareErrorsById((current) => ({
        ...current,
        [profileID]: message,
      }));
      addLog('error', 'log.sharesLoadFailed', message);
    } finally {
      setShareLoadingIDs((current) => current.filter((id) => id !== profileID));
    }
  }, [addLog, t]);

  const markConnected = useCallback((profileID: string) => {
    setConnectedIDs((current) => current.includes(profileID) ? current : [...current, profileID]);
    setConnectionError('');
    const profile = profiles.find((item) => item.id === profileID);
    addLog('info', 'log.connectionMadeHost', undefined, { host: profile?.host ?? profileID });
    void runHostProbe(profileID).then((facts) => {
      if (!facts) return;
      if (facts.ready) {
        void runSharesList(profileID);
      } else {
        setOnboardingProfileID(profileID);
      }
    });
  }, [addLog, profiles, runHostProbe, runSharesList, setConnectedIDs, setConnectionError]);

  function toPendingHostKey(result: SSHConnectResult, useSavedPassword: boolean): PendingHostKey {
    if (!result.fingerprint || !result.publicKey) {
      throw new Error(result.hostKeyChanged ? t('app.hostKeyChanged') : t('app.hostKeyUnknown'));
    }
    return {
      fingerprint: result.fingerprint,
      previousFingerprints: result.previousFingerprints,
      publicKey: result.publicKey,
      changed: Boolean(result.hostKeyChanged),
      useSavedPassword,
    };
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
      if (result.requiresTrust || result.hostKeyChanged) {
        setHostKeyTarget({ profile, auth, useSavedPassword: usePassword, pending: toPendingHostKey(result, usePassword) });
        setHostKeyError('');
        return;
      }
      if (result.requiresPassphrase) {
        setPassphraseTarget({ profile, keyPath: profile.keyPath ?? '' });
        setPassphraseError('');
        return;
      }
      if (!result.connected) throw new Error(t('app.connectionError'));
      markConnected(profile.id);
    } catch (error) {
      const message = formatBackendError(error, t, t('app.connectionError'));
      setConnectionError(message);
      addLog('error', 'log.connectionError', message);
      notify(message, 'error');
    }
  }

  async function submitPassphrase(passphrase: string) {
    if (!passphraseTarget || passphraseBusy) return;
    setPassphraseBusy(true);
    setPassphraseError('');
    const auth: SSHAuth = {
      method: 'private-key',
      privateKeyPath: passphraseTarget.keyPath,
      privateKeyPassphrase: passphrase,
    };
    try {
      const result = await connectServer(passphraseTarget.profile.id, toSSHProfile(passphraseTarget.profile), auth);
      if (result.requiresTrust || result.hostKeyChanged) {
        setHostKeyTarget({ profile: passphraseTarget.profile, auth, useSavedPassword: false, pending: toPendingHostKey(result, false) });
        setHostKeyError('');
        setPassphraseTarget(null);
        return;
      }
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
      setPassphraseError(formatBackendError(error, t, t('app.passphraseError')));
    } finally {
      setPassphraseBusy(false);
    }
  }

  async function confirmHostKey() {
    if (!hostKeyTarget || hostKeyBusy) return;
    setHostKeyBusy(true);
    setHostKeyError('');
    const { profile, auth, useSavedPassword, pending } = hostKeyTarget;
    const sshProfile = toSSHProfile(profile);
    try {
      if (pending.changed) {
        await replaceServerHostKey(sshProfile, pending.publicKey);
      } else {
        await trustServerHostKey(sshProfile, pending.publicKey);
      }
      const result = useSavedPassword
        ? await connectServerWithSavedPassword(profile.id, sshProfile, auth)
        : await connectServer(profile.id, sshProfile, auth);
      if (result.requiresTrust || result.hostKeyChanged) {
        setHostKeyTarget({ profile, auth, useSavedPassword, pending: toPendingHostKey(result, useSavedPassword) });
        return;
      }
      if (result.requiresPassphrase) {
        setHostKeyTarget(null);
        setPassphraseTarget({ profile, keyPath: profile.keyPath ?? '' });
        setPassphraseError('');
        return;
      }
      if (!result.connected) throw new Error(t('app.connectionError'));
      setHostKeyTarget(null);
      setHostKeyError('');
      markConnected(profile.id);
    } catch (error) {
      setHostKeyError(formatBackendError(error, t, t('app.connectionError')));
    } finally {
      setHostKeyBusy(false);
    }
  }

  return {
    hostFactsById,
    setHostFactsById,
    probeErrorsById,
    probingIDs,
    sharesById,
    shareErrorsById,
    shareLoadingIDs,
    onboardingProfileID,
    setOnboardingProfileID,
    passphrasePrompt: {
      target: passphraseTarget,
      busy: passphraseBusy,
      error: passphraseError,
      onCancel: () => {
        if (passphraseBusy) return;
        setPassphraseTarget(null);
        setPassphraseError('');
      },
      onSubmit: (passphrase: string) => void submitPassphrase(passphrase),
    },
    hostKeyPrompt: {
      target: hostKeyTarget,
      busy: hostKeyBusy,
      error: hostKeyError,
      onCancel: () => {
        if (hostKeyBusy) return;
        setHostKeyTarget(null);
        setHostKeyError('');
      },
      onConfirm: () => void confirmHostKey(),
    },
    clearShareData,
    runHostProbe,
    runSharesList,
    markConnected,
    quickConnect,
  };
}
