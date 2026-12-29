// @vitest-environment jsdom
import { afterEach, describe, expect, it } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import App from '../src/App';
import { installBackend, savedProfile } from './fixtures';

afterEach(() => {
  cleanup();
  localStorage.clear();
  Object.defineProperty(window, 'go', { configurable: true, value: undefined });
});

async function renderWithProfile() {
  render(<App />);
  await waitFor(() => expect(screen.getByRole('button', { name: /^NAS Zuhause/ })).toBeTruthy());
}

describe('server profile management', () => {
  it('shows an empty workspace and the disconnected state', async () => {
    const backend = installBackend();
    backend.ListServerProfiles.mockResolvedValue([]);
    render(<App />);

    expect(screen.getByRole('heading', { name: 'System & Status', level: 1 })).toBeTruthy();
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

    expect(screen.getByRole('heading', { name: 'System & Status', level: 1 })).toBeTruthy();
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

  it('saves an optional DPAPI password when creating a new profile without storing it in profiles.json', async () => {
    const backend = installBackend();
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'Server hinzufügen' }));
    const dialog = screen.getByRole('dialog', { name: 'Server hinzufügen' });
    fireEvent.change(within(dialog).getByLabelText('Servername'), { target: { value: 'Backup NAS' } });
    fireEvent.change(within(dialog).getByLabelText('Hostname oder IP'), { target: { value: '192.168.1.30' } });
    fireEvent.change(within(dialog).getByLabelText('SSH-Benutzer'), { target: { value: 'samba-admin' } });
    fireEvent.change(within(dialog).getByLabelText(/^Anmeldeart \(optional\)/), { target: { value: 'password' } });
    fireEvent.change(within(dialog).getByLabelText(/^SSH-Passwort \(optional\)/), { target: { value: 'secret-123' } });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Server speichern' }));

    await waitFor(() => expect(backend.SaveServerPassword).toHaveBeenCalledWith(expect.any(String), 'secret-123'));
    const saved = await backend.ListServerProfiles();
    expect(JSON.stringify(saved)).not.toContain('secret-123');
    expect(saved).toEqual(
      expect.arrayContaining([expect.objectContaining({ name: 'Backup NAS', host: '192.168.1.30' })]),
    );
  });

  it('edits an existing profile in place and can remove its saved DPAPI password', async () => {
    const backend = installBackend();
    backend.GetServerPassword.mockResolvedValue('stored-password');
    await renderWithProfile();
    await screen.findByRole('button', { name: 'Schnellverbindung' });

    fireEvent.click(screen.getByRole('button', { name: 'Serverprofil bearbeiten: NAS Zuhause' }));
    const dialog = screen.getByRole('dialog', { name: 'Server bearbeiten' });
    fireEvent.change(within(dialog).getByLabelText('Servername'), { target: { value: 'NAS Keller' } });
    fireEvent.change(within(dialog).getByLabelText('SSH-Port'), { target: { value: '2222' } });
    fireEvent.click(within(dialog).getByLabelText('Gespeichertes Passwort entfernen'));
    fireEvent.click(within(dialog).getByRole('button', { name: 'Änderungen speichern' }));

    await waitFor(() => expect(backend.DeleteServerPassword).toHaveBeenCalledWith('srv-1'));
    const saved = await backend.ListServerProfiles();
    expect(saved).toHaveLength(1);
    expect(saved[0]).toEqual(expect.objectContaining({ id: 'srv-1', name: 'NAS Keller', port: 2222 }));
  });

  it('clears saved DPAPI password when switching an existing profile to private SSH key', async () => {
    const backend = installBackend();
    backend.GetServerPassword.mockResolvedValue('stored-password');
    backend.SelectPrivateKeyFile.mockResolvedValue('C:\\Users\\Andre\\.ssh\\id_ed25519');
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'Serverprofil bearbeiten: NAS Zuhause' }));
    const dialog = screen.getByRole('dialog', { name: 'Server bearbeiten' });
    fireEvent.change(within(dialog).getByLabelText(/^Anmeldeart \(optional\)/), { target: { value: 'private-key' } });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Durchsuchen…' }));
    await waitFor(() => expect(backend.SelectPrivateKeyFile).toHaveBeenCalled());
    fireEvent.click(within(dialog).getByRole('button', { name: 'Änderungen speichern' }));

    await waitFor(() => expect(backend.DeleteServerPassword).toHaveBeenCalledWith('srv-1'));
    const saved = await backend.ListServerProfiles();
    expect(saved[0]).toEqual(expect.objectContaining({
      id: 'srv-1',
      keyPath: 'C:\\Users\\Andre\\.ssh\\id_ed25519',
    }));
  });
});
