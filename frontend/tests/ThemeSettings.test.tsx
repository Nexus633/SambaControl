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
import { THEME_STORAGE_KEY } from '../src/lib/theme';
import { installBackend } from './fixtures';

afterEach(() => {
  cleanup();
  localStorage.clear();
  delete document.documentElement.dataset.theme;
  document.querySelector('meta[name="color-scheme"]')?.remove();
  Object.defineProperty(window, 'go', { configurable: true, value: undefined });
});

describe('Dark Mode (System / Hell / Dunkel)', () => {
  it('lädt gespeichertes Theme, erlaubt Vorschau/Verwerfen und speichert Änderungen persistent', async () => {
    const backend = installBackend();
    backend.GetAppSettings.mockResolvedValue({
      language: 'de',
      theme: 'dark',
      showSpecialShares: false,
      updatedAt: new Date(0).toISOString(),
    });

    render(<App />);
    await waitFor(() => expect(screen.getByRole('button', { name: /^NAS Zuhause/ })).toBeTruthy());

    await waitFor(() => {
      expect(document.documentElement.dataset.theme).toBe('dark');
      const meta = document.querySelector<HTMLMetaElement>('meta[name="color-scheme"]');
      expect(meta?.content).toBe('dark');
      expect(localStorage.getItem(THEME_STORAGE_KEY)).toBe('dark');
    });

    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));
    const themeSelect = screen.getByLabelText('Farbschema') as HTMLSelectElement;
    expect(themeSelect.value).toBe('dark');

    // Vorschau auf Hell -> beim Verwerfen zurück zu Dunkel
    fireEvent.change(themeSelect, { target: { value: 'light' } });
    expect(document.documentElement.dataset.theme).toBe('light');

    fireEvent.click(screen.getByRole('button', { name: 'Zurück' }));
    const discardDialog = await screen.findByRole('alertdialog');
    fireEvent.click(within(discardDialog).getByRole('button', { name: 'Verwerfen' }));
    await waitFor(() => expect(document.documentElement.dataset.theme).toBe('dark'));
    expect(backend.SaveAppSettings).not.toHaveBeenCalled();

    // Zurück in App-Einstellungen -> auf System wechseln & speichern
    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));
    fireEvent.change(screen.getByLabelText('Farbschema'), { target: { value: 'system' } });
    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));

    await waitFor(() =>
      expect(backend.SaveAppSettings).toHaveBeenCalledWith(
        expect.objectContaining({ theme: 'system' }),
      ),
    );
    expect(document.documentElement.dataset.theme).toBe('system');
    expect(document.querySelector<HTMLMetaElement>('meta[name="color-scheme"]')?.content).toBe('light dark');
    expect(localStorage.getItem(THEME_STORAGE_KEY)).toBeNull();
  });
});
