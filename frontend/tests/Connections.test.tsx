// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { cleanup, render, screen, waitFor } from '@testing-library/react';
import { LanguageProvider } from '../src/i18n';
import ConnectionsPanel from '../src/components/ConnectionsPanel';
import { getSambaConnections, type SambaConnection } from '../src/sshApi';

vi.mock('../src/sshApi', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../src/sshApi')>();
  return { ...actual, getSambaConnections: vi.fn() };
});

const getConnections = vi.mocked(getSambaConnections);

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

function renderPanel() {
  render(
    <LanguageProvider>
      <ConnectionsPanel profileID="profile-1" />
    </LanguageProvider>,
  );
}

describe('ConnectionsPanel', () => {
  it('shows connected users, hosts and connect times', async () => {
    getConnections.mockResolvedValue([
      { username: 'alice', remote_machine: '192.168.1.10', hostname: 'alice-pc', connect_time: '2026-12-26T10:00:00' },
      { username: 'bob', remote_machine: '192.168.1.11', hostname: 'bob-pc' },
    ]);

    renderPanel();

    expect(await screen.findByText('alice')).toBeTruthy();
    expect(screen.getByText('192.168.1.10')).toBeTruthy();
    expect(screen.getByText('alice-pc')).toBeTruthy();
    expect(screen.getByText('2026-12-26T10:00:00')).toBeTruthy();
    expect(screen.getByText('bob')).toBeTruthy();
    expect(screen.getByText('—')).toBeTruthy();
    expect(getConnections).toHaveBeenCalledWith('profile-1');
  });

  it('shows an empty state when no sessions are active', async () => {
    getConnections.mockResolvedValue([]);
    renderPanel();
    expect(await screen.findByText('Keine aktiven Verbindungen')).toBeTruthy();
    expect(screen.getByText(/Es besteht derzeit keine SMB-Verbindung/)).toBeTruthy();
  });

  it('shows an error when smbstatus fails', async () => {
    getConnections.mockRejectedValue(new Error('smbstatus failed'));
    renderPanel();
    expect(await screen.findByText('smbstatus failed')).toBeTruthy();
  });

  it('refreshes on demand', async () => {
    getConnections.mockResolvedValueOnce([]).mockResolvedValueOnce([
      { username: 'carol', remote_machine: '192.168.1.12', hostname: 'carol-pc' },
    ]);
    renderPanel();
    await screen.findByText('Keine aktiven Verbindungen');
    await waitFor(() => expect(screen.getByRole('button', { name: 'Verbindungen aktualisieren' })).toBeTruthy());
    // The initial load finishes, then the refresh button is clickable.
    const refresh = screen.getByRole('button', { name: 'Verbindungen aktualisieren' });
    refresh.click();
    expect(await screen.findByText('carol')).toBeTruthy();
  });
});