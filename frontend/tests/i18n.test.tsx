// @vitest-environment jsdom
import { afterEach, describe, expect, it } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import de from '../src/lang/de.json';
import en from '../src/lang/en.json';
import { detectSystemLanguage, LanguageProvider, useLanguage } from '../src/i18n';
import { installBackend } from './fixtures';

function flatten(value: unknown, prefix = ''): string[] {
  if (value === null || typeof value !== 'object') return prefix ? [prefix] : [];
  const keys: string[] = [];
  for (const [key, child] of Object.entries(value as Record<string, unknown>)) {
    keys.push(...flatten(child, prefix ? `${prefix}.${key}` : key));
  }
  return keys;
}

function LanguageProbe() {
  const { language, setLanguage } = useLanguage();
  return (
    <div>
      <span data-testid="lang">{language}</span>
      <button type="button" onClick={() => setLanguage('en')}>
        en
      </button>
      <button type="button" onClick={() => setLanguage('de')}>
        de
      </button>
    </div>
  );
}

afterEach(() => {
  cleanup();
  Object.defineProperty(window, 'go', { configurable: true, value: undefined });
  Object.defineProperty(navigator, 'language', { configurable: true, value: 'de-DE' });
  Object.defineProperty(navigator, 'languages', { configurable: true, value: ['de-DE'] });
});

describe('translation keys and language settings', () => {
  it('has matching keys in German and English', () => {
    expect(flatten(en).sort()).toEqual(flatten(de).sort());
  });

  it('detects German or English from system locales with English fallback', () => {
    expect(detectSystemLanguage(['de-DE'])).toBe('de');
    expect(detectSystemLanguage(['en-US'])).toBe('en');
    expect(detectSystemLanguage(['fr-FR'])).toBe('en');
    expect(detectSystemLanguage(['fr-FR', 'de-AT'])).toBe('de');
  });

  it('persists selected language via backend app settings and restores it on remount', async () => {
    const backend = installBackend();
    render(
      <LanguageProvider>
        <LanguageProbe />
      </LanguageProvider>,
    );
    expect(screen.getByTestId('lang').textContent).toBe('de');

    fireEvent.click(screen.getByRole('button', { name: 'en' }));
    await waitFor(() =>
      expect(backend.SaveAppSettings).toHaveBeenCalledWith(
        expect.objectContaining({ language: 'en' }),
      ),
    );
    expect(screen.getByTestId('lang').textContent).toBe('en');

    cleanup();
    render(
      <LanguageProvider>
        <LanguageProbe />
      </LanguageProvider>,
    );
    await waitFor(() => expect(screen.getByTestId('lang').textContent).toBe('en'));
  });

  it('uses system language when backend app settings have no saved language', async () => {
    installBackend();
    Object.defineProperty(navigator, 'language', { configurable: true, value: 'en-US' });
    Object.defineProperty(navigator, 'languages', { configurable: true, value: ['en-US'] });

    render(
      <LanguageProvider>
        <LanguageProbe />
      </LanguageProvider>,
    );
    await waitFor(() => expect(screen.getByTestId('lang').textContent).toBe('en'));

    cleanup();
    Object.defineProperty(navigator, 'language', { configurable: true, value: 'de-DE' });
    Object.defineProperty(navigator, 'languages', { configurable: true, value: ['de-DE'] });

    render(
      <LanguageProvider>
        <LanguageProbe />
      </LanguageProvider>,
    );
    await waitFor(() => expect(screen.getByTestId('lang').textContent).toBe('de'));
  });
});
