// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { LanguageProvider } from '../src/i18n';
import HostPreflightPanel from '../src/components/HostPreflightPanel';
import ShareEditDialog from '../src/components/ShareEditDialog';
import { installBackend, readyHostFacts } from './fixtures';

afterEach(() => {
  cleanup();
  localStorage.clear();
  Object.defineProperty(window, 'go', { configurable: true, value: undefined });
});

describe('SELinux UI support', () => {
  it('renders balanced 3x3 host facts including privilege mode, ACLs, and SELinux', () => {
    const { rerender } = render(
      <LanguageProvider>
        <HostPreflightPanel
          facts={{
            ...readyHostFacts,
            privilegeMode: 'sudo-password',
            selinuxMode: 'enforcing',
            binaries: {
              ...readyHostFacts.binaries,
              semanage: '/usr/sbin/semanage',
              restorecon: '/usr/sbin/restorecon',
            },
          }}
          loading={false}
          onRefresh={vi.fn()}
          onOpenOnboarding={vi.fn()}
          preparing={false}
        />
      </LanguageProvider>,
    );

    expect(screen.getByText('Zugriffsmodus')).toBeTruthy();
    expect(screen.getByText('sudo (Passwort)')).toBeTruthy();
    expect(screen.getByText('POSIX-ACLs')).toBeTruthy();
    expect(screen.getByText('Verfügbar')).toBeTruthy();
    expect(screen.getByText('SELinux')).toBeTruthy();
    expect(screen.getByText('Aktiv (Enforcing, verwaltet)')).toBeTruthy();

    rerender(
      <LanguageProvider>
        <HostPreflightPanel
          facts={{
            ...readyHostFacts,
            privilegeMode: 'root',
          }}
          loading={false}
          onRefresh={vi.fn()}
          onOpenOnboarding={vi.fn()}
          preparing={false}
        />
      </LanguageProvider>,
    );

    expect(screen.getByText('root (direkt)')).toBeTruthy();
    expect(screen.getByText('Nicht aktiv')).toBeTruthy();
  });

  it('shows 1-click SELinux fix button when CheckDirectoryAccess reports wrong context', async () => {
    const backend = installBackend();
    backend.CheckDirectoryAccess
      .mockResolvedValueOnce([
        { principal: 'SELinux', reason: 'SELinux-Kontext ist default_t statt samba_share_t' },
      ])
      .mockResolvedValueOnce([]);

    render(
      <LanguageProvider>
        <ShareEditDialog
          profileID="srv-1"
          mode="edit"
          initial={{
            name: 'media',
            path: '/srv/media',
            comment: '',
            readOnly: false,
            validUsers: 'staff',
            special: false,
            available: true,
          }}
          onCancel={vi.fn()}
          onSubmit={vi.fn()}
        />
      </LanguageProvider>,
    );

    fireEvent.click(screen.getByRole('button', { name: 'Rechte prüfen' }));
    expect(await screen.findByText(/SELinux-Kontext ist default_t statt samba_share_t/)).toBeTruthy();

    const applyButton = screen.getByRole('button', { name: 'SELinux-Kontext (samba_share_t) anwenden' });
    fireEvent.click(applyButton);

    await waitFor(() => {
      expect(backend.ApplyShareSELinuxContext).toHaveBeenCalledWith('srv-1', '/srv/media');
    });
    expect(await screen.findByText('Keine Schreibrecht-Probleme für die genannten Benutzer/Gruppen.')).toBeTruthy();
  });
});
