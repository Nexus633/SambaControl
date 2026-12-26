// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { LanguageProvider } from '../src/i18n';
import NetworkDriveDialog from '../src/components/NetworkDriveDialog';
import { addNetworkDrive, listSambaGroups, type Share } from '../src/sshApi';

vi.mock('../src/sshApi', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../src/sshApi')>();
  return {
    ...actual,
    addNetworkDrive: vi.fn(),
    listSambaUsers: vi.fn().mockResolvedValue([
      { name: 'samba user', uid: '1000' },
      { name: 'staff', uid: '1001' },
      { name: 'alice', uid: '1002' },
      { name: 'bob', uid: '1003' },
    ]),
    listSambaGroups: vi.fn().mockResolvedValue([]),
  };
});

const mapDrive = vi.mocked(addNetworkDrive);
const listGroups = vi.mocked(listSambaGroups);

const share: Share = {
  name: 'archive',
  path: '/srv/archive',
  comment: '',
  readOnly: false,
  validUsers: 'staff',
  special: false,
  available: true,
};

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

function renderDialog(onMapped = vi.fn(), shares: Share[] = [share], drives = ['Z:'], initialShareName = '') {
  render(
    <LanguageProvider>
      <NetworkDriveDialog
        profileID="profile-1"
        shares={shares}
        driveLetters={drives}
        initialShareName={initialShareName}
        onClose={() => {}}
        onMapped={onMapped}
      />
    </LanguageProvider>,
  );
  return onMapped;
}

describe('NetworkDriveDialog', () => {
  it('maps the selected share and forwards the save-password option', async () => {
    mapDrive.mockResolvedValue(undefined);
    const onMapped = renderDialog();

    await waitFor(() => expect(screen.getByRole('option', { name: 'staff' })).toBeTruthy());
    fireEvent.change(screen.getByLabelText('Benutzer'), { target: { value: 'staff' } });
    fireEvent.change(screen.getByLabelText('Passwort'), { target: { value: 'secret' } });
    fireEvent.click(screen.getByLabelText(/Windows merkt sich das Passwort/));
    fireEvent.click(screen.getByRole('button', { name: 'Netzlaufwerk hinzufügen' }));

    await waitFor(() => {
      expect(mapDrive).toHaveBeenCalledWith('profile-1', 'archive', 'Z:', 'staff', 'secret', true);
    });
    expect(onMapped).toHaveBeenCalledTimes(1);
  });

  it('shows an error when the mapping fails', async () => {
    mapDrive.mockRejectedValue(new Error('Systemfehler 53'));
    const onMapped = renderDialog();

    await waitFor(() => expect(screen.getByRole('option', { name: 'staff' })).toBeTruthy());
    fireEvent.change(screen.getByLabelText('Benutzer'), { target: { value: 'staff' } });
    fireEvent.change(screen.getByLabelText('Passwort'), { target: { value: 'secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'Netzlaufwerk hinzufügen' }));

    expect(await screen.findByText('Systemfehler 53')).toBeTruthy();
    expect(onMapped).not.toHaveBeenCalled();
  });

  it('offers only users allowed by a group in the share', async () => {
    mapDrive.mockResolvedValue(undefined);
    listGroups.mockResolvedValue([{ name: 'staff', gid: '1000', members: ['alice', 'bob'] }]);
    const groupShare: Share = { ...share, validUsers: '@staff' };
    renderDialog(vi.fn(), [groupShare], ['Z:']);

    await waitFor(() => expect(screen.getByRole('option', { name: 'alice' })).toBeTruthy());
    expect(screen.queryByRole('option', { name: 'staff' })).toBeNull();
    fireEvent.change(screen.getByLabelText('Benutzer'), { target: { value: 'alice' } });
    fireEvent.change(screen.getByLabelText('Passwort'), { target: { value: 'secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'Netzlaufwerk hinzufügen' }));

    await waitFor(() => {
      expect(mapDrive).toHaveBeenCalledWith('profile-1', 'archive', 'Z:', 'alice', 'secret', false);
    });
  });

  it('preselects the share requested by the caller', () => {
    renderDialog(vi.fn(), [share, { ...share, name: 'docs' }], ['Z:'], 'docs');
    expect((screen.getByLabelText('Freigabe') as HTMLSelectElement).value).toBe('docs');
  });

  it('blocks submission without manageable shares or free drive letters', () => {
    renderDialog(vi.fn(), [], []);
    expect(screen.getByText('Keine verwaltbaren Freigaben gefunden.')).toBeTruthy();
    const submit = screen.getByRole('button', { name: 'Netzlaufwerk hinzufügen' }) as HTMLButtonElement;
    expect(submit.disabled).toBe(true);
  });
});