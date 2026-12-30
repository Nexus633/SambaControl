import { useState, type FormEvent, type MouseEvent } from 'react';
import type { ServerProfile } from '../models/serverProfile';
import { selectPrivateKeyFile } from '../sshApi';
import { useLanguage } from '../i18n';
import SSHAgentStatusBanner from './SSHAgentStatusBanner';

export type ProfilePasswordAction =
  | { kind: 'keep' }
  | { kind: 'set'; password: string }
  | { kind: 'delete' };

type ProfileAuthMode = 'ask' | 'password' | 'private-key' | 'ssh-agent';

type Props = {
  initial?: ServerProfile;
  hasSavedPassword?: boolean;
  isConnected?: boolean;
  onClose: () => void;
  onSave: (profile: ServerProfile, passwordAction: ProfilePasswordAction) => Promise<boolean>;
};

type Draft = {
  name: string;
  host: string;
  port: string;
  username: string;
  keyPath: string;
};

const emptyDraft: Draft = { name: '', host: '', port: '22', username: '', keyPath: '' };

export default function ServerProfileDialog({ initial, hasSavedPassword = false, isConnected = false, onClose, onSave }: Props) {
  const { t } = useLanguage();
  const [draft, setDraft] = useState<Draft>(() => (
    initial
      ? {
          name: initial.name,
          host: initial.host,
          port: String(initial.port),
          username: initial.username,
          keyPath: initial.keyPath ?? '',
        }
      : emptyDraft
  ));
  const [password, setPassword] = useState('');
  const [removeSavedPassword, setRemoveSavedPassword] = useState(false);
  const [authMode, setAuthMode] = useState<ProfileAuthMode>(() => {
    if (initial?.useSshAgent) return 'ssh-agent';
    if (initial?.useSshAgent) return 'ssh-agent';
    if (initial?.keyPath?.trim()) return 'private-key';
    if (initial && hasSavedPassword) return 'password';
    return 'ask';
  });
  const [formError, setFormError] = useState('');
  const [busy, setBusy] = useState(false);
  const [selectingKey, setSelectingKey] = useState(false);

  async function browseKey() {
    setSelectingKey(true);
    try {
      const path = await selectPrivateKeyFile(
        t('app.selectPrivateKeyTitle'),
        t('app.selectPrivateKeyFilter'),
        t('app.selectAllFilesFilter'),
      );
      if (path) setDraft({ ...draft, keyPath: path });
    } catch {
      // The file dialog is optional; keep the form usable.
    } finally {
      setSelectingKey(false);
    }
  }

  function handleBackdropMouseDown(event: MouseEvent<HTMLDivElement>) {
    if (event.target === event.currentTarget) onClose();
  }

  async function saveServer(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy) return;
    const name = draft.name.trim();
    const host = draft.host.trim();
    const username = draft.username.trim();
    const port = Number(draft.port);

    if (!name) return setFormError(t('app.profileRequiredName'));
        if (!host) return setFormError(t('app.profileRequiredHost'));
        if (/[\s/\\;|&$`<>]/.test(host)) return setFormError(t('app.profileInvalidHost'));
        if (!username) return setFormError(t('app.profileRequiredUser'));
        if (/\s/.test(username)) return setFormError(t('app.profileInvalidUser'));
        if (!Number.isInteger(port) || port < 1 || port > 65535) {
          return setFormError(t('app.profileInvalidPort'));
        }

    const profile: ServerProfile = {
      id: initial?.id ?? (globalThis.crypto?.randomUUID?.() ?? `server-${Date.now()}`),
      name,
      host,
      port,
      username,
      useSshAgent: authMode === 'ssh-agent',
      keyPath: authMode === 'private-key' ? draft.keyPath.trim() : '',
    };
    const passwordAction: ProfilePasswordAction = authMode === 'password'
      ? (removeSavedPassword
        ? { kind: 'delete' }
        : password !== ''
          ? { kind: 'set', password }
          : { kind: 'keep' })
      : (hasSavedPassword ? { kind: 'delete' } : { kind: 'keep' });
    setBusy(true);
    setFormError('');
    try {
      if (await onSave(profile, passwordAction)) onClose();
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="dialog-backdrop" onMouseDown={handleBackdropMouseDown}>
      <section className="server-dialog" role="dialog" aria-modal="true" aria-labelledby="dialog-title">
        <div className="dialog-heading">
          <div>
            <span className="section-label">{t('app.caption')}</span>
            <h2 id="dialog-title">{initial ? t('app.editProfile') : t('app.addProfile')}</h2>
          </div>
          <button className="icon-button close-button" type="button" aria-label={t('app.closeDialog')} onClick={onClose}>×</button>
        </div>
        <p className="dialog-description">{t('app.profileDescription')}</p>
        {initial && isConnected && <p className="settings-hint">{t('app.profileEditConnectedHint')}</p>}
        <form onSubmit={saveServer} noValidate>
          <label className="form-field">
            <span>{t('app.serverName')}</span>
            <input autoFocus value={draft.name} onChange={(event) => setDraft({ ...draft, name: event.target.value })} placeholder={t('app.exampleName')} />
          </label>
          <div className="form-row">
            <label className="form-field form-field-wide">
              <span>{t('app.host')}</span>
              <input value={draft.host} onChange={(event) => setDraft({ ...draft, host: event.target.value })} placeholder={t('app.exampleHost')} />
            </label>
            <label className="form-field port-field">
              <span>{t('app.port')}</span>
              <input inputMode="numeric" value={draft.port} onChange={(event) => setDraft({ ...draft, port: event.target.value })} />
            </label>
          </div>
          <label className="form-field">
            <span>{t('app.sshUser')}</span>
            <input value={draft.username} onChange={(event) => setDraft({ ...draft, username: event.target.value })} placeholder={t('app.exampleUser')} />
          </label>
          <label className="form-field">
            <span>{t('app.profileAuthMethod')}</span>
            <select
              value={authMode}
              onChange={(event) => {
                const nextMode = event.target.value as ProfileAuthMode;
                setAuthMode(nextMode);
                if (nextMode !== 'password') {
                  setPassword('');
                  setRemoveSavedPassword(false);
                }
              }}
            >
              <option value="ask">{t('app.profileAuthAsk')}</option>
              <option value="password">{t('app.profileAuthPassword')}</option>
              <option value="private-key">{t('app.profileAuthKey')}</option>
              <option value="ssh-agent">{t('app.profileAuthAgent')}</option>
            </select>
            {authMode === 'ask' && <small className="settings-hint">{t('app.profileAuthAskHint')}</small>}
            {authMode === 'ssh-agent' && <small className="settings-hint">{t('app.profileAuthAgentHint')}</small>}
          </label>
          {authMode === 'ssh-agent' && <SSHAgentStatusBanner />}
          {authMode === 'private-key' && (
            <label className="form-field">
              <span>{t('app.profileSSHKey')}</span>
              <div className="path-input-row">
                <input value={draft.keyPath} readOnly placeholder={t('app.keyPathPlaceholder')} autoComplete="off" />
                {draft.keyPath && (
                  <button
                    className="secondary-button"
                    type="button"
                    aria-label={t('app.clearKeyPath')}
                    title={t('app.clearKeyPath')}
                    onClick={() => setDraft({ ...draft, keyPath: '' })}
                  >
                    ×
                  </button>
                )}
                <button className="secondary-button" type="button" disabled={selectingKey} onClick={() => void browseKey()}>
                  {selectingKey ? t('app.opening') : t('app.browse')}
                </button>
              </div>
              <small className="settings-hint">{t('app.profileSSHKeyPassphraseHint')}</small>
            </label>
          )}
          {authMode === 'password' && (
            <>
              <label className="form-field">
                <span>{t('app.profilePassword')}</span>
                <input
                  type="password"
                  value={password}
                  disabled={removeSavedPassword}
                  autoComplete="new-password"
                  placeholder={initial && hasSavedPassword && !removeSavedPassword ? t('app.profilePasswordSavedPlaceholder') : t('app.profilePasswordPlaceholder')}
                  onChange={(event) => {
                    setPassword(event.target.value);
                    if (event.target.value) setRemoveSavedPassword(false);
                  }}
                />
                <small className="settings-hint">{t('app.profilePasswordHint')}</small>
              </label>
              {initial && hasSavedPassword && (
                <label className="checkbox-field">
                  <input
                    type="checkbox"
                    checked={removeSavedPassword}
                    onChange={(event) => {
                      setRemoveSavedPassword(event.target.checked);
                      if (event.target.checked) setPassword('');
                    }}
                  />
                  <span>{t('app.profileRemoveSavedPassword')}</span>
                </label>
              )}
            </>
          )}
          {formError && <p className="form-error" role="alert">{formError}</p>}
          <div className="dialog-actions">
            <button className="secondary-button" type="button" onClick={onClose}>{t('app.cancel')}</button>
            <button className="primary-button" type="submit" disabled={busy}>
              {initial ? t('app.saveChanges') : t('app.saveProfile')}
            </button>
          </div>
        </form>
      </section>
    </div>
  );
}
