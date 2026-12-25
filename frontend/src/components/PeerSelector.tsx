import { useState } from 'react';
import type { Group, SambaUser } from '../sshApi';
import { useLanguage } from '../i18n';

type Props = {
  users: SambaUser[];
  groups: Group[];
  value: string;
  onChange: (value: string) => void;
  disabled?: boolean;
  loading?: boolean;
};

type Parsed = {
  users: string[];
  groups: string[];
  extra: string[];
};

function parse(value: string, users: SambaUser[], groups: Group[]): Parsed {
  const userNames = new Set(users.map((user) => user.name));
  const groupNames = new Set(groups.map((group) => group.name));
  const parsed: Parsed = { users: [], groups: [], extra: [] };

  for (const raw of value.trim().split(/\s+/).filter(Boolean)) {
    if (raw.startsWith('@')) {
      const name = raw.slice(1);
      if (groupNames.has(name) && !parsed.groups.includes(name)) parsed.groups.push(name);
      else parsed.extra.push(raw);
    } else if (raw.startsWith('%')) {
      const name = raw.slice(1);
      if (groupNames.has(name) && !parsed.groups.includes(name)) parsed.groups.push(name);
      else parsed.extra.push(raw);
    } else if (userNames.has(raw) && !parsed.users.includes(raw)) {
      parsed.users.push(raw);
    } else {
      parsed.extra.push(raw);
    }
  }
  return parsed;
}

function build(users: string[], groups: string[], extra: string[]) {
  return [...users, ...groups.map((group) => `@${group}`), ...extra].join(' ');
}

export default function PeerSelector({ users, groups, value, onChange, disabled, loading }: Props) {
  const { t } = useLanguage();
  const parsed = parse(value, users, groups);
  const [userDraft, setUserDraft] = useState('');
  const [groupDraft, setGroupDraft] = useState('');

  function addUser(name: string) {
    if (!name || parsed.users.includes(name)) return;
    onChange(build([...parsed.users, name], parsed.groups, parsed.extra));
    setUserDraft('');
  }

  function addGroup(name: string) {
    if (!name || parsed.groups.includes(name)) return;
    onChange(build(parsed.users, [...parsed.groups, name], parsed.extra));
    setGroupDraft('');
  }

  const availableUsers = users.filter((user) => !parsed.users.includes(user.name));
  const availableGroups = groups.filter((group) => !parsed.groups.includes(group.name));

  return (
    <div className="form-field peer-field">
      <span>{t('app.peerLabel')}</span>
      <div className="peer-list" aria-live="polite">
        {parsed.users.length === 0 && parsed.groups.length === 0 && parsed.extra.length === 0 && (
          <span className="peer-empty">{t('app.peerEmpty')}</span>
        )}
        {parsed.users.map((user) => (
          <span className="peer-chip" key={`user-${user}`}>
            {user}
            <button type="button" aria-label={`Benutzer ${user} entfernen`} disabled={disabled} onClick={() => onChange(build(parsed.users.filter((item) => item !== user), parsed.groups, parsed.extra))}>
              ×
            </button>
          </span>
        ))}
        {parsed.groups.map((group) => (
          <span className="peer-chip" key={`group-${group}`}>
            @{group}
            <button type="button" aria-label={`Gruppe ${group} entfernen`} disabled={disabled} onClick={() => onChange(build(parsed.users, parsed.groups.filter((item) => item !== group), parsed.extra))}>
              ×
            </button>
          </span>
        ))}
        {parsed.extra.map((entry) => (
          <span className="peer-chip extra" key={`extra-${entry}`} title={t('app.peerExtraTitle')}>
            {entry}
          </span>
        ))}
      </div>

      {loading ? (
        <p className="peer-hint">{t('app.peerLoading')}</p>
      ) : (
        <>
          <div className="peer-section" role="group" aria-label={t('app.peerUsers')}>
            <span className="peer-section-label">{t('app.peerUsers')}</span>
            <div className="peer-row">
              <select
                aria-label={t('app.peerUsers')}
                value={userDraft}
                disabled={disabled || users.length === 0}
                onChange={(event) => setUserDraft(event.target.value)}
              >
                <option value="">{t('app.peerSelectUser')}</option>
                {availableUsers.map((user) => (
                  <option key={user.name} value={user.name}>
                    {user.name}
                  </option>
                ))}
              </select>
              <button type="button" onClick={() => addUser(userDraft)} disabled={disabled || !userDraft}>
                {t('app.peerAdd')}
              </button>
            </div>
          </div>
          <div className="peer-section" role="group" aria-label={t('app.peerGroups')}>
            <span className="peer-section-label">{t('app.peerGroups')}</span>
            <div className="peer-row">
              <select
                aria-label={t('app.peerGroups')}
                value={groupDraft}
                disabled={disabled || groups.length === 0}
                onChange={(event) => setGroupDraft(event.target.value)}
              >
                <option value="">{t('app.peerSelectGroup')}</option>
                {availableGroups.map((group) => (
                  <option key={group.name} value={group.name}>
                    {group.name}
                  </option>
                ))}
              </select>
              <button type="button" onClick={() => addGroup(groupDraft)} disabled={disabled || !groupDraft}>
                {t('app.peerAdd')}
              </button>
            </div>
          </div>
        </>
      )}

      {parsed.extra.length > 0 && (
        <p className="peer-hint">
          {t('app.peerExtraHint')}
        </p>
      )}
    </div>
  );
}
