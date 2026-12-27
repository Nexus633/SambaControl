import { useCallback, useState, type Dispatch, type SetStateAction } from 'react';
import { useLanguage } from '../i18n';
import type { AuditLevel } from '../components/AuditLogProvider';
import type { ToastTone } from '../components/Toast';
import { toSSHProfile, type ServerProfile } from '../models/serverProfile';
import {
  connectServer,
  connectServerWithSavedPassword,
  listShares,
  probeServer,
  type HostFacts,
  type Share,
  type SSHAuth,
} from '../sshApi';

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
      const message = error instanceof Error ? error.message : t('app.hostProbeError');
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
      setShareErrorsById((current) => ({
        ...current,
        [profileID]: error instanceof Error ? error.message : t('app.sharesLoadError'),
      }));
      addLog('error', 'log.sharesLoadFailed', error instanceof Error ? error.message : undefined);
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
      addLog('error', 'log.connectionError', message);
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
    passphraseTarget,
    setPassphraseTarget,
    passphraseBusy,
    passphraseError,
    setPassphraseError,
    clearShareData,
    runHostProbe,
    runSharesList,
    markConnected,
    quickConnect,
    submitPassphrase,
  };
}
