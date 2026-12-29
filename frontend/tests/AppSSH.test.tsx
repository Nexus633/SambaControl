// @vitest-environment jsdom
import { afterEach, describe, expect, it } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import App from '../src/App';
import { installBackend, readyHostFacts } from './fixtures';

afterEach(() => {
  cleanup();
  localStorage.clear();
  Object.defineProperty(window, 'go', { configurable: true, value: undefined });
});

async function renderWithProfile() {
  render(<App />);
  await waitFor(() => expect(screen.getByRole('button', { name: /^NAS Zuhause/ })).toBeTruthy());
}

describe('SSH connection and host preflight', () => {
  it('connects with an ephemeral password and disconnects without saving credentials', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'correct horse battery staple' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));

    await within(screen.getByRole('banner')).findByText('Verbunden');
    expect(backend.ConnectServer).toHaveBeenCalledWith('srv-1', {
      name: 'NAS Zuhause', host: '192.168.1.20', port: 22, username: 'samba-admin',
    }, { method: 'password', password: 'correct horse battery staple' });

    fireEvent.click(screen.getByRole('button', { name: 'Verbindung trennen' }));
    const confirmation = screen.getByRole('alertdialog', { name: 'SSH-Verbindung trennen?' });
    expect(backend.DisconnectServer).not.toHaveBeenCalled();
    fireEvent.click(within(confirmation).getByRole('button', { name: 'Verbindung trennen' }));
    await within(screen.getByRole('banner')).findByText('Nicht verbunden');
    expect(backend.DisconnectServer).toHaveBeenCalledWith('srv-1');
  });

  it('requires explicit fingerprint confirmation before retrying an unknown host', async () => {
    const backend = installBackend();
    backend.ConnectServer
      .mockResolvedValueOnce({
        connected: false,
        requiresTrust: true,
        fingerprint: 'SHA256:verified-out-of-band',
        publicKey: 'encoded-public-key',
      })
      .mockResolvedValueOnce({ connected: true, requiresTrust: false });
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'correct horse battery staple' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    expect(await screen.findByText('SHA256:verified-out-of-band')).toBeTruthy();
    expect(backend.ConnectServer).toHaveBeenCalledTimes(1);

    fireEvent.click(screen.getByRole('button', { name: 'Fingerabdruck vertrauen und erneut verbinden' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');
    expect(backend.TrustServerHostKey).toHaveBeenCalledWith({
      name: 'NAS Zuhause', host: '192.168.1.20', port: 22, username: 'samba-admin',
    }, 'encoded-public-key');
    expect(backend.ConnectServer).toHaveBeenCalledTimes(2);
  });

  it('shows a connection error without changing the disconnected state', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockRejectedValue(new Error('SSH authentication failed'));
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'wrong-password' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));

    expect((await screen.findByRole('alert')).textContent).toContain('SSH authentication failed');
    expect(within(screen.getByRole('banner')).getByText('Nicht verbunden')).toBeTruthy();
  });

  it('keeps the workspace rendered when a successful host probe serializes nil warnings', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ProbeServer.mockResolvedValue({ ...readyHostFacts, warnings: null });
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));

    await within(screen.getByRole('banner')).findByText('Verbunden');
    expect(screen.getByRole('heading', { name: 'Freigaben', level: 1 })).toBeTruthy();
    expect(screen.queryByText('Bereit für Samba-Control')).toBeNull();
    fireEvent.click(screen.getByRole('tab', { name: 'System & Status' }));
    expect(await screen.findByText('Bereit für Samba-Control')).toBeTruthy();
  });

  it('selects a private key from the native file dialog and preserves the path on cancel', async () => {
    const backend = installBackend();
    const selectedPath = 'C:\\Users\\Andre\\.ssh\\id_ed25519';
    backend.SelectPrivateKeyFile.mockResolvedValueOnce(selectedPath).mockResolvedValueOnce('');
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('Authentifizierung'), { target: { value: 'private-key' } });
    fireEvent.click(screen.getByRole('button', { name: 'Durchsuchen…' }));
    expect(await screen.findByDisplayValue(selectedPath)).toBeTruthy();
    expect(backend.SelectPrivateKeyFile).toHaveBeenNthCalledWith(
      1,
      'Privaten SSH-Schlüssel auswählen',
      'OpenSSH-/PEM-Schlüssel',
      'Alle Dateien',
    );

    fireEvent.click(screen.getByRole('button', { name: 'Durchsuchen…' }));
    expect(await screen.findByDisplayValue(selectedPath)).toBeTruthy();
    expect(backend.SelectPrivateKeyFile).toHaveBeenCalledTimes(2);
  });

  it('sends private-key authentication details only for the active connection attempt', async () => {
    const backend = installBackend();
    backend.SelectPrivateKeyFile.mockResolvedValueOnce('C:\\Users\\Andre\\.ssh\\id_ed25519');
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('Authentifizierung'), { target: { value: 'private-key' } });
    const keyInput = screen.getByLabelText('Pfad zum privaten Schlüssel') as HTMLInputElement;
    expect(keyInput.readOnly).toBe(true);
    fireEvent.click(screen.getByRole('button', { name: 'Durchsuchen…' }));
    expect(await screen.findByDisplayValue('C:\\Users\\Andre\\.ssh\\id_ed25519')).toBeTruthy();
    fireEvent.change(screen.getByLabelText('Schlüssel-Passphrase'), { target: { value: 'temporary-passphrase' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));

    await within(screen.getByRole('banner')).findByText('Verbunden');
    expect(backend.ConnectServer).toHaveBeenCalledWith('srv-1', {
      name: 'NAS Zuhause', host: '192.168.1.20', port: 22, username: 'samba-admin',
    }, {
      method: 'private-key',
      privateKeyPath: 'C:\\Users\\Andre\\.ssh\\id_ed25519',
      privateKeyPassphrase: 'temporary-passphrase',
    });
  });

  it('asks for a key passphrase in the manual dialog and reconnects', async () => {
    const backend = installBackend();
    backend.SelectPrivateKeyFile.mockResolvedValueOnce('C:\\Users\\Andre\\.ssh\\id_ed25519');
    backend.ConnectServer
      .mockResolvedValueOnce({ connected: false, requiresTrust: false, requiresPassphrase: true })
      .mockResolvedValueOnce({ connected: true, requiresTrust: false });
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('Authentifizierung'), { target: { value: 'private-key' } });
    fireEvent.click(screen.getByRole('button', { name: 'Durchsuchen…' }));
    expect(await screen.findByDisplayValue('C:\\Users\\Andre\\.ssh\\id_ed25519')).toBeTruthy();
    fireEvent.change(screen.getByLabelText('Schlüssel-Passphrase'), { target: { value: 'key-passphrase' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    expect(await screen.findByText('Passphrase erforderlich')).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    await waitFor(() => expect(backend.ConnectServer).toHaveBeenCalledTimes(2));
    expect(backend.ConnectServer).toHaveBeenLastCalledWith('srv-1', {
      name: 'NAS Zuhause', host: '192.168.1.20', port: 22, username: 'samba-admin',
    }, {
      method: 'private-key',
      privateKeyPath: 'C:\\Users\\Andre\\.ssh\\id_ed25519',
      privateKeyPassphrase: 'key-passphrase',
    });
    await within(screen.getByRole('banner')).findByText('Verbunden');
  });

  it('runs the read-only host preflight after connecting and displays detected facts', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    expect(document.activeElement).toBe(screen.getByLabelText('SSH-Passwort'));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));

    await within(screen.getByRole('banner')).findByText('Verbunden');
    expect(backend.ProbeServer).toHaveBeenCalledWith('srv-1');
    fireEvent.click(screen.getByRole('tab', { name: 'System & Status' }));
    expect(await screen.findByText('Debian GNU/Linux 12')).toBeTruthy();
    expect(screen.getByText('Bereit für Samba-Control')).toBeTruthy();
    expect(screen.getByText('4.17.12')).toBeTruthy();
    expect(screen.getByText('/etc/samba/smb.conf')).toBeTruthy();
  });

  it('shows missing Samba prerequisites and keeps the preflight blocked', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ProbeServer.mockResolvedValue({
      ...readyHostFacts,
      smbdPath: '',
      preflightPassed: false,
      ready: false,
      warnings: ['smbd wurde nicht gefunden.'],
    });
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));

    expect(await screen.findByText('Host-Prüfung unvollständig')).toBeTruthy();
    expect(screen.getByText('smbd wurde nicht gefunden.')).toBeTruthy();
    expect(backend.ListShares).not.toHaveBeenCalled();
    expect(screen.getByRole('heading', { name: 'Server-Einrichtung erforderlich' })).toBeTruthy();
    expect(screen.getByRole('dialog')).toBeTruthy();
  });

  it('requires confirmation before disconnecting an SSH session', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');

    fireEvent.click(screen.getByRole('button', { name: 'Verbindung trennen' }));
    const confirmation = screen.getByRole('alertdialog', { name: 'SSH-Verbindung trennen?' });
    expect(backend.DisconnectServer).not.toHaveBeenCalled();
    expect(within(screen.getByRole('banner')).getByText('Verbunden')).toBeTruthy();
    fireEvent.click(within(confirmation).getByRole('button', { name: 'Abbrechen' }));
    expect(backend.DisconnectServer).not.toHaveBeenCalled();
    expect(within(screen.getByRole('banner')).getByText('Verbunden')).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: 'Verbindung trennen' }));
    fireEvent.click(within(screen.getByRole('alertdialog')).getByRole('button', { name: 'Verbindung trennen' }));
    await within(screen.getByRole('banner')).findByText('Nicht verbunden');
    expect(backend.DisconnectServer).toHaveBeenCalledWith('srv-1');
  });

  it('renders when the host probe returns null command arrays', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ProbeServer.mockResolvedValue({
      ...readyHostFacts,
      ready: false,
      installCommands: null,
      serviceCommands: null,
      missingPackages: ['acl'],
      missingCommands: [],
      issues: ['Paket fehlt: acl'],
    });
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));

    const dialog = await screen.findByRole('dialog', { name: /NAS Zuhause einrichten/i });
    const manualButton = within(dialog).getByRole('button', { name: 'Manuell vorbereiten' });
    expect(manualButton.hasAttribute('disabled')).toBe(true);
  });

  it('prepares a server only after showing the planned package commands', async () => {
    const backend = installBackend();
    const incomplete = {
      ...readyHostFacts,
      ready: false,
      missingCommands: ['setfacl', 'getfacl'],
      missingPackages: ['acl'],
      installCommands: ['apt-get update', 'apt-get install -y acl'],
      serviceCommands: [],
      aclStatus: 'missing',
      issues: ['Fehlt: setfacl', 'Paket fehlt: acl'],
    };
    backend.ProbeServer.mockResolvedValueOnce(incomplete);
    backend.PrepareServer.mockResolvedValue({ ...readyHostFacts, ready: true, missingCommands: [], missingPackages: [], installCommands: [], issues: [] });
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');

    const dialog = await screen.findByRole('dialog', { name: /NAS Zuhause einrichten/i });
    expect(within(dialog).getByText(/System & Voraussetzungen prüfen/)).toBeTruthy();
    expect(within(dialog).getByText(/Pakete installieren/)).toBeTruthy();
    expect(within(dialog).getByText(/apt-get install -y acl/)).toBeTruthy();
    expect(backend.ListShares).not.toHaveBeenCalled();

    fireEvent.click(within(dialog).getByRole('button', { name: 'Vorbereitung ausführen' }));

    await waitFor(() => expect(backend.PrepareServer).toHaveBeenCalledWith('srv-1'));
    await waitFor(() => expect(backend.ListShares).toHaveBeenCalledWith('srv-1'));
    expect(await within(dialog).findByText(/Einrichtung abgeschlossen/)).toBeTruthy();
    fireEvent.click(within(dialog).getByRole('button', { name: 'Fertigstellen' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    fireEvent.click(screen.getByRole('tab', { name: 'System & Status' }));
    expect(await screen.findByText('Bereit für Samba-Control')).toBeTruthy();
  });

  it('enables preparation when Samba and ACL are installed but smb.d layout is missing', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ProbeServer.mockResolvedValueOnce({
      ...readyHostFacts,
      ready: false,
      configPrepared: false,
      installCommands: [],
      serviceCommands: [],
      missingPackages: [],
      missingCommands: [],
      issues: ['Samba-Konfigurationsstruktur (/etc/samba/smb.d, /etc/samba/backups) ist noch nicht eingerichtet.'],
    });
    backend.PrepareServer.mockResolvedValue({ ...readyHostFacts, ready: true, configPrepared: true });
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');

    const dialog = await screen.findByRole('dialog', { name: /NAS Zuhause einrichten/i });
    expect(within(dialog).getByText(/mkdir -p \/etc\/samba\/smb\.d \/etc\/samba\/backups/)).toBeTruthy();
    const runButton = within(dialog).getByRole('button', { name: 'Vorbereitung ausführen' });
    expect(runButton.hasAttribute('disabled')).toBe(false);
    fireEvent.click(runButton);

    await waitFor(() => expect(backend.PrepareServer).toHaveBeenCalledWith('srv-1'));
    expect(await within(dialog).findByText(/Einrichtung abgeschlossen/)).toBeTruthy();
    fireEvent.click(within(dialog).getByRole('button', { name: 'Fertigstellen' }));
    fireEvent.click(screen.getByRole('tab', { name: 'System & Status' }));
    expect(await screen.findByText('Bereit für Samba-Control')).toBeTruthy();
  });
});
