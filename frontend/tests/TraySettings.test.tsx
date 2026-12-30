// @vitest-environment jsdom
import { afterEach, describe, expect, it } from 'vitest';
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from '@testing-library/react';
import App from '../src/App';
import { installBackend } from './fixtures';

afterEach(() => {
  cleanup();
  localStorage.clear();
  Object.defineProperty(window, 'go', { configurable: true, value: undefined });
  Object.defineProperty(window, 'runtime', { configurable: true, value: undefined });
});

describe('Tray-Einstellungen und Minimieren mit ungespeicherten Änderungen', () => {
  it('speichert Autostart- und Tray-Einstellungen in AppSettings', async () => {
    const backend = installBackend();
    render(<App />);
    await waitFor(() => expect(screen.getByRole('button', { name: /^NAS Zuhause/ })).toBeTruthy());

    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));

    expect(screen.queryByRole('checkbox', { name: 'Minimiert im System-Tray starten' })).toBeNull();
    const startWithWindows = screen.getByRole('checkbox', { name: 'Mit Windows starten' }) as HTMLInputElement;
    const minimizeOnClose = screen.getByRole('checkbox', { name: 'Beim Schließen in den System-Tray minimieren' }) as HTMLInputElement;

    fireEvent.click(startWithWindows);
    fireEvent.click(minimizeOnClose);
    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));

    await waitFor(() =>
      expect(backend.SaveAppSettings).toHaveBeenCalledWith(
        expect.objectContaining({
          startWithWindows: true,
          minimizeToTrayOnClose: true,
        }),
      ),
    );
  });

  it('fragt bei app:before-minimize-to-tray nach und ruft erst nach Bestätigung ConfirmMinimizeToTray auf', async () => {
    const backend = installBackend();
    const handlers: Record<string, () => void> = {};
    Object.defineProperty(window, 'runtime', {
      configurable: true,
      value: {
        EventsOnMultiple: (event: string, cb: () => void) => {
          handlers[event] = cb;
          return () => {
            delete handlers[event];
          };
        },
        EventsOn: (event: string, cb: () => void) => {
          handlers[event] = cb;
          return () => {
            delete handlers[event];
          };
        },
        EventsOff: () => undefined,
        EventsOffAll: () => undefined,
      },
    });

    render(<App />);
    await waitFor(() => expect(screen.getByRole('button', { name: /^NAS Zuhause/ })).toBeTruthy());

    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));
    fireEvent.click(screen.getByRole('checkbox', { name: 'Sonderfreigaben anzeigen' }));

    expect(handlers['app:before-minimize-to-tray']).toBeDefined();

    // 1. Abbrechen -> Fenster bleibt offen, kein ConfirmMinimizeToTray, kein ConfirmQuit
    handlers['app:before-minimize-to-tray']?.();
    const cancelDialog = await screen.findByRole('alertdialog');
    fireEvent.click(within(cancelDialog).getByRole('button', { name: 'Abbrechen' }));
    expect(backend.ConfirmMinimizeToTray).not.toHaveBeenCalled();
    expect(backend.ConfirmQuit).not.toHaveBeenCalled();
    expect(screen.getByRole('heading', { name: 'App-Einstellungen' })).toBeTruthy();

    // 2. Verwerfen -> ruft ConfirmMinimizeToTray auf (nicht ConfirmQuit)
    handlers['app:before-minimize-to-tray']?.();
    const discardDialog = await screen.findByRole('alertdialog');
    fireEvent.click(within(discardDialog).getByRole('button', { name: 'Verwerfen' }));
    await waitFor(() => expect(backend.ConfirmMinimizeToTray).toHaveBeenCalledTimes(1));
    expect(backend.ConfirmQuit).not.toHaveBeenCalled();
  });
});
