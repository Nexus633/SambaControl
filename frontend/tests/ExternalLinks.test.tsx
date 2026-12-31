// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, within } from '@testing-library/react';
import AppSettingsPanel from '../src/components/AppSettingsPanel';
import { REPOSITORY_URL, SPONSORS_URL } from '../src/constants';
import { LanguageProvider } from '../src/i18n';
import { openExternalUrl } from '../src/lib/externalLinks';
import { installBackend } from './fixtures';

afterEach(() => {
  cleanup();
  Object.defineProperty(window, 'go', { configurable: true, value: undefined });
  Object.defineProperty(window, 'runtime', { configurable: true, value: undefined });
});

describe('external link handling', () => {
  it('opens external links via Wails BrowserOpenURL and prevents default WebView navigation', async () => {
    installBackend();
    const browserOpenURL = vi.fn();
    Object.defineProperty(window, 'runtime', {
      configurable: true,
      value: { BrowserOpenURL: browserOpenURL },
    });

    const releaseUrl = 'https://github.com/Nexus633/SambaControl/releases/tag/v1.1.0';
    const updater = {
      appVersion: '1.0.0',
      status: {
        currentVersion: '1.0.0',
        latestVersion: '1.1.0',
        updateAvailable: true,
        downloaded: false,
        releaseUrl,
        releaseNotes: '- Release note entry',
      },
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

    render(
      <LanguageProvider>
        <AppSettingsPanel
          onBack={() => undefined}
          onDataChanged={() => undefined}
          showSpecialShares={false}
          onShowSpecialSharesChange={() => undefined}
          autoCheckUpdates={false}
          onAutoCheckUpdatesChange={() => undefined}
          updater={updater}
        />
      </LanguageProvider>,
    );

    fireEvent.click(screen.getByRole('tab', { name: 'Backup & Updates' }));

    const repoLink = await screen.findByRole('link', { name: REPOSITORY_URL });
    const repoClick = fireEvent.click(repoLink);
    expect(repoClick).toBe(false);
    expect(browserOpenURL).toHaveBeenCalledWith(REPOSITORY_URL);

    const sponsorsLink = screen.getByRole('link', { name: 'GitHub Sponsors' });
    const sponsorsClick = fireEvent.click(sponsorsLink);
    expect(sponsorsClick).toBe(false);
    expect(browserOpenURL).toHaveBeenCalledWith(SPONSORS_URL);

    fireEvent.click(screen.getByRole('button', { name: 'Changelog anzeigen' }));
    const dialog = await screen.findByRole('dialog');
    const releaseLink = within(dialog).getByRole('link', { name: 'GitHub' });
    const releaseClick = fireEvent.click(releaseLink);
    expect(releaseClick).toBe(false);
    expect(browserOpenURL).toHaveBeenCalledWith(releaseUrl);

    expect(openExternalUrl('javascript:alert(1)')).toBe(false);
    expect(browserOpenURL).toHaveBeenCalledTimes(3);
  });
});
