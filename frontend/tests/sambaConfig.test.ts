import { describe, expect, it } from 'vitest';
import { buildSambaConfig, parseSambaConfig } from '../src/lib/sambaConfig';

const config = `[global]
   workgroup = LAB
   security = user
   dns proxy = no
   server string = NAS

# keep this comment
[public]
   path = /srv/public
   read only = yes
`;

describe('samba config helper', () => {
  it('reads global values and converts booleans', () => {
    const values = parseSambaConfig(config);
    expect(values['workgroup']).toBe('LAB');
    expect(values.security).toBe('user');
    expect(values['dns proxy']).toBe(false);
    expect(values['server string']).toBe('NAS');
    expect(values['max log size']).toBe('5000');
  });

  it('leaves unrelated sections and comments untouched', () => {
    const values = parseSambaConfig(config);
    const next = buildSambaConfig(config, { ...values, workgroup: 'EDIT', 'dns proxy': true, 'server string': 'NAS New' });
    expect(next).toContain('workgroup = EDIT');
    expect(next).toContain('dns proxy = yes');
    expect(next).toContain('server string = NAS New');
    expect(next).toContain('# keep this comment');
    expect(next).toContain('[public]');
    expect(next).toContain('path = /srv/public');
    expect(next.match(/workgroup =/g)).toHaveLength(1);
    expect(next.match(/dns proxy =/g)).toHaveLength(1);
  });

  it('preserves the managed include when global settings are saved', () => {
    const withInclude = config.replace(
      '   security = user\n',
      '   include = /etc/samba/smb.d/managed-includes.conf\n   security = user\n',
    );
    const values = parseSambaConfig(withInclude);
    const next = buildSambaConfig(withInclude, { ...values, workgroup: 'EDIT' });
    expect(next).toContain('include = /etc/samba/smb.d/managed-includes.conf');
    expect(next.match(/include =/g)).toHaveLength(1);
  });

  it('removes optional keys when they are cleared', () => {
    const values = parseSambaConfig(config);
    const next = buildSambaConfig(config, { ...values, 'server string': '' });
    expect(next).not.toContain('server string');
    expect(next).toContain('[public]');
  });

  it('returns the original content when nothing changed', () => {
    expect(buildSambaConfig(config, parseSambaConfig(config))).toBe(config);
  });

  it('adds a global section when the main file has none', () => {
    const values = parseSambaConfig('[public]\n   path = /srv/public\n');
    values.workgroup = 'NEWGROUP';
    const next = buildSambaConfig('[public]\n   path = /srv/public\n', values);
    expect(next.startsWith('[global]')).toBe(true);
    expect(next).toContain('[public]');
    expect(next).toContain('workgroup = NEWGROUP');
  });
});