import { useEffect, useRef, useState, type FormEvent, type MouseEvent } from 'react';
import {
  connectServer,
  connectServerWithSavedPassword,
  getServerPassword,
  replaceServerHostKey,
  saveServerPassword,
  selectPrivateKeyFile,
  trustServerHostKey,
  type SSHAuth,
} from '../sshApi';
import { toSSHProfile, type ServerProfile } from '../models/serverProfile';
import { useLanguage } from '../i18n';
import { formatBackendError } from '../lib/backendMessages';
import SSHAgentStatusBanner from './SSHAgentStatusBanner';
import HostKeyConfirmation, { type PendingHostKey } from './HostKeyConfirmation';

type Props = {
  profile: ServerProfile;
  onClose: () => void;
  onConnected: (profileID: string) => void;
  onPasswordSaved?: () => void;
};

export default function SSHConnectionDialog({ profile, onClose, onConnected, onPasswordSaved }: Props) {
  const { t } = useLanguage();
  const [authMethod, setAuthMethod] = useState<SSHAuth['method']>(() => {
    if (profile.useSshAgent) return 'ssh-agent';
    if (profile.keyPath?.trim()) return 'private-key';
    return 'password';
  });
  const [password, setPassword] = useState('');
  const [privateKeyPath, setPrivateKeyPath] = useState(profile.keyPath ?? '');
  const [privateKeyPassphrase, setPrivateKeyPassphrase] = useState('');
  const [connectionError, setConnectionError] = useState('');
  const [pendingHostKey, setPendingHostKey] = useState<PendingHostKey | null>(null);
  const [connecting, setConnecting] = useState(false);
  const [selectingKey, setSelectingKey] = useState(false);
  const [savePassword, setSavePassword] = useState(false);
  const [hasSavedPassword, setHasSavedPassword] = useState(false);
  const passwordRef = useRef<HTMLInputElement>(null);
  const passphraseRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (authMethod === 'password') {
      passwordRef.current?.focus();
    }
    void getServerPassword(profile.id).then((saved) => setHasSavedPassword(Boolean(saved))).catch(() => undefined);
  }, [authMethod, profile.id]);

  function handleBackdropMouseDown(event: MouseEvent<HTMLDivElement>) {
    if (event.target === event.currentTarget) onClose();
  }

  async function browsePrivateKey() {
    setSelectingKey(true);
    setConnectionError('');
    try {
      const path = await selectPrivateKeyFile(
        t('app.selectPrivateKeyTitle'),
        t('app.selectPrivateKeyFilter'),
        t('app.selectAllFilesFilter'),
      );
      if (path) setPrivateKeyPath(path);
    } catch (error) {
      setConnectionError(formatBackendError(error, t, t('app.opening')));
    } finally {
      setSelectingKey(false);
    }
  }

  function handleAuthMethodChange(method: SSHAuth['method']) {
    setAuthMethod(method);
    if (method === 'private-key' && !privateKeyPath.trim() && profile.keyPath) {
      setPrivateKeyPath(profile.keyPath);
    }
  }
  function currentAuth(): SSHAuth {
    if (authMethod === 'ssh-agent') {
      return { method: 'ssh-agent' };
    }
    return authMethod === 'password'
      ? { method: 'password', password }
      : { method: 'private-key', privateKeyPath, privateKeyPassphrase };
  }

  async function connect(auth: SSHAuth, useSavedPassword: boolean) {
    const result = useSavedPassword
      ? await connectServerWithSavedPassword(profile.id, toSSHProfile(profile), auth)
      : await connectServer(profile.id, toSSHProfile(profile), auth);
    if (result.requiresTrust || result.hostKeyChanged) {
      if (!result.fingerprint || !result.publicKey) {
        throw new Error(result.hostKeyChanged ? t('app.hostKeyChanged') : t('app.hostKeyUnknown'));
      }
      setPendingHostKey({
        fingerprint: result.fingerprint,
        previousFingerprints: result.previousFingerprints,
        publicKey: result.publicKey,
        changed: Boolean(result.hostKeyChanged),
        useSavedPassword,
      });
      return;
    }
    if (result.requiresPassphrase) {
      setConnectionError(t('app.passphraseRequired'));
      requestAnimationFrame(() => passphraseRef.current?.focus());
      return;
    }
    if (!result.connected) throw new Error(t('app.connectionError'));
    if (useSavedPassword === false && savePassword && auth.method === 'password') {
      await saveServerPassword(profile.id, auth.password ?? '');
      onPasswordSaved?.();
    }
    onConnected(profile.id);
    onClose();
  }

  async function startConnection(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (authMethod === 'password' && !password) {
      setConnectionError(t('app.connectionRequiredPassword'));
      return;
    }
    if (authMethod === 'private-key' && !privateKeyPath.trim()) {
      setConnectionError(t('app.connectionRequiredKey'));
      return;
    }
    setConnecting(true);
    setConnectionError('');
    try {
      await connect(currentAuth(), false);
    } catch (error) {
      setConnectionError(formatBackendError(error, t, t('app.connectionError')));
    } finally {
      setConnecting(false);
    }
  }

  async function startQuickConnect() {
    if (!hasSavedPassword) {
      setConnectionError(t('app.noStoredPassword'));
      return;
    }
    setConnecting(true);
    setConnectionError('');
    try {
      await connect({ method: 'password', password: '' }, true);
    } catch (error) {
      setConnectionError(formatBackendError(error, t, t('app.noStoredPassword')));
    } finally {
      setConnecting(false);
    }
  }

  async function confirmHostKeyAndReconnect() {
    if (!pendingHostKey) return;
    setConnecting(true);
    setConnectionError('');
    try {
      const sshProfile = toSSHProfile(profile);
      if (pendingHostKey.changed) {
        await replaceServerHostKey(sshProfile, pendingHostKey.publicKey);
      } else {
        await trustServerHostKey(sshProfile, pendingHostKey.publicKey);
      }
      const useSaved = Boolean(pendingHostKey.useSavedPassword);
      setPendingHostKey(null);
      await connect(useSaved ? { method: 'password', password: '' } : currentAuth(), useSaved);
    } catch (error) {
      setConnectionError(formatBackendError(error, t, t('app.connectionError')));
    } finally {
      setConnecting(false);
    }
  }

  return (
    <div className="dialog-backdrop" onMouseDown={handleBackdropMouseDown}>
      <section className="server-dialog connection-dialog" role="dialog" aria-modal="true" aria-labelledby="connection-dialog-title">
        <div className="dialog-heading">
          <div>
            <span className="section-label">{t('app.sshConnection')}</span>
            <h2 id="connection-dialog-title">{t('app.connectingTo', { name: profile.name })}</h2>
          </div>
          <button className="icon-button close-button" type="button" aria-label={t('app.closeDialog')} onClick={onClose}>×</button>
        </div>
        <p className="dialog-description">{t('app.credentialsHint')}</p>
        <div className="connection-target monospace">{profile.username}@{profile.host}:{profile.port}</div>

        {pendingHostKey ? (
          <HostKeyConfirmation
            pending={pendingHostKey}
            busy={connecting}
            error={connectionError}
            onCancel={onClose}
            onConfirm={() => void confirmHostKeyAndReconnect()}
          />
        ) : (
          <form onSubmit={startConnection} noValidate>
            <label className="form-field">
              <span>{t('app.authMethod')}</span>
              <select aria-label={t('app.authMethod')} value={authMethod} onChange={(event) => handleAuthMethodChange(event.target.value as SSHAuth['method'])}>
                <option value="password">{t('app.passwordAuth')}</option>
                <option value="private-key">{t('app.keyAuth')}</option>
                <option value="ssh-agent">{t('app.agentAuth')}</option>
              </select>
            </label>
            {authMethod === 'ssh-agent' ? (
              <SSHAgentStatusBanner />
            ) : authMethod === 'password' ? (
              <>
                <label className="form-field">
                  <span>{t('app.sshPassword')}</span>
                  <input ref={passwordRef} type="password" autoComplete="off" value={password} onChange={(event) => setPassword(event.target.value)} />
                </label>
                <label className="checkbox-field">
                  <input type="checkbox" checked={savePassword} onChange={(event) => setSavePassword(event.target.checked)} />
                  <span>{t('app.savePassword')}</span>
                </label>
                {hasSavedPassword && !savePassword && (
                  <p className="settings-hint">{t('app.passwordSavedAvailable')}</p>
                )}
              </>
            ) : (
              <>
                <label className="form-field">
                  <span>{t('app.keyPath')}</span>
                  <div className="key-path-row">
                    <input readOnly autoComplete="off" value={privateKeyPath} placeholder={t('app.keyPathPlaceholder')} />
                    <button className="secondary-button" type="button" disabled={connecting || selectingKey} onClick={() => void browsePrivateKey()}>
                      {selectingKey ? t('app.opening') : t('app.browse')}
                    </button>
                  </div>
                </label>
                <label className="form-field">
                  <span>{t('app.keyPassphrase')}</span>
                  <input ref={passphraseRef} type="password" autoComplete="off" value={privateKeyPassphrase} onChange={(event) => setPrivateKeyPassphrase(event.target.value)} />
                </label>
              </>
            )}
            {connectionError && <p className="form-error" role="alert">{connectionError}</p>}
            <div className="dialog-actions">
              <button className="secondary-button" type="button" onClick={onClose}>{t('app.cancel')}</button>
              {authMethod === 'password' && hasSavedPassword && !connecting && (
                <button className="secondary-button" type="button" onClick={() => void startQuickConnect()}>
                  {t('app.quickConnect')}
                </button>
              )}
              <button className="primary-button" type="submit" disabled={connecting}>
                {connecting ? t('app.connecting') : t('app.startConnection')}
              </button>
            </div>
          </form>
        )}
      </section>
    </div>
  );
}