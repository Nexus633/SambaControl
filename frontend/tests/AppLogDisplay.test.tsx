// @vitest-environment jsdom
import { afterEach, describe, expect, it } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import AppSettingsPanel from '../src/components/AppSettingsPanel';
import { LanguageProvider } from '../src/i18n';
import { installBackend } from './fixtures';

const mockUpdater = {
  appVersion: '1.0.0',
  status: null,
  checking: false,
  downloading: false,
  installing: false,
  error: '',
  checkedUpToDate: false,
  bannerVisible: false,
  checkNow: async () => undefined,
  downloadNow: async () => undefined,
  installAndRestart: async () => undefined,
  dismissBanner: () => undefined,
};

afterEach(() => {
  cleanup();
  Object.defineProperty(window, 'go', { configurable: true, value: undefined });
});

describe('app log localization', () => {
  it('translates structured and legacy Windows in-use detach logs in English without raw German OS text', async () => {
    const backend = installBackend();
    backend.GetAppSettings.mockResolvedValue({ language: 'en', updatedAt: '2026-12-27T12:00:00Z' });
    backend.GetAppLogs.mockResolvedValue([
      {
        timestamp: '2026-12-27T13:43:05Z',
        level: 'error',
        message: 'log.networkDriveDetachFailed',
        detail:
          'Entweder sind Dateien geöffnet, oder die Suche in den Verzeichnissen auf H: ist noch nicht abgeschlossen. Soll die Verbindung getrennt werden? (J/N) [N]: Es wurde keine gültige Antwort gegeben.',
      },
      {
        timestamp: '2026-12-27T13:44:00Z',
        level: 'info',
        message: 'log.networkDriveForceDetached',
        params: { drive: 'H:' },
      },
      {
        timestamp: '2026-12-27T13:44:30Z',
        level: 'error',
        message: 'log.networkDriveDetachInUse',
        params: { drive: 'Z:' },
      },
    ]);

    render(
      <LanguageProvider>
        <AppSettingsPanel
          onBack={() => undefined}
          onDataChanged={() => undefined}
          showSpecialShares={false}
          onShowSpecialSharesChange={() => undefined}
          autoCheckUpdates={false}
          onAutoCheckUpdatesChange={() => undefined}
          updater={mockUpdater}
        />
      </LanguageProvider>,
    );

    await waitFor(() => expect(screen.getByRole('tab', { name: 'Logs' })).toBeTruthy());
    fireEvent.click(screen.getByRole('tab', { name: 'Logs' }));

    expect(
      await screen.findByText('Network drive H: could not be disconnected (open files or active directory search)'),
    ).toBeTruthy();
    expect(screen.getByText('Network drive H: force-disconnected')).toBeTruthy();
    expect(
      screen.getByText('Network drive Z: could not be disconnected (open files or active directory search)'),
    ).toBeTruthy();
    expect(screen.queryByText(/Entweder sind Dateien geöffnet/)).toBeNull();
  });

  it('translates structured network drive logs in German', async () => {
    const backend = installBackend();
    backend.GetAppSettings.mockResolvedValue({ language: 'de', updatedAt: '2026-12-27T12:00:00Z' });
    backend.GetAppLogs.mockResolvedValue([
      {
        timestamp: '2026-12-27T13:44:00Z',
        level: 'info',
        message: 'log.networkDriveForceDetached',
        params: { drive: 'H:' },
      },
      {
        timestamp: '2026-12-27T13:44:30Z',
        level: 'error',
        message: 'log.networkDriveDetachInUse',
        params: { drive: 'H:' },
      },
    ]);

    render(
      <LanguageProvider>
        <AppSettingsPanel
          onBack={() => undefined}
          onDataChanged={() => undefined}
          showSpecialShares={false}
          onShowSpecialSharesChange={() => undefined}
          autoCheckUpdates={false}
          onAutoCheckUpdatesChange={() => undefined}
          updater={mockUpdater}
        />
      </LanguageProvider>,
    );

    await waitFor(() => expect(screen.getByRole('tab', { name: 'Logs' })).toBeTruthy());
    fireEvent.click(screen.getByRole('tab', { name: 'Logs' }));

    expect(await screen.findByText('Netzlaufwerk H: erzwungen getrennt')).toBeTruthy();
    expect(
      screen.getByText('Netzlaufwerk H: konnte nicht getrennt werden (geöffnete Dateien oder laufende Verzeichnissuche)'),
    ).toBeTruthy();
  });
});
