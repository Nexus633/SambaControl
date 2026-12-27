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

describe('automatic app updater workflow', () => {
  it('auto-checks, downloads, toggles changelog when present, and restarts to install', async () => {
    const backend = installBackend();
    backend.GetAppSettings.mockResolvedValue({
      language: 'de',
      showSpecialShares: false,
      autoCheckUpdates: true,
      updatedAt: '2026-12-27T12:00:00Z',
    });
    backend.CheckForUpdates.mockResolvedValue({
      currentVersion: '1.0.0',
      latestVersion: '1.1.0',
      updateAvailable: true,
      downloaded: false,
      releaseNotes: '- Neue Funktion A\n- Fehlerbehebung B',
      mockMode: true,
    });
    backend.DownloadUpdate.mockResolvedValue({
      currentVersion: '1.0.0',
      latestVersion: '1.1.0',
      updateAvailable: true,
      downloaded: true,
      releaseNotes: '- Neue Funktion A\n- Fehlerbehebung B',
      installerPath: 'C:\\Temp\\updates\\SambaControl-1.1.0-setup.exe',
      mockMode: true,
    });

    render(<App />);

    await waitFor(() => expect(backend.CheckForUpdates).toHaveBeenCalledTimes(1));
    await waitFor(() => expect(backend.DownloadUpdate).toHaveBeenCalledTimes(1));

    const toggle = await screen.findByRole('button', { name: 'Changelog anzeigen' });
    expect(screen.queryByText(/Neue Funktion A/)).toBeNull();
    fireEvent.click(toggle);
    const dialog = await screen.findByRole('dialog');
    expect(within(dialog).getByText(/Neue Funktion A/)).toBeTruthy();
    fireEvent.click(within(dialog).getByRole('button', { name: 'Schließen' }));
    expect(screen.queryByRole('dialog')).toBeNull();

    const restartButton = screen.getByRole('button', { name: 'Neu starten & aktualisieren' });
    expect(screen.getAllByText('Update v1.1.0 ist bereit').length).toBeGreaterThanOrEqual(1);
    fireEvent.click(restartButton);

    await waitFor(() => expect(backend.InstallUpdateAndRestart).toHaveBeenCalledTimes(1));
  });

  it('hides changelog toggle when releaseNotes is empty', async () => {
    const backend = installBackend();
    backend.GetAppSettings.mockResolvedValue({
      language: 'de',
      showSpecialShares: false,
      autoCheckUpdates: true,
      updatedAt: '2026-12-27T12:00:00Z',
    });
    backend.CheckForUpdates.mockResolvedValue({
      currentVersion: '1.0.0',
      latestVersion: '1.1.0',
      updateAvailable: true,
      downloaded: true,
      releaseNotes: '   ',
      installerPath: 'C:\\Temp\\updates\\SambaControl-1.1.0-setup.exe',
    });

    render(<App />);

    await screen.findByRole('button', { name: 'Neu starten & aktualisieren' });
    expect(screen.queryByRole('button', { name: 'Changelog anzeigen' })).toBeNull();
  });
});
