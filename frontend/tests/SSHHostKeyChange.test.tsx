// @vitest-environment jsdom
import { afterEach, describe, expect, it } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import App from '../src/App';
import { installBackend } from './fixtures';

afterEach(() => {
  cleanup();
  localStorage.clear();
  Object.defineProperty(window, 'go', { configurable: true, value: undefined });
});

async function renderWithProfile() {
  render(<App />);
  await waitFor(() => expect(screen.getByRole('button', { name: /^NAS Zuhause/ })).toBeTruthy());
}

describe('SSH changed host key confirmation', () => {
  it('shows previous and new fingerprints and requires acknowledgement before replacing the key in SSHConnectionDialog', async () => {
    const backend = installBackend();
    backend.ConnectServer
      .mockResolvedValueOnce({
        connected: false,
        requiresTrust: false,
        hostKeyChanged: true,
        fingerprint: 'SHA256:new-reinstalled-key',
        previousFingerprints: ['SHA256:old-server-key'],
        publicKey: 'encoded-new-public-key',
      })
      .mockResolvedValueOnce({ connected: true, requiresTrust: false });
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'correct horse battery staple' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));

    expect(await screen.findByText('Geänderter SSH-Hostschlüssel')).toBeTruthy();
    expect(screen.getByText('SHA256:old-server-key')).toBeTruthy();
    expect(screen.getByText('SHA256:new-reinstalled-key')).toBeTruthy();

    const replaceButton = screen.getByRole('button', { name: 'Alten Schlüssel ersetzen und erneut verbinden' }) as HTMLButtonElement;
    expect(replaceButton.disabled).toBe(true);

    fireEvent.click(screen.getByRole('checkbox', { name: /Server-Identität geprüft/i }));
    await waitFor(() => expect(replaceButton.disabled).toBe(false));
    fireEvent.click(replaceButton);

    await within(screen.getByRole('banner')).findByText('Verbunden');
    expect(backend.TrustServerHostKey).not.toHaveBeenCalled();
    expect(backend.ReplaceServerHostKey).toHaveBeenCalledWith(
      { name: 'NAS Zuhause', host: '192.168.1.20', port: 22, username: 'samba-admin' },
      'encoded-new-public-key',
    );
    expect(backend.ConnectServer).toHaveBeenCalledTimes(2);
  });

  it('handles changed host key during sidebar quick connect with saved password', async () => {
    const backend = installBackend();
    backend.GetServerPassword.mockResolvedValue('saved-secret');
    backend.ConnectServerWithSavedPassword
      .mockResolvedValueOnce({
        connected: false,
        requiresTrust: false,
        hostKeyChanged: true,
        fingerprint: 'SHA256:new-quick-key',
        previousFingerprints: ['SHA256:old-quick-key'],
        publicKey: 'encoded-quick-new-key',
      })
      .mockResolvedValueOnce({ connected: true, requiresTrust: false });
    await renderWithProfile();

    const quickConnectButton = await screen.findByRole('button', { name: 'Schnellverbindung' });
    fireEvent.click(quickConnectButton);

    const dialog = await screen.findByRole('dialog');
    expect(within(dialog).getByText('SHA256:old-quick-key')).toBeTruthy();
    expect(within(dialog).getByText('SHA256:new-quick-key')).toBeTruthy();

    const replaceButton = within(dialog).getByRole('button', { name: 'Alten Schlüssel ersetzen und erneut verbinden' }) as HTMLButtonElement;
    expect(replaceButton.disabled).toBe(true);

    fireEvent.click(within(dialog).getByRole('checkbox', { name: /Server-Identität geprüft/i }));
    await waitFor(() => expect(replaceButton.disabled).toBe(false));
    fireEvent.click(replaceButton);

    await within(screen.getByRole('banner')).findByText('Verbunden', undefined, { timeout: 4000 });
    expect(backend.ReplaceServerHostKey).toHaveBeenCalledWith(
      { name: 'NAS Zuhause', host: '192.168.1.20', port: 22, username: 'samba-admin' },
      'encoded-quick-new-key',
    );
    expect(backend.ConnectServerWithSavedPassword).toHaveBeenCalledTimes(2);
  });
});
