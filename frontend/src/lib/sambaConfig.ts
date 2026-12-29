export type SambaConfigField = {
  key: string;
  kind: 'text' | 'number' | 'boolean' | 'select';
  options?: string[];
  default?: string | boolean;
  required?: boolean;
  placeholder?: string;
};

export type SambaConfigValues = Record<string, string | boolean>;

export const sambaConfigFields: SambaConfigField[] = [
  { key: 'workgroup', kind: 'text', default: 'WORKGROUP', required: true },
  { key: 'server string', kind: 'text' },
  { key: 'security', kind: 'select', options: ['user', 'share', 'domain', 'ads'], default: 'user' },
  { key: 'map to guest', kind: 'select', options: ['Never', 'Bad User', 'Bad Password'], default: 'Bad User' },
  {
    key: 'server role',
    kind: 'select',
    options: [
      'standalone member',
      'member server',
      'active directory domain controller',
      'active directory member',
      'cluster member',
      'standby server',
    ],
    default: 'standalone member',
  },
  { key: 'dns proxy', kind: 'boolean', default: true },
  { key: 'disable netbios', kind: 'boolean', default: false },
  { key: 'hosts allow', kind: 'text', placeholder: '10.0.0.5, 192.168.1.0/24' },
  { key: 'hosts deny', kind: 'text', placeholder: '10.0.0.5' },
  {
    key: 'server min protocol',
    kind: 'select',
    options: ['SMB2', 'SMB2_02', 'SMB2_10', 'SMB3', 'SMB3_00', 'SMB3_11', 'SMB3_12', 'SMB3_13', 'SMB3_14', 'SMB3_15', 'NT1'],
  },
  { key: 'passdb backend', kind: 'text', default: 'tdbsam' },
  { key: 'log file', kind: 'text', placeholder: '/var/log/samba/log.%m' },
  { key: 'log level', kind: 'select', options: ['0', '1', '2', '3'], default: '0' },
  { key: 'max log size', kind: 'number', default: '5000' },
  { key: 'panic action', kind: 'text', placeholder: '/usr/sbin/smbpanic %d' },
  { key: 'interfaces', kind: 'text' },
  { key: 'bind interfaces only', kind: 'boolean', default: false },
  { key: 'unix extensions', kind: 'boolean', default: true },
  { key: 'disable rpc', kind: 'boolean', default: false },
];

const sectionPattern = /^\s*\[([^\]]+)\]\s*$/;

function sectionStart(lines: string[], name: string): number {
  const wanted = name.toLowerCase();
  for (let index = 0; index < lines.length; index += 1) {
    const match = lines[index].match(sectionPattern);
    if (match && match[1].trim().toLowerCase() === wanted) return index;
  }
  return -1;
}

function sectionEnd(lines: string[], start: number): number {
  for (let index = start + 1; index < lines.length; index += 1) {
    if (sectionPattern.test(lines[index])) return index;
  }
  return lines.length;
}

function configKey(line: string): string {
  const trimmed = line.trim();
  if (!trimmed || trimmed.startsWith('#') || trimmed.startsWith(';')) return '';
  const separator = trimmed.indexOf('=');
  if (separator < 0) return '';
  return trimmed.slice(0, separator).trim().toLowerCase();
}

function parseBoolean(value: string): boolean | string {
  const normalized = value.toLowerCase();
  if (['yes', 'true', '1'].includes(normalized)) return true;
  if (['no', 'false', '0'].includes(normalized)) return false;
  return value;
}

export function parseSambaConfig(content: string, fields: SambaConfigField[] = sambaConfigFields): SambaConfigValues {
  const values: SambaConfigValues = {};
  for (const field of fields) {
    values[field.key] = field.default ?? (field.kind === 'boolean' ? false : '');
  }

  const lines = content.split('\n');
  const start = sectionStart(lines, 'global');
  if (start < 0) return values;
  const end = sectionEnd(lines, start);

  for (let index = start + 1; index < end; index += 1) {
    const key = configKey(lines[index]);
    if (!key) continue;
    const separator = lines[index].indexOf('=');
    const value = lines[index].slice(separator + 1).trim();
    const field = fields.find((candidate) => candidate.key === key);
    if (!field) continue;
    values[key] = field.kind === 'boolean' ? parseBoolean(value) : value;
  }
  return values;
}

function sameValue(left: string | boolean | undefined, right: string | boolean | undefined): boolean {
  if (typeof left === 'boolean' || typeof right === 'boolean') {
    return left === right;
  }
  return String(left ?? '') === String(right ?? '');
}

function renderValue(field: SambaConfigField, value: string | boolean | undefined): string | null {
  if (value === undefined || value === '') {
    return field.required ? '' : null;
  }
  if (field.kind === 'boolean') {
    return value ? 'yes' : 'no';
  }
  return String(value);
}

export function buildSambaConfig(
  content: string,
  values: SambaConfigValues,
  fields: SambaConfigField[] = sambaConfigFields,
): string {
  const original = parseSambaConfig(content, fields);
  const updates = fields
    .map((field) => {
      const value = values[field.key] ?? field.default ?? (field.kind === 'boolean' ? false : '');
      if (sameValue(value, original[field.key])) return null;
      const rendered = renderValue(field, value);
      if (rendered === null) return [field.key, null] as const;
      if (rendered === '') return [field.key, ''] as const;
      return [field.key, rendered] as const;
    })
    .filter((entry): entry is readonly [string, string | null] => entry !== null);

  if (updates.length === 0) return content;

  const lines = content.split('\n');
  const start = sectionStart(lines, 'global');
  if (start < 0) {
    const block = ['[global]', ...updates.map(([key, value]) => (value === null ? null : `\t${key} = ${value}`)).filter((line): line is string => line !== '')];
    return `${block.join('\n')}\n${content.replace(/^\n*/, '')}`;
  }

  const end = sectionEnd(lines, start);
  const changes = new Map(updates);
  const kept: string[] = [];
  for (let index = start + 1; index < end; index += 1) {
    const key = configKey(lines[index]);
    if (key && changes.has(key)) continue;
    kept.push(lines[index]);
  }
  const additions = updates
    .map(([key, value]) => (value === null ? null : `\t${key} = ${value}`))
    .filter((line): line is string => line !== null);
  return [...lines.slice(0, start + 1), ...kept, ...additions, ...lines.slice(end)].join('\n');
}