// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import App from '../src/App';
import { installBackend } from './fixtures';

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

describe('app and server settings', () => {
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
    await waitFor(() =>
      expect(backend.SaveAppSettings).toHaveBeenCalledWith(
        expect.objectContaining({ showSpecialShares: true }),
      ),
    );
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
    installBackend();
    await renderWithProfile();
    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));

    fireEvent.change(screen.getByLabelText('Sprache'), { target: { value: 'en' } });

    expect(screen.getByRole('heading', { name: 'App settings' })).toBeTruthy();
    expect(screen.getByRole('link', { name: 'https://github.com/Nexus633/SambaControl' })).toBeTruthy();
  });

  it('translates log.* app log entries dynamically when switching language', async () => {
    const backend = installBackend();
    backend.GetAppLogs.mockResolvedValue([
      {
        timestamp: new Date().toISOString(),
        level: 'info',
        message: 'log.connectionMadeHost',
        params: { host: '192.168.1.20' },
      },
    ]);
    await renderWithProfile();
    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));
    fireEvent.click(screen.getByRole('tab', { name: 'Logs' }));
    expect(await screen.findByText('SSH-Verbindung zu 192.168.1.20 hergestellt.')).toBeTruthy();

    fireEvent.click(screen.getByRole('tab', { name: 'Allgemein' }));
    fireEvent.change(screen.getByLabelText('Sprache'), { target: { value: 'en' } });
    fireEvent.click(screen.getByRole('tab', { name: 'Logs' }));
    expect(await screen.findByText('SSH connection to 192.168.1.20 established.')).toBeTruthy();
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
