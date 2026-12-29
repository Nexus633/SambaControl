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

describe('non-root SSH sudo support', () => {
  it('prompts for sudo password when required, verifies it, and loads shares once ready', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ProbeServer
      .mockResolvedValueOnce({
        ...readyHostFacts,
        ready: false,
        privilegeMode: 'sudo-password-required',
        issues: ['Sudo-Passwort erforderlich, um Verwaltungsbefehle als Nicht-Root-Benutzer auszuführen.'],
      })
      .mockResolvedValueOnce({
        ...readyHostFacts,
        ready: true,
        privilegeMode: 'sudo-password',
      });
    backend.ListShares.mockResolvedValue([
      { name: 'daten', path: '/srv/daten', comment: 'Shared', readOnly: false, validUsers: 'samba-test', special: false, available: true },
    ]);

    await renderWithProfile();

    fireEvent.click(await screen.findByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ssh-pw' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));

    const sudoHeading = await screen.findByRole('heading', { level: 2, name: 'Sudo-Passwort erforderlich' });
    const dialog = sudoHeading.closest('section')!;
    const pwInput = within(dialog).getByLabelText('Sudo-Passwort') as HTMLInputElement;
    fireEvent.change(pwInput, { target: { value: 'sudo-secret' } });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Bestätigen' }));

    await waitFor(() => expect(backend.SetServerSudoPassword).toHaveBeenCalledWith('srv-1', 'sudo-secret'));
    await waitFor(() => expect(backend.ListShares).toHaveBeenCalledTimes(1));
    fireEvent.click(await screen.findByRole('tab', { name: 'Freigaben' }));
    expect(await screen.findByText('daten')).toBeTruthy();
  });

  it('shows a localized error in SudoPasswordDialog when sudo verification fails', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ProbeServer.mockResolvedValue({
      ...readyHostFacts,
      ready: false,
      privilegeMode: 'sudo-password-required',
      issues: ['Sudo-Passwort erforderlich, um Verwaltungsbefehle als Nicht-Root-Benutzer auszuführen.'],
    });
    backend.SetServerSudoPassword.mockRejectedValueOnce(new Error('sudo-password-invalid'));

    await renderWithProfile();

    fireEvent.click(await screen.findByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ssh-pw' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));

    const sudoHeading = await screen.findByRole('heading', { level: 2, name: 'Sudo-Passwort erforderlich' });
    const dialog = sudoHeading.closest('section')!;
    fireEvent.change(within(dialog).getByLabelText('Sudo-Passwort'), { target: { value: 'wrong-pw' } });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Bestätigen' }));

    expect(await within(dialog).findByText('Das eingegebene Sudo-Passwort ist falsch.')).toBeTruthy();
  });

  it('shows a dedicated sudo-unavailable banner without onboarding and resumes via Check again', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ProbeServer
      .mockResolvedValueOnce({
        ...readyHostFacts,
        ready: false,
        privilegeMode: 'sudo-unavailable',
        issues: ['sudo ist auf diesem Server nicht verfügbar oder der Benutzer hat keine sudo-Berechtigung.'],
      })
      .mockResolvedValueOnce({
        ...readyHostFacts,
        ready: false,
        privilegeMode: 'sudo-password-required',
        issues: ['Sudo-Passwort erforderlich, um Verwaltungsbefehle als Nicht-Root-Benutzer auszuführen.'],
      });

    await renderWithProfile();

    fireEvent.click(await screen.findByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ssh-pw' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));

    expect((await screen.findAllByText('Sudo nicht verfügbar')).length).toBeGreaterThan(0);
    expect(screen.queryByRole('button', { name: 'Einrichtung öffnen' })).toBeNull();
    expect(screen.queryByRole('heading', { name: /einrichten/i })).toBeNull();

    fireEvent.click(screen.getAllByRole('button', { name: 'Erneut prüfen' })[0]);
    expect(await screen.findByRole('heading', { level: 2, name: 'Sudo-Passwort erforderlich' })).toBeTruthy();
  });

  it('resets view, host facts, and stale onboarding errors on disconnect and reconnect', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.DisconnectServer.mockResolvedValue(undefined);
    backend.ProbeServer
      .mockResolvedValueOnce({
        ...readyHostFacts,
        ready: true,
        privilegeMode: 'root',
      })
      .mockResolvedValueOnce({
        ...readyHostFacts,
        ready: false,
        configPrepared: false,
        privilegeMode: 'sudo-nopasswd',
        issues: ['Samba-Konfigurationsstruktur (/etc/samba/smb.d, /etc/samba/backups) ist noch nicht eingerichtet.'],
      });
    backend.ListShares.mockResolvedValue([]);

    await renderWithProfile();

    fireEvent.click(await screen.findByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ssh-pw' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));

    await waitFor(() => expect(backend.ListShares).toHaveBeenCalledTimes(1));
    fireEvent.click(screen.getByRole('tab', { name: 'Samba-Benutzer' }));
    expect(screen.getByRole('tab', { name: 'Samba-Benutzer' }).getAttribute('aria-selected')).toBe('true');

    fireEvent.click(screen.getByRole('button', { name: 'Verbindung trennen' }));
    const confirmDialog = await screen.findByRole('alertdialog');
    fireEvent.click(within(confirmDialog).getByRole('button', { name: 'Verbindung trennen' }));

    await waitFor(() => expect(backend.DisconnectServer).toHaveBeenCalledWith('srv-1'));
    expect(screen.getByRole('tab', { name: 'System & Status' }).getAttribute('aria-selected')).toBe('true');

    fireEvent.click(await screen.findByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ssh-pw' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));

    expect(await screen.findByRole('heading', { name: 'NAS Zuhause einrichten' })).toBeTruthy();
  });

  it('shows a permanent non-dismissible red security banner for direct root logins and hides it for sudo users', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ProbeServer.mockResolvedValueOnce({
      ...readyHostFacts,
      ready: true,
      privilegeMode: 'root',
    });
    backend.ListShares.mockResolvedValue([]);

    await renderWithProfile();

    fireEvent.click(await screen.findByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ssh-pw' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));

    const alert = await screen.findByRole('alert');
    expect(alert.textContent).toContain('Sicherheitswarnung: Direkte Root-Anmeldung aktiv');
    expect(within(alert).queryByRole('button')).toBeNull();

    backend.DisconnectServer.mockResolvedValue(undefined);
    fireEvent.click(screen.getByRole('button', { name: 'Verbindung trennen' }));
    fireEvent.click(within(await screen.findByRole('alertdialog')).getByRole('button', { name: 'Verbindung trennen' }));

    backend.ProbeServer.mockResolvedValueOnce({
      ...readyHostFacts,
      ready: true,
      privilegeMode: 'sudo-password',
    });
    fireEvent.click(await screen.findByRole('button', { name: 'SSH verbinden' }));
    fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ssh-pw' } });
    fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));

    await waitFor(() => expect(screen.queryByText('Sicherheitswarnung: Direkte Root-Anmeldung aktiv')).toBeNull());
  });
});
