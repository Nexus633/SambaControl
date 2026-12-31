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
    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
    await waitFor(() =>
      expect(backend.SaveAppSettings).toHaveBeenCalledWith(
        expect.objectContaining({ showSpecialShares: true }),
      ),
    );
    await screen.findByText('App-Einstellungen gespeichert.');
    fireEvent.click(screen.getByRole('button', { name: 'Zurück' }));
    fireEvent.click(await screen.findByRole('tab', { name: 'Freigaben' }));

    expect(await screen.findByText('/home')).toBeTruthy();
    expect(screen.getByText('Sonderfreigabe')).toBeTruthy();
  });

  it('leaves app settings when a server is selected and returns with the back button', async () => {
    const backend = installBackend();
    await renderWithProfile();

    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));
    expect(screen.getByRole('heading', { name: 'App-Einstellungen' })).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: /^NAS Zuhause/ }));
    expect(screen.getByRole('heading', { name: 'System & Status', level: 1 })).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));
    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));
    expect(screen.getByRole('heading', { name: 'System & Status', level: 1 })).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));
    fireEvent.click(screen.getByRole('button', { name: 'Zurück' }));
    expect(screen.getByRole('heading', { name: 'System & Status', level: 1 })).toBeTruthy();
    expect(backend.ListServerProfiles).toHaveBeenCalled();
  });

  it('checks GitHub updates via backend, shows non-empty changelog, and renders GitHub Sponsors link', async () => {
    const backend = installBackend();
    backend.CheckForUpdates.mockResolvedValue({
      currentVersion: '1.0.0',
      latestVersion: '1.1.0',
      updateAvailable: true,
      downloaded: false,
      releaseNotes: '- Fix layout\n- Add changelog preview',
    });
    await renderWithProfile();
    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));
    fireEvent.click(screen.getByRole('tab', { name: 'Backup & Updates' }));

    expect(screen.queryByRole('textbox', { name: 'GitHub-Seite' })).toBeNull();
    expect(screen.getByRole('link', { name: 'https://github.com/Nexus633/SambaControl' })).toBeTruthy();
    const sponsorsLink = screen.getByRole('link', { name: 'GitHub Sponsors' }) as HTMLAnchorElement;
    expect(sponsorsLink.href).toBe('https://github.com/sponsors/Nexus633');

    fireEvent.click(screen.getByRole('button', { name: 'Update prüfen' }));
    expect(await screen.findByText('Neue Version verfügbar: v1.1.0')).toBeTruthy();
    expect(screen.queryByText(/Add changelog preview/)).toBeNull();

    fireEvent.click(screen.getByRole('button', { name: 'Changelog anzeigen' }));
    const dialog = await screen.findByRole('dialog');
    expect(within(dialog).getByText(/Add changelog preview/)).toBeTruthy();
    fireEvent.click(within(dialog).getByRole('button', { name: 'Schließen' }));
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(backend.CheckForUpdates).toHaveBeenCalledTimes(1);

    fireEvent.click(screen.getByRole('checkbox', { name: 'Automatisch nach Updates suchen und herunterladen' }));
    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
    await waitFor(() =>
      expect(backend.SaveAppSettings).toHaveBeenCalledWith(
        expect.objectContaining({ autoCheckUpdates: true }),
      ),
    );
  });

  it('switches the interface language from the language selector', async () => {
    installBackend();
    await renderWithProfile();
    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));

    fireEvent.change(screen.getByLabelText('Sprache'), { target: { value: 'en' } });
    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));

    expect(await screen.findByRole('heading', { name: 'App settings' })).toBeTruthy();
    expect(screen.getByRole('tab', { name: 'General' })).toBeTruthy();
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
    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
    await screen.findByRole('heading', { name: 'App settings' });
    fireEvent.click(screen.getByRole('tab', { name: 'Logs' }));
    expect(await screen.findByText('SSH connection to 192.168.1.20 established.')).toBeTruthy();
  });

  it('imports a backup via native file dialog and ignores cancellation cleanly', async () => {
    const backend = installBackend();
    await renderWithProfile();
    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));
    fireEvent.click(screen.getByRole('tab', { name: 'Backup & Updates' }));

    expect(document.querySelector('input[type="file"]')).toBeNull();

    const listCallsBefore = backend.ListServerProfiles.mock.calls.length;
    backend.ImportBackup.mockResolvedValueOnce('');
    fireEvent.click(screen.getByRole('button', { name: 'Backup importieren' }));
    await waitFor(() => expect(backend.ImportBackup).toHaveBeenCalledWith('Backup importieren', 'JSON-Backup (*.json)'));
    expect(backend.ListServerProfiles.mock.calls.length).toBe(listCallsBefore);
    expect(screen.queryByRole('status')).toBeNull();

    fireEvent.click(screen.getByRole('button', { name: 'Backup importieren' }));
    await waitFor(() => expect(backend.ListServerProfiles.mock.calls.length).toBeGreaterThan(listCallsBefore));
    expect(await screen.findByText('Backup importiert.')).toBeTruthy();
  });

  it('exports a backup via native save dialog and ignores cancellation cleanly', async () => {
    const backend = installBackend();
    await renderWithProfile();
    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));
    fireEvent.click(screen.getByRole('tab', { name: 'Backup & Updates' }));

    backend.ExportBackup.mockResolvedValueOnce('');
    fireEvent.click(screen.getByRole('button', { name: 'Backup exportieren' }));
    await waitFor(() =>
      expect(backend.ExportBackup).toHaveBeenCalledWith('1.0.0', 'Backup exportieren', 'JSON-Backup (*.json)'),
    );
    expect(screen.queryByRole('status')).toBeNull();

    fireEvent.click(screen.getByRole('button', { name: 'Backup exportieren' }));
    expect(await screen.findByText('Backup exportiert.')).toBeTruthy();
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
