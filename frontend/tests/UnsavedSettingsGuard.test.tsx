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

async function renderConnectedToServerSettings(backend: ReturnType<typeof installBackend>) {
  backend.ConnectServer.mockResolvedValue({ connected: true, requiresTrust: false });
  backend.GetSambaConfig.mockResolvedValue('[global]\n   workgroup = WORKGROUP\n');
  backend.GetSambaLogs.mockResolvedValue({ source: 'systemd-journald', entries: [], truncated: false });

  render(<App />);
  await waitFor(() => expect(screen.getByRole('button', { name: /^NAS Zuhause/ })).toBeTruthy());

  fireEvent.click(screen.getByRole('button', { name: 'SSH verbinden' }));
  fireEvent.change(screen.getByLabelText('SSH-Passwort'), { target: { value: 'secret' } });
  fireEvent.click(screen.getByRole('button', { name: 'SSH-Verbindung starten' }));
  await within(screen.getByRole('banner')).findByText('Verbunden');
  fireEvent.click(screen.getByRole('tab', { name: 'Server-Einstellungen' }));
  const workgroup = (await screen.findByLabelText('Workgroup')) as HTMLInputElement;
  await waitFor(() => expect(workgroup.value).toBe('WORKGROUP'));
  return workgroup;
}

describe('Ungespeicherte Änderungen Guard', () => {
  it('fragt bei ungespeicherten App-Einstellungen vor dem Verlassen nach (Abbrechen, Verwerfen, Speichern)', async () => {
    const backend = installBackend();
    render(<App />);
    await waitFor(() => expect(screen.getByRole('button', { name: /^NAS Zuhause/ })).toBeTruthy());

    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));
    const checkbox = screen.getByRole('checkbox', { name: 'Sonderfreigaben anzeigen' }) as HTMLInputElement;
    fireEvent.click(checkbox);
    expect(checkbox.checked).toBe(true);
    expect(backend.SaveAppSettings).not.toHaveBeenCalled();

    // 1. Abbrechen -> bleibt in App-Einstellungen mit unverändertem Entwurf
    fireEvent.click(screen.getByRole('button', { name: 'Zurück' }));
    const cancelDialog = await screen.findByRole('alertdialog');
    fireEvent.click(within(cancelDialog).getByRole('button', { name: 'Abbrechen' }));
    expect(screen.queryByRole('alertdialog')).toBeNull();
    expect(screen.getByRole('heading', { name: 'App-Einstellungen' })).toBeTruthy();
    expect(checkbox.checked).toBe(true);

    // 2. Verwerfen -> verlässt ohne zu speichern
    fireEvent.click(screen.getByRole('button', { name: 'Zurück' }));
    const discardDialog = await screen.findByRole('alertdialog');
    fireEvent.click(within(discardDialog).getByRole('button', { name: 'Verwerfen' }));
    expect(await screen.findByRole('heading', { name: 'System & Status', level: 1 })).toBeTruthy();
    expect(backend.SaveAppSettings).not.toHaveBeenCalled();

    // 3. Speichern & fortfahren -> speichert vor dem Verlassen
    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));
    const checkboxAgain = screen.getByRole('checkbox', { name: 'Sonderfreigaben anzeigen' }) as HTMLInputElement;
    expect(checkboxAgain.checked).toBe(false);
    fireEvent.click(checkboxAgain);
    fireEvent.click(screen.getByRole('button', { name: /^NAS Zuhause/ }));

    const saveDialog = await screen.findByRole('alertdialog');
    fireEvent.click(within(saveDialog).getByRole('button', { name: 'Speichern & fortfahren' }));

    await waitFor(() =>
      expect(backend.SaveAppSettings).toHaveBeenCalledWith(
        expect.objectContaining({ showSpecialShares: true }),
      ),
    );
    expect(await screen.findByRole('heading', { name: 'System & Status', level: 1 })).toBeTruthy();
    expect(await screen.findByText('App-Einstellungen gespeichert.')).toBeTruthy();
  });

  it('schützt ungespeicherte Server-Einstellungen beim Tab- und Bereichswechsel', async () => {
    const backend = installBackend();
    const workgroup = await renderConnectedToServerSettings(backend);

    fireEvent.change(workgroup, { target: { value: 'NEWGRP' } });

    // Sub-Tab-Wechsel zu Logs -> Abbrechen bleibt auf Konfiguration
    fireEvent.click(screen.getByRole('tab', { name: 'Logs' }));
    const dialog1 = await screen.findByRole('alertdialog');
    fireEvent.click(within(dialog1).getByRole('button', { name: 'Abbrechen' }));
    expect(screen.getByLabelText('Workgroup')).toBeTruthy();
    expect((screen.getByLabelText('Workgroup') as HTMLInputElement).value).toBe('NEWGRP');

    // Sub-Tab-Wechsel zu Logs -> Verwerfen setzt zurück und wechselt
    fireEvent.click(screen.getByRole('tab', { name: 'Logs' }));
    const dialog2 = await screen.findByRole('alertdialog');
    fireEvent.click(within(dialog2).getByRole('button', { name: 'Verwerfen' }));
    expect(await screen.findByRole('tabpanel', { name: 'Logs' })).toBeTruthy();
    expect(backend.SaveSambaConfig).not.toHaveBeenCalled();

    // Zurück auf Konfiguration -> wieder ändern und Haupt-Tab wechseln mit Speichern & fortfahren
    fireEvent.click(screen.getByRole('tab', { name: 'Konfiguration' }));
    const wg2 = (await screen.findByLabelText('Workgroup')) as HTMLInputElement;
    expect(wg2.value).toBe('WORKGROUP');
    fireEvent.change(wg2, { target: { value: 'OFFICE' } });

    fireEvent.click(screen.getByRole('tab', { name: 'Freigaben' }));
    const dialog3 = await screen.findByRole('alertdialog');
    fireEvent.click(within(dialog3).getByRole('button', { name: 'Speichern & fortfahren' }));

    await waitFor(() =>
      expect(backend.SaveSambaConfig).toHaveBeenCalledWith(
        'srv-1',
        expect.stringContaining('workgroup = OFFICE'),
      ),
    );
    expect(await screen.findByRole('region', { name: /Freigaben/ })).toBeTruthy();
  });

  it('fängt das Schließen des App-Fensters über X ab und ruft erst nach Bestätigung ConfirmQuit auf', async () => {
    const backend = installBackend();
    let beforeCloseHandler: (() => void) | undefined;
    Object.defineProperty(window, 'runtime', {
      configurable: true,
      value: {
        EventsOnMultiple: (event: string, cb: () => void) => {
          if (event === 'app:before-close') beforeCloseHandler = cb;
          return () => {
            if (beforeCloseHandler === cb) beforeCloseHandler = undefined;
          };
        },
        EventsOn: (event: string, cb: () => void) => {
          if (event === 'app:before-close') beforeCloseHandler = cb;
          return () => {
            if (beforeCloseHandler === cb) beforeCloseHandler = undefined;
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

    await waitFor(() =>
      expect(backend.SetHasUnsavedChanges).toHaveBeenCalledWith(true),
    );
    expect(beforeCloseHandler).toBeDefined();

    // Fenster-X -> Abbrechen darf ConfirmQuit nicht aufrufen
    beforeCloseHandler?.();
    const cancelDialog = await screen.findByRole('alertdialog');
    fireEvent.click(within(cancelDialog).getByRole('button', { name: 'Abbrechen' }));
    expect(backend.ConfirmQuit).not.toHaveBeenCalled();

    // Fenster-X -> Speichern & fortfahren speichert und ruft ConfirmQuit auf
    beforeCloseHandler?.();
    const saveDialog = await screen.findByRole('alertdialog');
    fireEvent.click(within(saveDialog).getByRole('button', { name: 'Speichern & fortfahren' }));

    await waitFor(() =>
      expect(backend.SaveAppSettings).toHaveBeenCalledWith(
        expect.objectContaining({ showSpecialShares: true }),
      ),
    );
    await waitFor(() => expect(backend.ConfirmQuit).toHaveBeenCalledTimes(1));
  });
});
