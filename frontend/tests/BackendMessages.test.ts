import { describe, expect, it } from 'vitest';
import de from '../src/lang/de.json';
import en from '../src/lang/en.json';
import { formatBackendError, translateBackendText } from '../src/lib/backendMessages';

function makeT(dict: Record<string, string>) {
  return (key: string, vars?: Record<string, string | number>) => {
    const template = dict[key] ?? key;
    if (!vars) return template;
    return template.replace(/\{(\w+)\}/g, (m, k: string) => (k in vars ? String(vars[k]) : m));
  };
}

describe('backendMessages translation', () => {
  const tEn = makeT(en);
  const tDe = makeT(de);

  it('translates German-origin domain errors into English', () => {
    expect(translateBackendText('Freigabe "media" existiert bereits', tEn)).toBe(
      'Share "media" already exists.',
    );
    expect(translateBackendText('Verzeichnis existiert nicht: /srv/Mein Ordner', tEn)).toBe(
      'Directory does not exist: /srv/Mein Ordner',
    );
    expect(
      translateBackendText('Netzlaufwerk Z: konnte nicht verbunden werden. Benutzername oder Passwort sind falsch (Fehler 1326).', tEn),
    ).toBe('Network drive Z: could not be connected. Username or password is incorrect (error 1326).');
  });

  it('translates English-origin backend errors into German', () => {
    expect(translateBackendText('desktop-app-required', tDe)).toBe(
      'SSH-Verbindungen sind nur in der Desktop-Anwendung verfügbar.',
    );
    expect(
      translateBackendText('SSH host key does not match known_hosts; verify the server identity before changing trusted keys', tDe),
    ).toBe(
      'Der SSH-Host-Key stimmt nicht mit known_hosts überein; prüfe die Server-Identität, bevor du den vertrauenswürdigen Schlüssel ersetzt.',
    );
    expect(translateBackendText('GitHub release check returned HTTP 404', tDe)).toBe(
      'GitHub-Release-Abfrage lieferte HTTP 404.',
    );
  });

  it('translates hostprobe issues, warnings, and DirectoryAccessIssue reasons', () => {
    expect(translateBackendText('Paket fehlt: samba', tEn)).toBe('Missing package: samba');
    expect(translateBackendText('Dienst nicht aktiv: smbd', tEn)).toBe('Service not active: smbd');
    expect(translateBackendText('smbd wurde nicht gefunden.', tEn)).toBe('smbd was not found.');
    expect(translateBackendText('kein Schreibrecht: permission denied', tEn)).toBe(
      'No write permission: permission denied',
    );
    expect(translateBackendText('no Samba log entries found', tDe)).toBe(
      'Keine Samba-Logeinträge gefunden.',
    );
    expect(
      translateBackendText('SELinux-Verwaltung fehlt auf dem Server (Paket policycoreutils-python-utils installieren)', tEn),
    ).toBe('SELinux management is missing on the server (install package policycoreutils-python-utils).');
    expect(translateBackendText('SELinux-Kontext ist default_t statt samba_share_t', tEn)).toBe(
      'SELinux context is default_t instead of samba_share_t.',
    );
    expect(
      translateBackendText('SELinux-Kontext samba_share_t darf nicht auf das Systemverzeichnis /etc/samba angewendet werden', tEn),
    ).toBe('SELinux context samba_share_t must not be applied to system directory /etc/samba.');
    expect(
      translateBackendText('SELinux-Kontext für /srv blieb var_t statt samba_share_t', tEn),
    ).toBe('SELinux context for /srv remained var_t instead of samba_share_t.');
    expect(
      translateBackendText('keine aktive Firewall (firewalld oder ufw) erkannt', tEn),
    ).toBe('No active firewall (firewalld or ufw) detected.');
    expect(
      translateBackendText('Firewall-Freigabe (firewalld) fehlgeschlagen: denied', tEn),
    ).toBe('Firewall rule (firewalld) failed: denied');
    expect(
      translateBackendText('Firewall-Entfernung (firewalld) fehlgeschlagen: denied', tEn),
    ).toBe('Firewall removal (firewalld) failed: denied');
    expect(
      translateBackendText('network-drive-port-unreachable: 192.168.178.115', tEn),
    ).toBe('Server 192.168.178.115 is unreachable on SMB port 445 (timed out). Check network connectivity and the server firewall.');
    expect(
      translateBackendText('Papierkorb-Ordnername ist ungültig', tEn),
    ).toBe('Recycle Bin folder name is invalid.');
  });

  it('formats Error instances with fallback when empty', () => {
    expect(formatBackendError(new Error('Ordner existiert bereits: /srv/data'), tEn, 'Fallback')).toBe(
      'Folder already exists: /srv/data',
    );
    expect(formatBackendError({}, tEn, 'Fallback')).toBe('Fallback');
  });
});
