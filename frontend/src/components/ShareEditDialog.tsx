import { useEffect, useId, useRef, useState, type FormEvent } from 'react';
import DirectoryPicker from './DirectoryPicker';
import PeerSelector from './PeerSelector';
import ShareOptionsSection from './ShareOptionsSection';
import { applyShareSELinuxContext } from '../selinuxApi';
import { checkDirectoryAccess, getServerSettings, listSambaGroups, listSambaUsers, type DirectoryAccessIssue, type Group, type Share, type ShareOptions, type SambaUser } from '../sshApi';
import { useLanguage } from '../i18n';
import { formatBackendError, translateBackendText } from '../lib/backendMessages';

export type ShareForm = {
  name: string;
  path: string;
  comment: string;
  readOnly: boolean;
  validUsers: string;
  options: ShareOptions;
};

type Props = {
  profileID: string;
  mode: 'create' | 'edit';
  initial?: Share;
  busy?: boolean;
  error?: string;
  onCancel: () => void;
  onSubmit: (form: ShareForm) => void;
};

const namePattern = /^[A-Za-z0-9][A-Za-z0-9._-]{0,31}$/;

export default function ShareEditDialog({ profileID, mode, initial, busy, error, onCancel, onSubmit }: Props) {
  const { t } = useLanguage();
  const isCreate = mode === 'create';
  const titleId = useId();
  const [pickerOpen, setPickerOpen] = useState(false);
  const [peers, setPeers] = useState<{ users: SambaUser[]; groups: Group[] }>({ users: [], groups: [] });
  const [peersLoading, setPeersLoading] = useState(true);
  const [name, setName] = useState(initial?.name ?? '');
  const [path, setPath] = useState(initial?.path ?? '');
  const [comment, setComment] = useState(initial?.comment ?? '');
  const [readOnly, setReadOnly] = useState(initial?.readOnly ?? true);
  const [validUsers, setValidUsers] = useState(initial?.validUsers ?? '');
  const [options, setOptions] = useState<ShareOptions>({
    hidden: Boolean(initial?.hidden),
    recycleBin: Boolean(initial?.recycleBin),
    recycleDir: initial?.recycleDir || '.recycle',
    recycleExcludeTemp: Boolean(initial?.recycleBin && initial?.recycleExcludeTemp),
    hideRecycleDir: Boolean(initial?.recycleBin && initial?.hideRecycleDir),
    macOS: Boolean(initial?.macOS),
    timeMachine: Boolean(initial?.timeMachine && initial?.macOS && !initial?.readOnly),
    showDotFiles: Boolean(initial?.showDotFiles),
    blockJunkFiles: Boolean(initial?.blockJunkFiles),
    guestOK: Boolean(initial?.guestOK && initial?.readOnly),
  });
  const userEditedOptions = useRef(false);
  const [accessIssues, setAccessIssues] = useState<DirectoryAccessIssue[]>([]);
  const [accessChecked, setAccessChecked] = useState(false);
  const [accessNote, setAccessNote] = useState('');
  const [accessError, setAccessError] = useState('');
  const [checkingAccess, setCheckingAccess] = useState(false);
  const [applyingSELinux, setApplyingSELinux] = useState(false);
  const [localError, setLocalError] = useState('');

  useEffect(() => {
    let active = true;
    setPeersLoading(true);
    const settingsPromise = isCreate
      ? getServerSettings(profileID).catch(() => null)
      : Promise.resolve(null);
    Promise.all([listSambaUsers(profileID), listSambaGroups(profileID), settingsPromise])
      .then(([users, groups, serverSettings]) => {
        if (!active) return;
        setPeers({ users, groups });
        if (isCreate && serverSettings?.shareDefaults && !userEditedOptions.current) {
          const def = serverSettings.shareDefaults;
          const wantsTimeMachine = Boolean(def.macOS && def.timeMachine);
          if (wantsTimeMachine) {
            setReadOnly(false);
          }
          setOptions({
            hidden: Boolean(def.hidden),
            recycleBin: Boolean(def.recycleBin),
            recycleDir: def.recycleDir || '.recycle',
            recycleExcludeTemp: Boolean(def.recycleBin && def.recycleExcludeTemp),
            hideRecycleDir: Boolean(def.recycleBin && def.hideRecycleDir),
            macOS: Boolean(def.macOS),
            timeMachine: wantsTimeMachine,
            showDotFiles: Boolean(def.showDotFiles),
            blockJunkFiles: Boolean(def.blockJunkFiles),
            guestOK: false,
          });
        }
      })
      .catch(() => {
        if (active) setPeers({ users: [], groups: [] });
      })
      .finally(() => {
        if (active) setPeersLoading(false);
      });
    return () => {
      active = false;
    };
  }, [isCreate, profileID]);

  async function checkAccess() {
    setCheckingAccess(true);
    setAccessError('');
    setAccessIssues([]);
    setAccessChecked(false);
    setAccessNote('');
    try {
      if (!validUsers.trim() && !options.guestOK) {
        setAccessNote(t('app.shareNoPeersShort'));
        setAccessChecked(true);
        return;
      }
      setAccessIssues(await checkDirectoryAccess(profileID, path.trim(), validUsers.trim()));
      setAccessChecked(true);
    } catch (error) {
      setAccessError(formatBackendError(error, t, t('app.shareAccessError')));
    } finally {
      setCheckingAccess(false);
    }
  }

  const hasMissingSELinuxTools = accessIssues.some(
    (issue) => issue.principal === 'SELinux' && issue.reason.includes('fehlt auf dem Server'),
  );
  const hasFixableSELinuxIssue = !hasMissingSELinuxTools && accessIssues.some(
    (issue) =>
      issue.principal === 'SELinux' &&
      (issue.reason.startsWith('SELinux-Kontext ist ') || issue.reason === 'SELinux-Kontext samba_share_t fehlt'),
  );

  async function applySELinux() {
    const trimmedPath = path.trim();
    if (!trimmedPath || applyingSELinux) return;
    setApplyingSELinux(true);
    setAccessError('');
    try {
      await applyShareSELinuxContext(profileID, trimmedPath);
      await checkAccess();
    } catch (error) {
      setAccessError(formatBackendError(error, t, t('app.shareApplySelinuxError')));
    } finally {
      setApplyingSELinux(false);
    }
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const trimmedName = name.trim();
    const trimmedPath = path.trim();
    if (isCreate && !namePattern.test(trimmedName)) {
      setLocalError(t('app.shareInvalidName'));
      return;
    }
    if (!trimmedPath.startsWith('/')) {
      setLocalError(t('app.shareInvalidPath'));
      return;
    }
    setLocalError('');
    onSubmit({
      name: isCreate ? trimmedName : (initial?.name ?? ''),
      path: trimmedPath,
      comment: comment.trim(),
      readOnly,
      validUsers: validUsers.trim(),
      options: {
        hidden: options.hidden,
        recycleBin: options.recycleBin,
        recycleDir: options.recycleBin ? (options.recycleDir?.trim() || '.recycle') : '',
        recycleExcludeTemp: options.recycleBin ? options.recycleExcludeTemp : false,
        hideRecycleDir: options.recycleBin ? options.hideRecycleDir : false,
        macOS: options.macOS,
        timeMachine: options.macOS && !readOnly ? options.timeMachine : false,
        showDotFiles: options.showDotFiles,
        blockJunkFiles: options.blockJunkFiles,
        guestOK: readOnly ? options.guestOK : false,
      },
    });
  }

  return (
    <div
      className="dialog-backdrop"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget && !busy) onCancel();
      }}
    >
      <section className="server-dialog share-dialog" role="dialog" aria-modal="true" aria-labelledby={titleId}>
        <div className="dialog-heading">
          <div>
            <span className="section-label">{t('app.shares')}</span>
            <h2 id={titleId}>{isCreate ? t('app.shareCreate') : t('app.shareEdit', { name: initial?.name ?? '' })}</h2>
          </div>
          <button className="icon-button close-button" type="button" aria-label={t('app.closeDialog')} onClick={onCancel} disabled={busy}>
            ×
          </button>
        </div>
        <p className="dialog-description">
          {isCreate
            ? t('app.shareDescriptionCreate')
            : t('app.shareDescriptionEdit')}
        </p>
        <form onSubmit={submit} noValidate>
          <label className="form-field">
            <span>{t('app.shareName')}</span>
            <input
              value={name}
              disabled={!isCreate || busy}
              autoComplete="off"
              onChange={(event) => setName(event.target.value)}
            />
          </label>
          <label className="form-field">
            <span>{t('app.sharePath')}</span>
            <div className="path-input-row">
              <input
                value={path}
                readOnly
                placeholder={t('app.exampleShare')}
                autoComplete="off"
              />
              <button className="secondary-button" type="button" onClick={() => setPickerOpen(true)} disabled={busy}>
                {t('app.browse')}
              </button>
            </div>
          </label>
          <label className="form-field">
            <span>{t('app.shareComment')}</span>
            <input
              value={comment}
              disabled={busy}
              autoComplete="off"
              onChange={(event) => setComment(event.target.value)}
            />
          </label>
          <label className="check-field">
            <input
              type="checkbox"
              checked={readOnly}
              disabled={busy}
              onChange={(event) => {
                userEditedOptions.current = true;
                const nextReadOnly = event.target.checked;
                setReadOnly(nextReadOnly);
                setOptions((current) => ({
                  ...current,
                  timeMachine: nextReadOnly ? false : current.timeMachine,
                  guestOK: nextReadOnly ? current.guestOK : false,
                }));
              }}
            />
            <span>{t('app.shareReadOnly')}</span>
          </label>
          <ShareOptionsSection
            value={options}
            readOnly={readOnly}
            disabled={busy}
            showGuestOption={true}
            onChange={(next) => {
              userEditedOptions.current = true;
              setOptions(next);
            }}
          />
          <PeerSelector
            users={peers.users}
            groups={peers.groups}
            value={validUsers}
            onChange={setValidUsers}
            disabled={busy}
            loading={peersLoading}
          />
          {!validUsers.trim() && !options.guestOK && (
            <p className="form-note">
              {t('app.shareNoPeers')}
            </p>
          )}
          {!validUsers.trim() && options.guestOK && (
            <p className="form-note">
              {t('app.shareGuestActiveNote')}
            </p>
          )}
          {validUsers.trim() && options.guestOK && (
            <p className="form-note">
              {t('app.shareGuestWithPeersWarning')}
            </p>
          )}
          {accessError && <p className="form-error" role="alert">{accessError}</p>}
          {accessNote && <p className="peer-hint">{accessNote}</p>}
          {accessIssues.length > 0 && (
            <div className="access-issues" role="alert">
              <strong>{t('app.shareAccessProblems')}</strong>
              <ul>
                {accessIssues.map((issue) => (
                  <li key={`${issue.principal}-${issue.reason}`}>
                    {issue.principal}: {translateBackendText(issue.reason, t)}
                  </li>
                ))}
              </ul>
              <p>
                {t('app.shareAccessHint')}
              </p>
              {hasFixableSELinuxIssue && (
                <div className="access-issues-actions">
                  <button
                    className="secondary-button"
                    type="button"
                    onClick={() => void applySELinux()}
                    disabled={busy || checkingAccess || applyingSELinux}
                  >
                    {applyingSELinux ? t('app.shareApplyingSelinux') : t('app.shareApplySelinux')}
                  </button>
                </div>
              )}
            </div>
          )}
          {accessChecked && validUsers.trim() && accessIssues.length === 0 && (
            <p className="access-ok">{t('app.shareAccessOk')}</p>
          )}
          {accessChecked && !validUsers.trim() && options.guestOK && accessIssues.length === 0 && (
            <p className="access-ok">{t('app.shareGuestAccessOk')}</p>
          )}
          {(localError || error) && <p className="form-error" role="alert">{localError || error}</p>}
          <div className="dialog-actions">
            <button className="secondary-button" type="button" onClick={onCancel} disabled={busy}>
              {t('app.cancel')}
            </button>
            <button className="secondary-button" type="button" onClick={() => void checkAccess()} disabled={busy || checkingAccess}>
              {checkingAccess ? t('app.shareChecking') : t('app.shareCheckAccess')}
            </button>
            <button className="primary-button" type="submit" disabled={busy}>
              {busy ? '…' : isCreate ? t('app.shareCreate') : t('app.shareSave')}
            </button>
          </div>
        </form>
        {pickerOpen && (
          <DirectoryPicker
            profileID={profileID}
            initialPath={path || '/'}
            onSelect={(selected) => {
              setPath(selected);
              setAccessIssues([]);
              setAccessChecked(false);
              setAccessNote('');
              setAccessError('');
              setPickerOpen(false);
            }}
            onClose={() => setPickerOpen(false)}
          />
        )}
      </section>
    </div>
  );
}
