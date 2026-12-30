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

describe('SSH Agent integration', () => {
  it('saves a server profile configured for ssh-agent without storing a password or keyPath', async () => {
    const backend = installBackend();
    backend.GetSSHAgentStatus.mockResolvedValue({
      available: true,
      source: 'openssh',
      keyCount: 2,
      keys: [
        { type: 'ssh-ed25519', fingerprint: 'SHA256:abc', comment: 'workstation' },
        { type: 'ssh-rsa', fingerprint: 'SHA256:def', comment: 'backup' },
      ],
    });

    render(<App />);
    await waitFor(() => expect(screen.getByRole('button', { name: /^NAS Zuhause/ })).toBeTruthy());

    fireEvent.click(screen.getByRole('button', { name: 'Server hinzufügen' }));
    fireEvent.change(screen.getByLabelText('Servername'), { target: { value: 'Agent NAS' } });
    fireEvent.change(screen.getByLabelText('Hostname oder IP'), { target: { value: '192.168.1.50' } });
    fireEvent.change(screen.getByLabelText('SSH-Benutzer'), { target: { value: 'ops' } });
    fireEvent.change(screen.getByRole('combobox'), { target: { value: 'ssh-agent' } });

    expect(await screen.findByText(/OpenSSH-Agent aktiv \(2 Schlüssel geladen\)/)).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: 'Server speichern' }));

    await waitFor(() => expect(backend.CreateServerProfile).toHaveBeenCalledWith(
      expect.objectContaining({
        name: 'Agent NAS',
        host: '192.168.1.50',
        username: 'ops',
        useSshAgent: true,
        keyPath: '',
      }),
    ));
    expect(backend.SaveServerPassword).not.toHaveBeenCalled();
  });

  it('connects manually via SSHConnectionDialog with ssh-agent, handles host trust, and translates agent errors', async () => {
    const backend = installBackend();
    backend.GetSSHAgentStatus.mockResolvedValue({
      available: true,
      source: 'pageant',
      keyCount: 1,
      keys: [{ type: 'ssh-ed25519', fingerprint: 'SHA256:xyz', comment: 'pageant-key' }],
    });
    backend.ConnectServer
      .mockRejectedValueOnce(new Error('ssh-agent-no-keys'))
      .mockResolvedValueOnce({
        connected: false,
        requiresTrust: true,
        fingerprint: 'SHA256:host-fp',
        publicKey: 'host-pub',
      })
      .mockResolvedValueOnce({ connected: true, requiresTrust: false });

    render(<App />);
    await waitFor(() => expect(screen.getByRole('button', { name: /^NAS Zuhause/ })).toBeTruthy());

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('Authentifizierung'), { target: { value: 'ssh-agent' } });
    expect(await screen.findByText(/Pageant aktiv \(1 Schlüssel geladen\)/)).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    expect((await screen.findByRole('alert')).textContent).toContain(
      'Der SSH-Agent ist erreichbar, enthält aber keine geladenen Schlüssel.',
    );

    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
    expect(await screen.findByText('SHA256:host-fp')).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: 'Fingerabdruck vertrauen und erneut verbinden' }));
    await within(screen.getByRole('banner')).findByText('Verbunden');
    expect(backend.ConnectServer).toHaveBeenLastCalledWith(
      'srv-1',
      { name: 'NAS Zuhause', host: '192.168.1.20', port: 22, username: 'samba-admin' },
      { method: 'ssh-agent' },
    );
  });

  it('quick-connects from the sidebar when profile.useSshAgent is enabled', async () => {
    const backend = installBackend();
    backend.ListServerProfiles.mockResolvedValue([{ ...savedProfile, useSshAgent: true }]);
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });

    render(<App />);
    const quickConnect = await screen.findByRole('button', { name: 'Schnellverbindung' });
    fireEvent.click(quickConnect);

    await within(screen.getByRole('banner')).findByText('Verbunden');
    expect(backend.ConnectServer).toHaveBeenCalledWith(
      'srv-1',
      { name: 'NAS Zuhause', host: '192.168.1.20', port: 22, username: 'samba-admin' },
      { method: 'ssh-agent' },
    );
  });
});
