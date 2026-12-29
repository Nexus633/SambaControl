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

function selectView(name: string) {
  fireEvent.click(screen.getByRole('tab', { name }));
}

async function connectWithPassword() {
  render(<App />);
  await waitFor(() => expect(screen.getByRole('button', { name: /^NAS Zuhause/ })).toBeTruthy());
  fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
  fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'ephemeral-secret' } });
  fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
  await within(screen.getByRole('banner')).findByText('Verbunden');
}

describe('Samba users, groups, and shares', () => {
  it('lists Samba users and deletes only after confirmation', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ListSambaUsers.mockResolvedValue([{ name: 'samba-test', uid: '1000' }]);
    await connectWithPassword();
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
    await connectWithPassword();
    selectView('Samba-Benutzer');
    await screen.findByText('Keine Samba-Benutzer sichtbar');

    fireEvent.click(screen.getByRole('button', { name: 'Benutzer anlegen' }));
    const dialog = screen.getByRole('dialog', { name: 'Samba-Benutzer anlegen' });
    fireEvent.change(within(dialog).getByLabelText('Benutzername'), { target: { value: 'alice' } });
    fireEvent.change(within(dialog).getByLabelText('Beschreibung / Notiz (optional)'), { target: { value: 'Backup Konto' } });
    fireEvent.change(within(dialog).getByLabelText('Passwort'), { target: { value: 'samba-secret' } });
    fireEvent.change(within(dialog).getByLabelText('Passwort bestätigen'), { target: { value: 'samba-secret' } });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Benutzer anlegen' }));

    await waitFor(() => expect(backend.CreateSambaUser).toHaveBeenCalledWith('srv-1', 'alice', 'samba-secret', 'Backup Konto'));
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

  it('changes the password of an existing Samba user', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ListSambaUsers.mockResolvedValue([{ name: 'samba-test', uid: '1000' }]);
    await connectWithPassword();
    selectView('Samba-Benutzer');
    await screen.findByText('samba-test');

    fireEvent.click(screen.getByRole('button', { name: 'Passwort' }));
    const dialog = screen.getByRole('dialog', { name: 'Passwort ändern: samba-test' });
    fireEvent.change(within(dialog).getByLabelText('Neues Passwort'), { target: { value: 'new-secret' } });
    fireEvent.change(within(dialog).getByLabelText('Passwort bestätigen'), { target: { value: 'other-secret' } });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Passwort ändern' }));
    expect(within(dialog).getByText('Passwörter stimmen nicht überein.')).toBeTruthy();
    expect(backend.ChangeSambaUserPassword).not.toHaveBeenCalled();

    fireEvent.change(within(dialog).getByLabelText('Passwort bestätigen'), { target: { value: 'new-secret' } });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Passwort ändern' }));

    await waitFor(() => expect(backend.ChangeSambaUserPassword).toHaveBeenCalledWith('srv-1', 'samba-test', 'new-secret'));
    expect(screen.queryByRole('dialog', { name: 'Passwort ändern: samba-test' })).toBeNull();
    expect(await screen.findByText('Passwort geändert und offene SMB-Sitzungen geschlossen.')).toBeTruthy();
  });

  it('updates only the user description without changing the password', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ListSambaUsers
      .mockResolvedValueOnce([{ name: 'samba-test', uid: '1000', description: 'Alt' }])
      .mockResolvedValue([{ name: 'samba-test', uid: '1000', description: 'Neu' }]);
    await connectWithPassword();
    selectView('Samba-Benutzer');
    await screen.findByText('Alt');

    fireEvent.click(screen.getByRole('button', { name: 'Passwort' }));
    const dialog = screen.getByRole('dialog', { name: 'Passwort ändern: samba-test' });
    fireEvent.change(within(dialog).getByLabelText('Beschreibung / Notiz (optional)'), { target: { value: 'Neu' } });
    fireEvent.click(within(dialog).getByRole('button', { name: 'Passwort ändern' }));

    await waitFor(() => expect(backend.UpdateSambaUserDescription).toHaveBeenCalledWith('srv-1', 'samba-test', 'Neu'));
    expect(backend.ChangeSambaUserPassword).not.toHaveBeenCalled();
    expect(await screen.findByText('Neu')).toBeTruthy();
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
    await connectWithPassword();
    selectView('Freigaben');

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

    expect(backend.CreateSambaShare).toHaveBeenCalledWith('srv-1', 'archive', '/srv/archive', 'Long term', true, 'staff @team', { hidden: false, recycleBin: false, recycleDir: '', recycleExcludeTemp: false, hideRecycleDir: false, macOS: false, timeMachine: false, showDotFiles: false, blockJunkFiles: false, guestOK: false });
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
    await connectWithPassword();
    selectView('Freigaben');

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
    await connectWithPassword();
    selectView('Freigaben');
    await screen.findByText('/srv/public');

    fireEvent.click(screen.getByRole('button', { name: 'Bearbeiten' }));
    const dialog = screen.getByRole('dialog', { name: /Freigabe bearbeiten: public/ });
    expect((within(dialog).getByLabelText('Pfad') as HTMLInputElement).readOnly).toBe(true);
    fireEvent.change(within(dialog).getByLabelText('Beschreibung (optional)'), { target: { value: 'Archive' } });
    fireEvent.click(within(dialog).getByLabelText('Nur lesen (kein Schreibzugriff)'));
    fireEvent.click(within(dialog).getByRole('button', { name: 'Schicken' }));

    await waitFor(() => expect(backend.UpdateSambaShare).toHaveBeenCalledWith('srv-1', 'public', '/srv/public', 'Archive', false, 'staff', { hidden: false, recycleBin: false, recycleDir: '', recycleExcludeTemp: false, hideRecycleDir: false, macOS: false, timeMachine: false, showDotFiles: false, blockJunkFiles: false, guestOK: false }));
    expect(await screen.findByText('/srv/public')).toBeTruthy();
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
    await connectWithPassword();
    selectView('Freigaben');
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
    await connectWithPassword();
    selectView('Freigaben');
    await screen.findByText('/srv/public');

    fireEvent.click(screen.getByRole('button', { name: 'Bearbeiten' }));
    const dialog = screen.getByRole('dialog', { name: /Freigabe bearbeiten: public/ });
    await waitFor(() => expect(within(dialog).getByRole('button', { name: 'Benutzer staff entfernen' })).toBeTruthy());
    fireEvent.click(within(dialog).getByRole('button', { name: 'Benutzer staff entfernen' }));
    fireEvent.click(within(dialog).getByRole('button', { name: 'Schicken' }));

    expect(await screen.findByText('Kein Zugriff')).toBeTruthy();
    expect(backend.UpdateSambaShare).toHaveBeenCalledWith('srv-1', 'public', '/srv/public', 'Public', false, '', { hidden: false, recycleBin: false, recycleDir: '', recycleExcludeTemp: false, hideRecycleDir: false, macOS: false, timeMachine: false, showDotFiles: false, blockJunkFiles: false, guestOK: false });
  });

  it('creates a group and adds a member', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ListSambaUsers.mockResolvedValue([{ name: 'alice', uid: '1000' }]);
    backend.ListSambaGroups
      .mockResolvedValueOnce([])
      .mockResolvedValueOnce([{ name: 'team', gid: '1001', members: [] }])
      .mockResolvedValue([{ name: 'team', gid: '1001', members: ['alice'] }]);
    await connectWithPassword();
    selectView('Gruppen');

    fireEvent.click(screen.getByRole('button', { name: '+ Gruppe anlegen' }));
    const createDialog = screen.getByRole('dialog', { name: /Gruppe anlegen/ });
    fireEvent.change(within(createDialog).getByLabelText('Gruppenname'), { target: { value: 'team' } });
    fireEvent.change(within(createDialog).getByLabelText('Beschreibung / Notiz (optional)'), { target: { value: 'Medien Zugriff' } });
    fireEvent.click(within(createDialog).getByRole('button', { name: 'Gruppe anlegen' }));

    await waitFor(() => expect(backend.CreateSambaGroup).toHaveBeenCalledWith('srv-1', 'team', 'Medien Zugriff'));
    expect(await screen.findByText('team')).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: 'Mitglieder' }));
    const memberDialog = screen.getByRole('dialog', { name: /Mitglieder: team/ });
    fireEvent.change(within(memberDialog).getByLabelText('Benutzer hinzufügen'), { target: { value: 'alice' } });
    fireEvent.click(within(memberDialog).getByRole('button', { name: 'Hinzufügen' }));

    await waitFor(() => expect(backend.AddSambaGroupMember).toHaveBeenCalledWith('srv-1', 'team', 'alice'));
    expect(within(memberDialog).getByText('alice')).toBeTruthy();

    fireEvent.change(within(memberDialog).getByLabelText('Beschreibung / Notiz (optional)'), { target: { value: 'Neue Team-Notiz' } });
    fireEvent.click(within(memberDialog).getByRole('button', { name: 'Speichern' }));
    await waitFor(() => expect(backend.UpdateSambaGroupDescription).toHaveBeenCalledWith('srv-1', 'team', 'Neue Team-Notiz'));
  });

  it('renders a group whose members arrive as null', async () => {
    const backend = installBackend();
    backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
    backend.ListSambaUsers.mockResolvedValue([]);
    backend.ListSambaGroups.mockResolvedValue([{ name: 'team', gid: '1001', members: null as unknown as string[] }]);
    await connectWithPassword();
    selectView('Gruppen');

    expect(await screen.findByText('team')).toBeTruthy();
    expect(screen.getAllByText('—').length).toBeGreaterThan(0);
  });
});
