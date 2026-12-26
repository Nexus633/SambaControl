// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { LanguageProvider } from '../src/i18n';
import NetworkDriveDialog from '../src/components/NetworkDriveDialog';
import { addNetworkDrive, type Share } from '../src/sshApi';

vi.mock('../src/sshApi', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../src/sshApi')>();
  return { ...actual, addNetworkDrive: vi.fn() };
});

const mapDrive = vi.mocked(addNetworkDrive);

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

    fireEvent.change(screen.getByLabelText('Benutzer'), { target: { value: 'samba user' } });
    fireEvent.change(screen.getByLabelText('Passwort'), { target: { value: 'secret' } });
    fireEvent.click(screen.getByLabelText(/Windows merkt sich das Passwort/));
    fireEvent.click(screen.getByRole('button', { name: 'Netzlaufwerk hinzufügen' }));

    await waitFor(() => {
      expect(mapDrive).toHaveBeenCalledWith('profile-1', 'archive', 'Z:', 'samba user', 'secret', true);
    });
    expect(onMapped).toHaveBeenCalledTimes(1);
  });

  it('shows an error when the mapping fails', async () => {
    mapDrive.mockRejectedValue(new Error('Systemfehler 53'));
    const onMapped = renderDialog();

    fireEvent.change(screen.getByLabelText('Benutzer'), { target: { value: 'samba user' } });
    fireEvent.change(screen.getByLabelText('Passwort'), { target: { value: 'secret' } });
    fireEvent.click(screen.getByRole('button', { name: 'Netzlaufwerk hinzufügen' }));

    expect(await screen.findByText('Systemfehler 53')).toBeTruthy();
    expect(onMapped).not.toHaveBeenCalled();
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