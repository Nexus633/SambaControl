import { useId, useState, type ReactNode } from 'react';
import { useLanguage } from '../i18n';
import { sambaConfigFields, type SambaConfigValues } from '../lib/sambaConfig';

type Props = {
  values: SambaConfigValues;
  onChange: (values: SambaConfigValues) => void;
  disabled?: boolean;
};

const labelKeys: Record<string, string> = {
  workgroup: 'app.sambaWorkgroup',
  'server string': 'app.sambaServerString',
  security: 'app.sambaSecurity',
  'map to guest': 'app.sambaMapToGuest',
  'server role': 'app.sambaServerRole',
  'dns proxy': 'app.sambaDnsProxy',
  'disable netbios': 'app.sambaDisableNetbios',
  'hosts allow': 'app.sambaHostsAllow',
  'hosts deny': 'app.sambaHostsDeny',
  'server min protocol': 'app.sambaMinProtocol',
  'passdb backend': 'app.sambaPassdbBackend',
  'log file': 'app.sambaLogFile',
  'log level': 'app.sambaLogLevel',
  'max log size': 'app.sambaMaxLogSize',
  'panic action': 'app.sambaPanicAction',
  interfaces: 'app.sambaInterfaces',
  'bind interfaces only': 'app.sambaBindInterfacesOnly',
  'unix extensions': 'app.sambaUnixExtensions',
  'disable rpc': 'app.sambaDisableRpc',
};

const helpKeys: Record<string, string> = {
  workgroup: 'app.sambaWorkgroupHelp',
  'server string': 'app.sambaServerStringHelp',
  security: 'app.sambaSecurityHelp',
  'map to guest': 'app.sambaMapToGuestHelp',
  'server role': 'app.sambaServerRoleHelp',
  'dns proxy': 'app.sambaDnsProxyHelp',
  'disable netbios': 'app.sambaDisableNetbiosHelp',
  'hosts allow': 'app.sambaHostsAllowHelp',
  'hosts deny': 'app.sambaHostsDenyHelp',
  'server min protocol': 'app.sambaMinProtocolHelp',
  'passdb backend': 'app.sambaPassdbBackendHelp',
  'log file': 'app.sambaLogFileHelp',
  'log level': 'app.sambaLogLevelHelp',
  'max log size': 'app.sambaMaxLogSizeHelp',
  'panic action': 'app.sambaPanicActionHelp',
  interfaces: 'app.sambaInterfacesHelp',
  'bind interfaces only': 'app.sambaBindInterfacesOnlyHelp',
  'unix extensions': 'app.sambaUnixExtensionsHelp',
  'disable rpc': 'app.sambaDisableRpcHelp',
};

const optionLabelKeys: Record<string, Record<string, string>> = {
  security: {
    user: 'app.sambaSecurityUser',
    share: 'app.sambaSecurityShare',
    domain: 'app.sambaSecurityDomain',
    ads: 'app.sambaSecurityAds',
  },
  'map to guest': {
    Never: 'app.sambaMapNever',
    'Bad User': 'app.sambaMapBadUser',
    'Bad Password': 'app.sambaMapBadPassword',
  },
  'server role': {
    'standalone member': 'app.sambaRoleStandalone',
    'member server': 'app.sambaRoleMember',
    'active directory domain controller': 'app.sambaRoleAdDc',
    'active directory member': 'app.sambaRoleAdMember',
    'cluster member': 'app.sambaRoleCluster',
    'standby server': 'app.sambaRoleStandby',
  },
  'log level': {
    '0': 'app.sambaLogLevel0',
    '1': 'app.sambaLogLevel1',
    '2': 'app.sambaLogLevel2',
    '3': 'app.sambaLogLevel3',
  },
};

function SettingField({ id, label, help, children }: { id: string; label: string; help: string; children: ReactNode }) {
  const helpId = useId();
  const [open, setOpen] = useState(false);
  return (
    <div className="samba-config-field">
      <div className="samba-config-label-row">
        <label htmlFor={id}>{label}</label>
        <button
          type="button"
          className="info-button"
          aria-label={`${label}: ${help}`}
          aria-expanded={open}
          aria-controls={helpId}
          onClick={() => setOpen((value) => !value)}
        >
          i
        </button>
      </div>
      {children}
      {open && <p className="samba-config-help" id={helpId}>{help}</p>}
    </div>
  );
}

export default function SambaConfigForm({ values, onChange, disabled }: Props) {
  const { t } = useLanguage();

  function update(key: string, value: string | boolean) {
    onChange({ ...values, [key]: value });
  }

  return (
    <div className="samba-config-form">
      {sambaConfigFields.map((field) => {
        const id = `samba-${field.key.replace(/[^a-z0-9]+/gi, '-').toLowerCase()}`;
        const current = values[field.key];
        const label = t(labelKeys[field.key] ?? field.key);
        const help = t(helpKeys[field.key] ?? field.key);
        let control: ReactNode;

        if (field.kind === 'boolean') {
          control = (
            <input
              id={id}
              type="checkbox"
              checked={current === true}
              disabled={disabled}
              onChange={(event) => update(field.key, event.target.checked)}
            />
          );
        } else if (field.kind === 'select') {
          const options = field.options ?? [];
          const currentValue = String(current ?? '');
          control = (
            <select
                            id={id}
                            value={currentValue}
                            disabled={disabled}
                            onChange={(event) => update(field.key, event.target.value)}
                          >
                            {options.length > 0 && currentValue === '' && <option value="">{t('app.sambaDefault')}</option>}
                            {options.map((option) => (
                <option key={option} value={option}>
                  {t(optionLabelKeys[field.key]?.[option] ?? option)}
                </option>
              ))}
              {!options.includes(currentValue) && currentValue !== '' && <option value={currentValue}>{currentValue}</option>}
            </select>
          );
        } else if (field.kind === 'number') {
          control = (
            <input
              id={id}
              type="number"
              min={0}
              value={String(current ?? '')}
              disabled={disabled}
              onChange={(event) => update(field.key, event.target.value)}
            />
          );
        } else {
          control = (
            <input
              id={id}
              type="text"
              value={String(current ?? '')}
              placeholder={field.placeholder}
              disabled={disabled}
              autoComplete="off"
              onChange={(event) => update(field.key, event.target.value)}
            />
          );
        }

        return (
          <SettingField key={field.key} id={id} label={label} help={help}>
            {control}
          </SettingField>
        );
      })}
    </div>
  );
}