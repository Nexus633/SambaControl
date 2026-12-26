// @vitest-environment jsdom
import { afterEach, describe, expect, it } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { vi } from 'vitest';
import App from '../src/App';
import { installBackend, readyHostFacts, savedProfile } from './fixtures';

afterEach(() => {
  cleanup();
  localStorage.clear();
  Object.defineProperty(window, 'go', { configurable: true, value: undefined });
});

function selectView(name: string) {
  fireEvent.click(screen.getByRole('tab', { name }));
}

async function renderWithProfile() {
  render(<App />);
  await waitFor(() => expect(screen.getByRole('button', { name: /^NAS Zuhause/ })).toBeTruthy());
}

describe('server profile workspace', () => {
  it('shows an empty workspace and the disconnected state', async () => {
    const backend = installBackend();
    backend.ListServerProfiles.mockResolvedValue([]);
    render(<App />);

    expect(screen.getByRole('heading', { name: 'Freigaben', level: 1 })).toBeTruthy();
    expect(within(screen.getByRole('banner')).getByText('Nicht verbunden')).toBeTruthy();
    expect(await screen.findByText('Noch keine Server hinterlegt')).toBeTruthy();
  });

  it('requires server name, host, username, and a valid port before saving', () => {
    render(<App />);
    fireEvent.click(screen.getByRole('button', { name: 'Server hinzufügen' }));
    fireEvent.click(screen.getByRole('button', { name: 'Server speichern' }));

    expect(screen.getByRole('alert').textContent).toContain('Servername ist erforderlich');
    expect(screen.getByRole('dialog')).toBeTruthy();
  });

  it('saves a valid profile without persisting authentication secrets', async () => {
    const backend = installBackend();
    await renderWithProfile();
    fireEvent.click(screen.getByRole('button', { name: 'Server hinzufügen' }));
    fireEvent.change(screen.getByLabelText('Servername'), { target: { value: 'NAS Zuhause' } });
    fireEvent.change(screen.getByLabelText('Hostname oder IP'), { target: { value: '192.168.1.20' } });
    fireEvent.change(screen.getByLabelText('SSH-Benutzer'), { target: { value: 'samba-admin' } });
    fireEvent.change(screen.getByLabelText('SSH-Port'), { target: { value: '22' } });
    fireEvent.click(screen.getByRole('button', { name: 'Server speichern' }));

    const selectedServer = screen.getByRole('button', { pressed: true });
    expect(within(selectedServer).getByText('NAS Zuhause')).toBeTruthy();
    expect(within(selectedServer).getByText('192.168.1.20')).toBeTruthy();
    expect(within(screen.getByRole('banner')).getByText('Nicht verbunden')).toBeTruthy();
    const saved = await backend.ListServerProfiles();
    expect(saved).toEqual(
      expect.arrayContaining([
        expect.objectContaining({ name: 'NAS Zuhause', host: '192.168.1.20', port: 22, username: 'samba-admin' }),
      ]),
    );
    expect(JSON.stringify(saved)).not.toContain('password');
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
  });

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

    expect(await screen.findByText('Bereit für Samba-Control')).toBeTruthy();
    expect(screen.getByRole('heading', { name: 'Freigaben', level: 1 })).toBeTruthy();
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
    expect(backend.SelectPrivateKeyFile).toHaveBeenCalledTimes(1);

    fireEvent.click(screen.getByRole('button', { name: 'Durchsuchen…' }));
    expect(await screen.findByDisplayValue(selectedPath)).toBeTruthy();
    expect(backend.SelectPrivateKeyFile).toHaveBeenCalledTimes(2);
  });

  it('sends private-key authentication details only for the active connection attempt', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('Authentifizierung'), { target: { value: 'private-key' } });
    fireEvent.change(screen.getByLabelText('Pfad zum privaten Schlüssel'), { target: { value: 'C:\\Users\\Andre\\.ssh\\id_ed25519' } });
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
    backend.ConnectServer
      .mockResolvedValueOnce({ connected: false, requiresTrust: false, requiresPassphrase: true })
      .mockResolvedValueOnce({ connected: true, requiresTrust: false });
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('Authentifizierung'), { target: { value: 'private-key' } });
    fireEvent.change(screen.getByLabelText('Pfad zum privaten Schlüssel'), { target: { value: 'C:\\Users\\Andre\\.ssh\\id_ed25519' } });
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

    expect(await screen.findByText('Debian GNU/Linux 12')).toBeTruthy();
    expect(screen.getByText('Bereit für Samba-Control')).toBeTruthy();
    expect(screen.getByText('4.17.12')).toBeTruthy();
    expect(screen.getByText('/etc/samba/smb.conf')).toBeTruthy();
    expect(backend.ProbeServer).toHaveBeenCalledWith('srv-1');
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
    expect(screen.getByRole('button', { name: /Freigabe hinzufügen/ }).hasAttribute('disabled')).toBe(false);
  });

  it('rejects invalid ports and hosts containing shell/path separators', () => {
    render(<App />);
    fireEvent.click(screen.getByRole('button', { name: 'Server hinzufügen' }));
    fireEvent.change(screen.getByLabelText('Servername'), { target: { value: 'NAS Zuhause' } });
    fireEvent.change(screen.getByLabelText('Hostname oder IP'), { target: { value: 'nas.example.internal' } });
    fireEvent.change(screen.getByLabelText('SSH-Benutzer'), { target: { value: 'samba-admin' } });
    fireEvent.change(screen.getByLabelText('SSH-Port'), { target: { value: '65536' } });
    fireEvent.click(screen.getByRole('button', { name: 'Server speichern' }));
    expect(screen.getByRole('alert').textContent).toContain('SSH-Port muss zwischen 1 und 65535 liegen');

    fireEvent.change(screen.getByLabelText('SSH-Port'), { target: { value: '22' } });
    fireEvent.change(screen.getByLabelText('Hostname oder IP'), { target: { value: 'nas.example;touch' } });
    fireEvent.click(screen.getByRole('button', { name: 'Server speichern' }));
    expect(screen.getByRole('alert').textContent).toContain('Hostname oder IP enthält ungültige Zeichen');
  });

  it('shows an empty workspace when the profile store is empty', async () => {
    const backend = installBackend();
    backend.ListServerProfiles.mockResolvedValue([]);
    render(<App />);

    expect(screen.getByRole('heading', { name: 'Freigaben', level: 1 })).toBeTruthy();
    expect(await screen.findByText('Noch keine Server hinterlegt')).toBeTruthy();
    expect(within(screen.getByRole('banner')).getByText('Nicht verbunden')).toBeTruthy();
  });

  it('requires confirmation before removing a server profile', async () => {
    const backend = installBackend();
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'Serverprofil entfernen: NAS Zuhause' }));
    const confirmation = screen.getByRole('alertdialog', { name: 'Serverprofil löschen?' });
    expect(within(confirmation).getByText(/bleiben unverändert/i)).toBeTruthy();
    expect(screen.getByRole('button', { pressed: true })).toBeTruthy();
    expect(await backend.ListServerProfiles()).toEqual([savedProfile]);

    fireEvent.click(within(confirmation).getByRole('button', { name: 'Abbrechen' }));
    expect(screen.queryByRole('alertdialog')).toBeNull();
    expect(screen.getByRole('button', { pressed: true })).toBeTruthy();
    expect(await backend.ListServerProfiles()).toEqual([savedProfile]);

    fireEvent.click(screen.getByRole('button', { name: 'Serverprofil entfernen: NAS Zuhause' }));
    fireEvent.click(within(screen.getByRole('alertdialog')).getByRole('button', { name: 'Profil löschen' }));
    expect(await screen.findByText(/entfernt/)).toBeTruthy();
    expect(await backend.ListServerProfiles()).toEqual([]);
    await waitFor(() => expect(screen.queryByText(/NAS Zuhause/)).toBeNull());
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

  it('lists Samba users and deletes only after confirmation', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ListSambaUsers.mockResolvedValue([{ name: 'samba-test', uid: '1000' }]);
    
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');
    selectView('Samba-Benutzer');

    expect(await screen.findByText('samba-test')).toBeTruthy();
    expect(screen.getByText('1000')).toBeTruthy();
    expect(backend.ListSambaUsers).toHaveBeenCalledWith('srv-1');

    fireEvent.click(screen.getByRole('button', { name: 'Löschen' }));
    const confirmation = screen.getByRole('alertdialog', { name: 'Samba-Benutzer löschen?' });
    expect(backend.DeleteSambaUser).not.toHaveBeenCalled();
    fireEvent.click(within(confirmation).getByRole('button', { name: 'Abbrechen' }));
    expect(backend.DeleteSambaUser).not.toHaveBeenCalled();

    backend.ListSambaUsers.mockResolvedValue([]);
    fireEvent.click(screen.getByRole('button', { name: 'Löschen' }));
    fireEvent.click(within(screen.getByRole('alertdialog', { name: 'Samba-Benutzer löschen?' })).getByRole('button', { name: 'Benutzer löschen' }));
    await waitFor(() => expect(backend.DeleteSambaUser).toHaveBeenCalledWith('srv-1', 'samba-test'));
    await waitFor(() => expect(screen.queryByText('samba-test')).toBeNull());
    expect(await screen.findByText('Benutzer gelöscht und offene SMB-Sitzungen geschlossen.')).toBeTruthy();
  });

  it('creates a Samba user and refreshes the list', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ListSambaUsers.mockResolvedValueOnce([]).mockResolvedValue([{ name: 'alice', uid: '1001' }]);
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');
    selectView('Samba-Benutzer');
    await screen.findByText('Keine Samba-Benutzer sichtbar');

    fireEvent.click(screen.getByRole('button', { name: 'Benutzer anlegen' }));
    const dialog = screen.getByRole('dialog', { name: 'Samba-Benutzer anlegen' });
    fireEvent.change(within(dialog).getByLabelText('Benutzername'), { target: { value: 'alice' } });
    fireEvent.change(within(dialog).getByLabelText('Passwort'), { target: { value: 'samba-secret' } });
    fireEvent.change(within(dialog).getByLabelText('Passwort bestätigen'), { target: { value: 'samba-secret' } });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Benutzer anlegen' }));

    await waitFor(() => expect(backend.CreateSambaUser).toHaveBeenCalledWith('srv-1', 'alice', 'samba-secret'));
    expect(await screen.findByText('alice')).toBeTruthy();
    expect(await screen.findByText('Benutzer alice angelegt.')).toBeTruthy();
    expect(screen.queryByRole('dialog', { name: 'Samba-Benutzer anlegen' })).toBeNull();

    backend.GetAppLogs.mockResolvedValue([
      { timestamp: new Date().toISOString(), level: 'info', message: 'Samba-Benutzer "alice" angelegt.' },
    ]);
    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));
    fireEvent.click(screen.getByRole('tab', { name: 'Logs' }));
    expect(await screen.findByText('Samba-Benutzer "alice" angelegt.')).toBeTruthy();
  });

  it('toggles special shares from app settings', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ListShares.mockResolvedValue([
      { name: 'public', path: '/srv/samba/public', comment: 'Shared files', readOnly: false, validUsers: 'samba-test', special: false, available: true },
      { name: 'homes', path: '/home', comment: 'Home Directories', readOnly: false, validUsers: '%users', special: true, available: true },
    ]);
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');
    expect(screen.queryByText('/home')).toBeNull();

    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));
    fireEvent.click(screen.getByRole('checkbox', { name: 'Sonderfreigaben anzeigen' }));
    fireEvent.click(screen.getByRole('button', { name: 'Zurück' }));

    expect(await screen.findByText('/home')).toBeTruthy();
    expect(screen.getByText('Sonderfreigabe')).toBeTruthy();
  });

  it('leaves app settings when a server is selected and returns with the back button', async () => {
    const backend = installBackend();
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));
    expect(screen.getByRole('heading', { name: 'App-Einstellungen' })).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: /^NAS Zuhause/ }));
    expect(screen.getByRole('heading', { name: 'Freigaben', level: 1 })).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));
    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));
    expect(screen.getByRole('heading', { name: 'Freigaben', level: 1 })).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));
    fireEvent.click(screen.getByRole('button', { name: 'Zurück' }));
    expect(screen.getByRole('heading', { name: 'Freigaben', level: 1 })).toBeTruthy();
    expect(backend.ListServerProfiles).toHaveBeenCalled();
  });

  it('checks GitHub updates for the built-in repository without an input field', async () => {
    const backend = installBackend();
    await renderWithProfile();
    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));

    expect(screen.queryByRole('textbox', { name: 'GitHub-Seite' })).toBeNull();
    expect(screen.getByRole('link', { name: 'https://github.com/Nexus633/SambaControl' })).toBeTruthy();

    const originalFetch = global.fetch;
    global.fetch = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({ tag_name: 'v0.2.0' }),
    }) as unknown as typeof fetch;

    try {
      fireEvent.click(screen.getByRole('button', { name: 'Update prüfen' }));
      expect(await screen.findByText(/Neue Version verfügbar: v0.2.0/)).toBeTruthy();
      expect(global.fetch).toHaveBeenCalledWith(
        'https://api.github.com/repos/Nexus633/SambaControl/releases/latest',
        expect.objectContaining({ headers: expect.objectContaining({ Accept: 'application/vnd.github+json' }) }),
      );
    } finally {
      global.fetch = originalFetch;
    }
    expect(backend.GetAppLogs).toBeTruthy();
  });

  it('switches the interface language from the language selector', async () => {
    const backend = installBackend();
    await renderWithProfile();
    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));

    fireEvent.change(screen.getByLabelText('Sprache'), { target: { value: 'en' } });

    expect(screen.getByRole('heading', { name: 'App settings' })).toBeTruthy();
    expect(screen.getByRole('link', { name: 'https://github.com/Nexus633/SambaControl' })).toBeTruthy();
  });

  it('imports a JSON backup with server profiles', async () => {
    const backend = installBackend();
    await renderWithProfile();
    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));

    const file = new File(
      [JSON.stringify({
        profiles: [{ id: 'srv-2', name: 'Backup-Server', host: '10.0.0.5', port: 2222, username: 'admin' }],
        serverSettings: [{ profileId: 'srv-2', logLines: 500, backupRetentionDays: 30, updatedAt: '2026-12-25T00:00:00Z' }],
      })],
      'backup.json',
      { type: 'application/json' },
    );
    const fileInput = document.querySelector('input[type="file"]') as HTMLInputElement;
    fireEvent.change(fileInput, { target: { files: [file] } });

    await waitFor(() => expect(backend.CreateServerProfile).toHaveBeenCalledWith(expect.objectContaining({ name: 'Backup-Server' })));
    await waitFor(() => expect(backend.SaveServerSettings).toHaveBeenCalledWith('srv-2', expect.objectContaining({ logLines: 500 })));
    expect(await screen.findByText('Backup importiert.')).toBeTruthy();
  });

  it('exports profiles, server settings and app logs as JSON', async () => {
    const backend = installBackend();
    backend.GetAppLogs.mockResolvedValue([
      { timestamp: new Date().toISOString(), level: 'info', message: 'Samba-Benutzer "alice" angelegt.' },
    ]);
    await renderWithProfile();
    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));

    let exportedBlob: Blob | null = null;
    const originalCreate = URL.createObjectURL;
    const originalRevoke = URL.revokeObjectURL;
    const originalClick = HTMLAnchorElement.prototype.click;
    URL.createObjectURL = vi.fn((blob: Blob) => {
      exportedBlob = blob;
      return 'blob:test';
    }) as unknown as typeof URL.createObjectURL;
    URL.revokeObjectURL = vi.fn();
    HTMLAnchorElement.prototype.click = vi.fn();

    try {
      fireEvent.click(screen.getByRole('button', { name: 'Backup exportieren' }));
      await waitFor(() => expect(exportedBlob).not.toBeNull());
      const payload = JSON.parse(await exportedBlob!.text()) as {
        profiles: unknown[];
        serverSettings: unknown[];
        appLogs: unknown[];
      };
      expect(payload.profiles).toEqual(expect.any(Array));
      expect(payload.serverSettings).toEqual(expect.any(Array));
      expect(payload.appLogs).toEqual([
        expect.objectContaining({ message: 'Samba-Benutzer "alice" angelegt.' }),
      ]);
    } finally {
      URL.createObjectURL = originalCreate;
      URL.revokeObjectURL = originalRevoke;
      HTMLAnchorElement.prototype.click = originalClick;
    }
  });

  it('loads and saves server settings and Samba logs', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.GetSambaLogs.mockResolvedValue({ source: 'systemd-journald', entries: ['smbd: test log'], truncated: false });
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');
    selectView('Server-Einstellungen');

    expect(await screen.findByText('smbd: test log')).toBeTruthy();
    fireEvent.change(screen.getAllByLabelText('Log-Zeilen')[0], { target: { value: '500' } });
    await waitFor(() => expect(backend.SaveServerSettings).toHaveBeenCalledWith('srv-1', expect.objectContaining({ logLines: 500 })));
    expect(await screen.findByText('smbd: test log')).toBeTruthy();
  });

  it('changes the password of an existing Samba user', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ListSambaUsers.mockResolvedValue([{ name: 'samba-test', uid: '1000' }]);
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');
    selectView('Samba-Benutzer');
    await screen.findByText('samba-test');

    fireEvent.click(screen.getByRole('button', { name: 'Passwort' }));
    const dialog = screen.getByRole('dialog', { name: 'Passwort ändern: samba-test' });
    fireEvent.change(within(dialog).getByLabelText('Neues Passwort'), { target: { value: 'new-secret' } });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Passwort ändern' }));

    await waitFor(() => expect(backend.ChangeSambaUserPassword).toHaveBeenCalledWith('srv-1', 'samba-test', 'new-secret'));
    expect(screen.queryByRole('dialog', { name: 'Passwort ändern: samba-test' })).toBeNull();
    expect(await screen.findByText('Passwort geändert und offene SMB-Sitzungen geschlossen.')).toBeTruthy();
  });

  it('creates a share through the dialog and refreshes the list', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ListShares.mockResolvedValueOnce([]).mockResolvedValue([
      { name: 'archive', path: '/srv/archive', comment: 'Long term', readOnly: true, validUsers: 'staff', special: false, available: true },
    ]);
    backend.ListSambaUsers.mockResolvedValue([{ name: 'staff', uid: '1000' }]);
    backend.ListSambaGroups.mockResolvedValue([{ name: 'team', gid: '1001' }]);
    backend.ListSambaDirectories.mockImplementation(async (_profileID, path) => {
      if (path === '/srv') return [{ name: 'archive', path: '/srv/archive' }];
      return [{ name: 'srv', path: '/srv' }];
    });
    
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');

    fireEvent.click(screen.getByRole('button', { name: /Freigabe hinzufügen/ }));
    const dialog = screen.getByRole('dialog', { name: /Freigabe anlegen/ });
    fireEvent.change(within(dialog).getByLabelText('Freigabename'), { target: { value: 'archive' } });
    fireEvent.click(within(dialog).getByRole('button', { name: /Durchsuchen/ }));
    const picker = screen.getByRole('dialog', { name: 'Ordner wählen' });
    await within(picker).findByRole('button', { name: 'srv' });
    fireEvent.click(within(picker).getByRole('button', { name: 'srv' }));
    await within(picker).findByRole('button', { name: 'archive' });
    fireEvent.click(within(picker).getByRole('button', { name: 'archive' }));
    fireEvent.click(within(picker).getByRole('button', { name: 'Diesen Ordner verwenden' }));
    fireEvent.change(within(dialog).getByLabelText('Beschreibung (optional)'), { target: { value: 'Long term' } });
    await waitFor(() => expect(within(dialog).getByRole('option', { name: 'staff' })).toBeTruthy());
    fireEvent.change(within(within(dialog).getByRole('group', { name: 'Benutzer' })).getByLabelText('Benutzer'), { target: { value: 'staff' } });
    fireEvent.click(within(within(dialog).getByRole('group', { name: 'Benutzer' })).getByRole('button', { name: /Hinzufügen/ }));
    await waitFor(() => expect(within(dialog).getByRole('option', { name: 'team' })).toBeTruthy());
    fireEvent.change(within(within(dialog).getByRole('group', { name: /Gruppe/ })).getByLabelText('Gruppe'), { target: { value: 'team' } });
    fireEvent.click(within(within(dialog).getByRole('group', { name: /Gruppe/ })).getByRole('button', { name: /Hinzufügen/ }));
    fireEvent.click(within(dialog).getByRole('button', { name: 'Freigabe anlegen' }));

    expect(backend.CreateSambaShare).toHaveBeenCalledWith('srv-1', 'archive', '/srv/archive', 'Long term', true, 'staff @team');
    expect(await screen.findByText('/srv/archive')).toBeTruthy();
    expect(backend.ListShares).toHaveBeenCalledTimes(2);
  });

  it('browses directories and creates a folder before sharing', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ListShares.mockResolvedValue([]);
    backend.ListSambaDirectories.mockImplementation(async (_profileID, path) => {
      if (path === '/srv') {
        return [
          { name: 'projekte', path: '/srv/projekte' },
          { name: 'publik', path: '/srv/publik' },
        ];
      }
      if (path === '/srv/projekte') return [];
      return [{ name: 'srv', path: '/srv' }];
    });
    backend.CreateSambaDirectory.mockResolvedValue(undefined);
    
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');

    fireEvent.click(screen.getByRole('button', { name: /Freigabe hinzufügen/ }));
    const dialog = screen.getByRole('dialog', { name: /Freigabe anlegen/ });
    fireEvent.click(within(dialog).getByRole('button', { name: /Durchsuchen/ }));

    const picker = screen.getByRole('dialog', { name: 'Ordner wählen' });
    await within(picker).findByRole('button', { name: 'srv' });
    fireEvent.click(within(picker).getByRole('button', { name: 'srv' }));
    await within(picker).findByRole('button', { name: 'projekte' });
    fireEvent.click(within(picker).getByRole('button', { name: 'projekte' }));
    fireEvent.change(within(picker).getByLabelText('Neuen Ordner erstellen'), { target: { value: 'neuer-ordner' } });
    fireEvent.click(within(picker).getByRole('button', { name: 'Ordner erstellen' }));

    await waitFor(() => expect(backend.CreateSambaDirectory).toHaveBeenCalledWith('srv-1', '/srv/projekte/neuer-ordner'));
    fireEvent.click(within(picker).getByRole('button', { name: 'Diesen Ordner verwenden' }));

    expect((within(dialog).getByLabelText('Pfad') as HTMLInputElement).value).toBe('/srv/projekte/neuer-ordner');
  });

  it('edits an existing share through the dialog', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ListShares.mockResolvedValueOnce([
      { name: 'public', path: '/srv/public', comment: 'Public', readOnly: true, validUsers: 'staff', special: false, available: true },
    ]).mockResolvedValue([
      { name: 'public', path: '/srv/public', comment: 'Archive', readOnly: false, validUsers: 'staff', special: false, available: true },
    ]);
    backend.ListSambaUsers.mockResolvedValue([{ name: 'staff', uid: '1000' }]);
    backend.ListSambaGroups.mockResolvedValue([]);
    
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');
    await screen.findByText('/srv/public');

    fireEvent.click(screen.getByRole('button', { name: 'Bearbeiten' }));
    const dialog = screen.getByRole('dialog', { name: /Freigabe bearbeiten: public/ });
    expect((within(dialog).getByLabelText('Pfad') as HTMLInputElement).readOnly).toBe(true);
    fireEvent.change(within(dialog).getByLabelText('Beschreibung (optional)'), { target: { value: 'Archive' } });
    fireEvent.click(within(dialog).getByLabelText('Nur lesen (kein Schreibzugriff)'));
    fireEvent.click(within(dialog).getByRole('button', { name: 'Schicken' }));

    await waitFor(() => expect(backend.UpdateSambaShare).toHaveBeenCalledWith('srv-1', 'public', '/srv/public', 'Archive', false, 'staff'));
    expect(await screen.findByText('/srv/public')).toBeTruthy();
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

    expect(await screen.findByText('Server vorbereiten')).toBeTruthy();
    const manualButton = screen.getByRole('button', { name: 'Manuell vorbereiten' });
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

    const onboarding = await screen.findByText('Server vorbereiten');
    expect(onboarding).toBeTruthy();
    expect(screen.getByText(/apt-get install -y acl/)).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Vorbereitung ausführen' }));

    await waitFor(() => expect(backend.PrepareServer).toHaveBeenCalledWith('srv-1'));
    expect(await screen.findByText('Bereit für Samba-Control')).toBeTruthy();
    expect(screen.queryByText('Server vorbereiten')).toBeNull();
  });

  it('checks directory access and shows permission problems', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ListShares.mockResolvedValue([
      { name: 'public', path: '/srv/public', comment: 'Public', readOnly: false, validUsers: 'staff', special: false, available: true },
    ]);
    backend.ListSambaUsers.mockResolvedValue([{ name: 'staff', uid: '1000' }]);
    backend.ListSambaGroups.mockResolvedValue([]);
    backend.CheckDirectoryAccess.mockResolvedValue([
      { principal: 'samba-test', reason: 'kein Schreibrecht: permission denied' },
    ]);
    
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');
    await screen.findByText('/srv/public');

    fireEvent.click(screen.getByRole('button', { name: 'Bearbeiten' }));
    const dialog = screen.getByRole('dialog', { name: /Freigabe bearbeiten: public/ });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Rechte prüfen' }));

    expect(await screen.findByText(/samba-test: kein Schreibrecht/)).toBeTruthy();
    expect(backend.CheckDirectoryAccess).toHaveBeenCalledWith('srv-1', '/srv/public', 'staff');
  });

  it('deactivates a share when the last peer is removed', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ListShares.mockResolvedValueOnce([
      { name: 'public', path: '/srv/public', comment: 'Public', readOnly: false, validUsers: 'staff', special: false, available: true },
    ]).mockResolvedValue([
      { name: 'public', path: '/srv/public', comment: 'Public', readOnly: false, validUsers: '', special: false, available: false },
    ]);
    backend.ListSambaUsers.mockResolvedValue([{ name: 'staff', uid: '1000' }]);
    backend.ListSambaGroups.mockResolvedValue([]);
    
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');
    await screen.findByText('/srv/public');

    fireEvent.click(screen.getByRole('button', { name: 'Bearbeiten' }));
    const dialog = screen.getByRole('dialog', { name: /Freigabe bearbeiten: public/ });
    await waitFor(() => expect(within(dialog).getByRole('button', { name: 'Benutzer staff entfernen' })).toBeTruthy());
    fireEvent.click(within(dialog).getByRole('button', { name: 'Benutzer staff entfernen' }));
    fireEvent.click(within(dialog).getByRole('button', { name: 'Schicken' }));

    expect(await screen.findByText('Kein Zugriff')).toBeTruthy();
    expect(backend.UpdateSambaShare).toHaveBeenCalledWith('srv-1', 'public', '/srv/public', 'Public', false, '');
  });

  it('creates a group and adds a member', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ListSambaUsers.mockResolvedValue([{ name: 'alice', uid: '1000' }]);
    backend.ListSambaGroups
      .mockResolvedValueOnce([])
      .mockResolvedValueOnce([{ name: 'team', gid: '1001', members: [] }])
      .mockResolvedValue([{ name: 'team', gid: '1001', members: ['alice'] }]);
    
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');
    selectView('Gruppen');

    fireEvent.click(screen.getByRole('button', { name: '+ Gruppe anlegen' }));
    const createDialog = screen.getByRole('dialog', { name: /Gruppe anlegen/ });
    fireEvent.change(within(createDialog).getByLabelText('Gruppenname'), { target: { value: 'team' } });
    fireEvent.click(within(createDialog).getByRole('button', { name: 'Gruppe anlegen' }));

    await waitFor(() => expect(backend.CreateSambaGroup).toHaveBeenCalledWith('srv-1', 'team'));
    expect(await screen.findByText('team')).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: 'Mitglieder' }));
    const memberDialog = screen.getByRole('dialog', { name: /Mitglieder: team/ });
    fireEvent.change(within(memberDialog).getByLabelText('Benutzer hinzufügen'), { target: { value: 'alice' } });
    fireEvent.click(within(memberDialog).getByRole('button', { name: 'Hinzufügen' }));

    await waitFor(() => expect(backend.AddSambaGroupMember).toHaveBeenCalledWith('srv-1', 'team', 'alice'));
    expect(within(memberDialog).getByText('alice')).toBeTruthy();
  });

  it('renders a group whose members arrive as null', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ListSambaUsers.mockResolvedValue([]);
    backend.ListSambaGroups.mockResolvedValue([{ name: 'team', gid: '1001', members: null as unknown as string[] }]);
    
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');
    selectView('Gruppen');

    expect(await screen.findByText('team')).toBeTruthy();
    expect(screen.getAllByText('—').length).toBeGreaterThan(0);
  });

  it('quick-connects with a saved password and shows a trash action', async () => {
    const backend = installBackend();
    backend.GetServerPassword.mockResolvedValue('stored-password');
    backend.ConnectServerWithSavedPassword.mockResolvedValue({ connected: true, requiresTrust: false });

    await renderWithProfile();

    const quickConnect = await screen.findByRole('button', { name: 'Schnellverbindung' });
    expect(screen.getByRole('button', { name: 'Serverprofil entfernen: NAS Zuhause' })).toBeTruthy();

    fireEvent.click(quickConnect);
    await within(screen.getByRole('banner')).findByText('Verbunden');
    expect(backend.ConnectServerWithSavedPassword).toHaveBeenCalledWith('srv-1', {
      name: 'NAS Zuhause', host: '192.168.1.20', port: 22, username: 'samba-admin',
    }, { method: 'password', password: '' });
  });

  it('quick-connects with a stored SSH key', async () => {
    const backend = installBackend();
    backend.ListServerProfiles.mockResolvedValue([{ ...savedProfile, keyPath: 'C:\\Users\\Andre\\.ssh\\id_ed25519' }]);
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });

    await renderWithProfile();

    fireEvent.click(await screen.findByRole('button', { name: 'Schnellverbindung' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');
    expect(backend.ConnectServer).toHaveBeenCalledWith('srv-1', {
      name: 'NAS Zuhause', host: '192.168.1.20', port: 22, username: 'samba-admin',
    }, { method: 'private-key', privateKeyPath: 'C:\\Users\\Andre\\.ssh\\id_ed25519' });
  });

  it('shows a stop action for connected servers and disconnects', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.DisconnectServer.mockResolvedValue(undefined);
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');

    const stop = await screen.findByRole('button', { name: 'Verbindung zu NAS Zuhause trennen' });
    fireEvent.click(stop);
    const confirm = screen.getByRole('alertdialog');
    expect(within(confirm).getByRole('button', { name: 'Verbindung trennen' })).toBeTruthy();
    fireEvent.click(within(confirm).getByRole('button', { name: 'Verbindung trennen' }));
    await waitFor(() => expect(backend.DisconnectServer).toHaveBeenCalledWith('srv-1'));
    await within(screen.getByRole('banner')).findByText('Nicht verbunden');
  });

  it('asks for a key passphrase when quick connect requires it', async () => {
    const backend = installBackend();
    backend.ListServerProfiles.mockResolvedValue([{ ...savedProfile, keyPath: 'C:\\Users\\Andre\\.ssh\\id_ed25519' }]);
    backend.ConnectServer
      .mockResolvedValueOnce({ connected: false, requiresTrust: false, requiresPassphrase: true })
      .mockResolvedValueOnce({ connected: true, requiresTrust: false });

    await renderWithProfile();
    fireEvent.click(await screen.findByRole('button', { name: 'Schnellverbindung' }));
    const dialog = await screen.findByRole('dialog', { name: 'Passphrase erforderlich' });
    fireEvent.change(within(dialog).getByLabelText('Passphrase'), { target: { value: 'key-passphrase' } });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Verbinden' }));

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

  it('edits structured samba settings and saves the generated config', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.GetSambaLogs.mockResolvedValue({ source: 'systemd-journald', entries: ['smbd: test log'], truncated: false });
    backend.GetSambaConfig.mockResolvedValue('[global]\n   workgroup = OLD\n   dns proxy = no\n\n[public]\n   path = /srv/public\n');
    let currentSettings = {
      profileId: 'srv-1',
      logLines: 200,
      backupRetentionDays: 30,
      updatedAt: '2026-12-26T00:00:00Z',
    };
    backend.GetServerSettings.mockImplementation(async () => ({ ...currentSettings }));
    backend.SaveServerSettings.mockImplementation(async (_profileID, next) => {
      currentSettings = { ...next, profileId: 'srv-1' };
      return currentSettings;
    });

    await renderWithProfile();
    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');
    selectView('Server-Einstellungen');

    const workgroup = await screen.findByLabelText('Workgroup');
    await waitFor(() => expect((workgroup as HTMLInputElement).value).toBe('OLD'));
    fireEvent.change(workgroup, { target: { value: 'NEW' } });
    fireEvent.click(screen.getByRole('checkbox', { name: 'DNS-Proxy' }));
    fireEvent.click(screen.getByRole('button', { name: 'Konfiguration sichern' }));
    await waitFor(() => {
      const content = String(backend.SaveSambaConfig.mock.calls.at(-1)?.[1] ?? '');
      expect(content).toContain('workgroup = NEW');
      expect(content).toContain('dns proxy = yes');
      expect(content).toContain('[public]');
      expect(content).toContain('path = /srv/public');
      expect(content.match(/workgroup =/g)).toHaveLength(1);
    });

    const retention = await screen.findByLabelText('Aufbewahrung');
    fireEvent.change(retention, { target: { value: '60' } });
    await waitFor(() => expect(backend.SaveServerSettings).toHaveBeenLastCalledWith('srv-1', expect.objectContaining({ backupRetentionDays: 60 })));
    expect(await screen.findByText(/Backups werden nach 60 Tagen automatisch gelöscht/)).toBeTruthy();
  });

  it('switches between configuration and logs tabs', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.GetSambaLogs.mockResolvedValue({ source: 'systemd-journald', entries: ['smbd: test log'], truncated: false });
    backend.GetSambaConfig.mockResolvedValue('[global]\n   workgroup = OLD\n');

    await renderWithProfile();
    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');
    selectView('Server-Einstellungen');

    expect(await screen.findByLabelText('Workgroup')).toBeTruthy();
    fireEvent.click(screen.getByRole('tab', { name: 'Logs' }));
    expect(screen.getByRole('tabpanel', { name: 'Logs' }).textContent).toContain('smbd: test log');
    fireEvent.click(screen.getByRole('tab', { name: 'Konfiguration' }));
    const configPanel = screen.getByRole('tabpanel', { name: 'Konfiguration' });
    expect(configPanel.textContent).not.toContain('smbd: test log');
    expect(within(configPanel).getByLabelText('Workgroup')).toBeTruthy();
  });

  it('shows protocol placeholders and helper text for hosts and guest access', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.GetSambaLogs.mockResolvedValue({ source: 'systemd-journald', entries: [], truncated: false });
    backend.GetSambaConfig.mockResolvedValue('[global]\n   workgroup = OLD\n');

    await renderWithProfile();
    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');
    selectView('Server-Einstellungen');

    const protocol = await screen.findByRole('combobox', { name: 'Minimales SMB-Protokoll' });
    const options = within(protocol).getAllByRole('option').map((option) => option.textContent?.trim() ?? '');
    expect(options.some((option) => option === '')).toBe(false);
    expect(options).toContain('Serverstandard');

    const deny = screen.getByLabelText('Verbotene Clients') as HTMLInputElement;
    expect(deny.placeholder).toBe('10.0.0.5');
    fireEvent.click(screen.getByRole('button', { name: /Verbotene Clients:/ }));
    expect(await screen.findByText(/ungültige Anmeldungen werden hier nicht bewertet/)).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: /Gastzugriff bei ungültiger Anmeldung:/ }));
    expect(await screen.findByText(/Standard ist Bad User/)).toBeTruthy();

    const logFile = screen.getByLabelText('Logdatei') as HTMLInputElement;
    expect(logFile.placeholder).toBe('/var/log/samba/log.%m');
    fireEvent.click(screen.getByRole('button', { name: /Logdatei:/ }));
    expect(await screen.findByText(/Standard: \/var\/log\/samba\/log\.%m/)).toBeTruthy();

    const panic = screen.getByLabelText('Panic-Aktion') as HTMLInputElement;
    expect(panic.placeholder).toBe('/usr/sbin/smbpanic %d');
    fireEvent.click(screen.getByRole('button', { name: /Panic-Aktion:/ }));
    expect(await screen.findByText(/%d = Domain\/Arbeitsgruppe/)).toBeTruthy();
  });

  it('saves the main smb.conf and log line setting', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.GetSambaLogs.mockResolvedValue({ source: 'systemd-journald', entries: ['smbd: test log'], truncated: false });
    backend.GetSambaConfig.mockResolvedValue('[global]\n   workgroup = WORKGROUP\n');
    let currentSettings = {
      profileId: 'srv-1',
      logLines: 200,
      backupRetentionDays: 30,
      updatedAt: '2026-12-26T00:00:00Z',
    };
    backend.GetServerSettings.mockImplementation(async () => ({ ...currentSettings }));
    backend.SaveServerSettings.mockImplementation(async (_profileID, next) => {
      currentSettings = { ...next, profileId: 'srv-1' };
      return currentSettings;
    });

    await renderWithProfile();
    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');
    selectView('Server-Einstellungen');

    fireEvent.click(await screen.findByRole('tab', { name: 'Texteditor (roh)' }));
    const textarea = await screen.findByLabelText('00-global.conf (globale Einstellungen)');
    expect((textarea as HTMLTextAreaElement).value).toBe('[global]\n   workgroup = WORKGROUP\n');
    fireEvent.change(textarea, { target: { value: '[global]\n   workgroup = NEWGROUP\n' } });
    fireEvent.click(screen.getByRole('button', { name: 'Konfiguration sichern' }));
    await waitFor(() => expect(backend.SaveSambaConfig).toHaveBeenCalledWith('srv-1', '[global]\n   workgroup = NEWGROUP\n'));
    expect(await screen.findByText('Samba-Konfiguration gespeichert.')).toBeTruthy();

    fireEvent.click(screen.getByRole('tab', { name: 'Logs' }));
    fireEvent.change(screen.getByLabelText('Log-Zeilen'), { target: { value: '500' } });
    await waitFor(() => expect(backend.SaveServerSettings).toHaveBeenLastCalledWith('srv-1', expect.objectContaining({ logLines: 500 })));
    expect(await screen.findByText('Server-Einstellungen gespeichert.')).toBeTruthy();
  });
});
