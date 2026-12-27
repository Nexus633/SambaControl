// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import ChangelogDialog from '../src/components/ChangelogDialog';
import { LanguageProvider } from '../src/i18n';

afterEach(() => {
  cleanup();
  Object.defineProperty(window, 'runtime', { configurable: true, value: undefined });
});

describe('ChangelogDialog Markdown rendering', () => {
  it('renders headings, lists, bold text, inline code, and safe external links', () => {
    const openURL = vi.fn();
    Object.defineProperty(window, 'runtime', {
      configurable: true,
      value: { BrowserOpenURL: openURL },
    });

    const notes = [
      '## [1.1.0] - 2027-01-15',
      '',
      '### Added',
      '- **Quotas:** Configure `setquota` and `xfs_quota` limits.',
      '- See [Release notes](https://github.com/Nexus633/SambaControl/releases) for details.',
      '- Ignore [bad link](javascript:void).',
    ].join('\n');

    render(
      <LanguageProvider>
        <ChangelogDialog version="1.1.0" notes={notes} onClose={() => undefined} />
      </LanguageProvider>,
    );

    expect(screen.getByRole('heading', { name: '[1.1.0] - 2027-01-15', level: 3 })).toBeTruthy();
    expect(screen.getByRole('heading', { name: 'Added', level: 4 })).toBeTruthy();
    expect(screen.getByText('Quotas:').tagName).toBe('STRONG');
    expect(screen.getByText('setquota').tagName).toBe('CODE');

    const link = screen.getByRole('link', { name: 'Release notes' });
    fireEvent.click(link);
    expect(openURL).toHaveBeenCalledWith('https://github.com/Nexus633/SambaControl/releases');

    expect(screen.queryByRole('link', { name: 'bad link' })).toBeNull();
    expect(screen.getByText(/Ignore bad link\./)).toBeTruthy();
  });
});
