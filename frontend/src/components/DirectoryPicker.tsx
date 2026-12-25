import { useCallback, useEffect, useState, type FormEvent } from 'react';
import { createSambaDirectory, listSambaDirectories, type DirectoryEntry } from '../sshApi';
import { useLanguage } from '../i18n';

type Props = {
  profileID: string;
  initialPath: string;
  onSelect: (path: string) => void;
  onClose: () => void;
};

function errorMessage(error: unknown, fallback: string) {
  return error instanceof Error ? error.message : fallback;
}

function breadcrumbs(path: string) {
  const items = [{ label: '/', path: '/' }];
  if (path === '/') return items;
  let current = '';
  for (const part of path.split('/').filter(Boolean)) {
    current = `${current}/${part}`;
    items.push({ label: part, path: current });
  }
  return items;
}

function parentPath(path: string) {
  if (path === '/') return '/';
  const index = path.lastIndexOf('/');
  return index === 0 ? '/' : path.slice(0, index);
}

export default function DirectoryPicker({ profileID, initialPath, onSelect, onClose }: Props) {
  const { t } = useLanguage();
  const [currentPath, setCurrentPath] = useState(() => (initialPath.startsWith('/') ? initialPath : '/'));
  const [entries, setEntries] = useState<DirectoryEntry[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [newFolderName, setNewFolderName] = useState('');
  const [creating, setCreating] = useState(false);

  const load = useCallback(
    async (path: string) => {
      setLoading(true);
      setError('');
      try {
        const next = await listSambaDirectories(profileID, path);
        setEntries(next ?? []);
      } catch (err) {
        setEntries([]);
        setError(errorMessage(err, t('app.directoryLoadError')));
      } finally {
        setLoading(false);
      }
    },
    [profileID],
  );

  useEffect(() => {
    void load(currentPath);
  }, [currentPath, load]);

  async function open(path: string) {
    setCurrentPath(path);
  }

  async function createFolder(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const name = newFolderName.trim();
    if (!name) {
      setError(t('app.directoryCreateRequired'));
      return;
    }
    if (name.includes('/') || name.includes('\0')) {
      setError(t('app.directoryInvalidName'));
      return;
    }
    const target = currentPath === '/' ? `/${name}` : `${currentPath.replace(/\/$/, '')}/${name}`;
    setCreating(true);
    setError('');
    try {
      await createSambaDirectory(profileID, target);
      setNewFolderName('');
      setCurrentPath(target);
    } catch (err) {
      setError(errorMessage(err, t('app.directoryCreateError')));
    } finally {
      setCreating(false);
    }
  }

  return (
    <div
      className="dialog-backdrop"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget && !creating) onClose();
      }}
    >
      <section className="server-dialog directory-picker" role="dialog" aria-modal="true" aria-labelledby="directory-picker-title">
        <div className="dialog-heading">
          <div>
            <span className="section-label">{t('app.directoryTitle')}</span>
            <h2 id="directory-picker-title">{t('app.directoryTitle')}</h2>
          </div>
          <button className="icon-button close-button" type="button" aria-label={t('app.closeDialog')} onClick={onClose} disabled={creating}>
            ×
          </button>
        </div>
        <p className="dialog-description">
          {t('app.directoryDescription')}
        </p>

        <div className="path-bar">
          <code className="path-display">{currentPath}</code>
          <div className="path-actions">
            <button className="secondary-button" type="button" onClick={() => void open(parentPath(currentPath))} disabled={creating || loading}>
              {t('app.directoryUp')}
            </button>
            <button className="secondary-button" type="button" onClick={() => void load(currentPath)} disabled={creating || loading}>
              {t('app.directoryRefresh')}
            </button>
          </div>
        </div>

        <form className="directory-create" onSubmit={createFolder}>
          <label className="form-field">
            <span>{t('app.directoryCreate')}</span>
            <input
              value={newFolderName}
              disabled={creating}
              placeholder="z. B. projekte"
              autoComplete="off"
              onChange={(event) => setNewFolderName(event.target.value)}
            />
          </label>
          <button className="secondary-button" type="submit" disabled={creating || !newFolderName.trim()}>
            {creating ? '…' : t('app.directoryCreateButton')}
          </button>
        </form>
        {error && <p className="form-error" role="alert">{error}</p>}
        {loading ? (
          <p className="table-empty">{t('app.directoryLoading')}</p>
        ) : entries.length === 0 ? (
          <p className="table-empty">{t('app.directoryEmpty')}</p>
        ) : (
          <ul className="directory-list">
            {entries.map((entry) => (
              <li key={entry.path}>
                <button className="directory-entry" type="button" onClick={() => void open(entry.path)}>
                  <span className="directory-icon" aria-hidden="true">▤</span>
                  <span>{entry.name}</span>
                </button>
              </li>
            ))}
          </ul>
        )}

        <div className="dialog-actions">
          <button className="secondary-button" type="button" onClick={onClose} disabled={creating}>
            {t('app.cancel')}
          </button>
          <button className="primary-button" type="button" onClick={() => onSelect(currentPath)} disabled={creating}>
            {t('app.directoryUse')}
          </button>
        </div>
      </section>
    </div>
  );
}
