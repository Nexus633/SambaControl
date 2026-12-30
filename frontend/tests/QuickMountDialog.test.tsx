// @vitest-environment jsdom
import { afterEach, describe, expect, it } from 'vitest';
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from '@testing-library/react';
import App from '../src/App';
import { installBackend } from './fixtures';

afterEach(() => {
  cleanup();
  localStorage.clear();
  Object.defineProperty(window, 'go', { configurable: true, value: undefined });
  Object.defineProperty(window, 'runtime', { configurable: true, value: undefined });
});

function installEventBus() {
  const handlers: Record<string, (data?: unknown) => void> = {};
  Object.defineProperty(window, 'runtime', {
    configurable: true,
    value: {
      EventsOnMultiple: (event: string, cb: (data?: unknown) => void) => {
        handlers[event] = cb;
        return () => {
          delete handlers[event];
        };
      },
      EventsOn: (event: string, cb: (data?: unknown) => void) => {
        handlers[event] = cb;
        return () => {
          delete handlers[event];
        };
      },
      EventsOff: () => undefined,
      EventsOffAll: () => undefined,
    },
  });
  return handlers;
}

describe('QuickMountDialog und Tray-Overlay', () => {
  it('lädt Freigaben und Benutzer automatisch in echte Auswahlfelder und schließt zurück in den Tray', async () => {
    const backend = installBackend();
    const handlers = installEventBus();
    render(<App />);
    await waitFor(() => expect(screen.getByRole('button', { name: /^NAS Zuhause/ })).toBeTruthy());

    handlers['tray:open-quick-mount']?.({
      profileId: 'srv-1',
      host: '192.168.1.20',
      shareName: 'media',
      driveLetter: 'Y:',
      username: 'alice',
      compact: true,
    });

    await waitFor(() => expect(screen.queryByRole('button', { name: /^NAS Zuhause/ })).toBeNull());

    const shareSelect = (await screen.findByLabelText('Freigabe')) as HTMLSelectElement;
    expect(shareSelect.tagName).toBe('SELECT');
    await waitFor(() => expect(shareSelect.value).toBe('media'));

    const userSelect = (await screen.findByLabelText('Benutzer')) as HTMLSelectElement;
    expect(userSelect.tagName).toBe('SELECT');
    expect(userSelect.value).toBe('alice');

    const passwordInput = await screen.findByLabelText('Passwort');
    fireEvent.change(passwordInput, { target: { value: 'topsecret' } });
    fireEvent.click(screen.getByRole('button', { name: 'Netzlaufwerk hinzufügen' }));

    await waitFor(() =>
      expect(backend.QuickConnectNetworkDrive).toHaveBeenCalledWith(
        expect.objectContaining({
          profileId: 'srv-1',
          host: '192.168.1.20',
          shareName: 'media',
          driveLetter: 'Y:',
          username: 'alice',
          password: 'topsecret',
          guest: false,
        }),
      ),
    );
    await waitFor(() => expect(backend.CloseQuickMountWindow).toHaveBeenCalledTimes(1));
  });

  it('fragt bei fehlender SSH-Sitzung inline nach dem SSH-Passwort und lädt danach die Freigaben', async () => {
    const backend = installBackend();
    const handlers = installEventBus();
    backend.GetQuickMountData.mockResolvedValue({
      profiles: [{ id: 'srv-1', name: 'NAS Zuhause', host: '192.168.1.20', port: 22, username: 'admin' }],
      sharesByProfile: {},
      recentMounts: [],
      activeMappings: [],
      freeDrives: ['Z:', 'Y:'],
    });
    backend.LoadQuickMountServerShares
      .mockResolvedValueOnce({ connected: false, shares: [], users: [], groups: [], requiresPassword: true })
      .mockResolvedValueOnce({
        connected: true,
        shares: [{ name: 'docs', comment: 'Docs', guestOK: false }],
        users: [{ name: 'bob', uid: '1002' }],
        groups: [],
      });

    render(<App />);
    await waitFor(() => expect(screen.getByRole('button', { name: /^NAS Zuhause/ })).toBeTruthy());

    handlers['tray:open-quick-mount']?.({ compact: true });

    const sshPwInput = await screen.findByLabelText('SSH-Passwort');
    fireEvent.change(sshPwInput, { target: { value: 'ssh-secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'Verbinden & Freigaben laden' }));

    await waitFor(() =>
      expect(backend.LoadQuickMountServerShares).toHaveBeenLastCalledWith(
        expect.objectContaining({ profileId: 'srv-1', password: 'ssh-secret' }),
      ),
    );
    const shareSelect = (await screen.findByLabelText('Freigabe')) as HTMLSelectElement;
    expect(shareSelect.value).toBe('docs');
  });

  it('unterstützt Fehler-1219-Bereinigung und Gast-Verbindung', async () => {
    const backend = installBackend();
    const handlers = installEventBus();
    backend.LoadQuickMountServerShares.mockResolvedValue({
      connected: true,
      shares: [{ name: 'public', comment: 'Public', guestOK: true }],
      users: [],
      groups: [],
    });
    backend.QuickConnectNetworkDrive
      .mockRejectedValueOnce(new Error('network-drive-error-1219: Z:'))
      .mockResolvedValueOnce(undefined);

    render(<App />);
    await waitFor(() => expect(screen.getByRole('button', { name: /^NAS Zuhause/ })).toBeTruthy());

    handlers['tray:open-quick-mount']?.({
      profileId: 'srv-1',
      host: '192.168.1.20',
      shareName: 'public',
      driveLetter: 'Z:',
      guest: true,
      compact: true,
    });

    await waitFor(() =>
      expect((screen.getByRole('button', { name: 'Netzlaufwerk hinzufügen' }) as HTMLButtonElement).disabled).toBe(false),
    );
    fireEvent.click(screen.getByRole('button', { name: 'Netzlaufwerk hinzufügen' }));

    const cleanupButton = await screen.findByRole('button', { name: 'Server-Sitzungen bereinigen & erneut verbinden' });
    fireEvent.click(cleanupButton);

    await waitFor(() => expect(backend.CleanupHostNetworkSessions).toHaveBeenCalledWith('192.168.1.20'));
    await waitFor(() => expect(backend.CloseQuickMountWindow).toHaveBeenCalledTimes(1));
  });

  it('zeigt tray:confirm-force-detach im kompakten Modus und trennt das Laufwerk nach Bestätigung', async () => {
    const backend = installBackend();
    const handlers = installEventBus();
    render(<App />);
    await waitFor(() => expect(screen.getByRole('button', { name: /^NAS Zuhause/ })).toBeTruthy());

    handlers['tray:confirm-force-detach']?.({
      drive: 'Z:',
      remotePath: '\\\\192.168.1.20\\media',
      compact: true,
    });

    const dialog = await screen.findByRole('alertdialog');
    expect(dialog).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Erzwingen' }));

    await waitFor(() => expect(backend.ForceRemoveNetworkDrive).toHaveBeenCalledWith('Z:'));
    await waitFor(() => expect(backend.CloseQuickMountWindow).toHaveBeenCalledTimes(1));
  });

  it('zeigt SSH-Fehler beim Laden der Freigaben sichtbar im Dialog an', async () => {
    const backend = installBackend();
    const handlers = installEventBus();
    backend.GetQuickMountData.mockResolvedValue({
      profiles: [{ id: 'srv-1', name: 'NAS Zuhause', host: '192.168.1.20', port: 22, username: 'admin' }],
      sharesByProfile: {},
      recentMounts: [],
      activeMappings: [],
      freeDrives: ['Z:', 'Y:'],
    });
    backend.LoadQuickMountServerShares.mockRejectedValue(
      new Error('private key could not be loaded; check the file and passphrase'),
    );

    render(<App />);
    await waitFor(() => expect(screen.getByRole('button', { name: /^NAS Zuhause/ })).toBeTruthy());

    handlers['tray:open-quick-mount']?.({ compact: true });

    const alert = await screen.findByRole('alert');
    expect(alert.textContent).toContain('private Schlüssel');
  });
});
