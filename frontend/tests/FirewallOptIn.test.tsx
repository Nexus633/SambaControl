// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { LanguageProvider } from '../src/i18n';
import FirewallCard from '../src/components/FirewallCard';
import FirewallNotice from '../src/components/FirewallNotice';
import { installBackend, readyHostFacts } from './fixtures';

afterEach(() => {
  cleanup();
  localStorage.clear();
  Object.defineProperty(window, 'go', { configurable: true, value: undefined });
});

describe('Firewall Opt-In UI', () => {
  it('allows declining or opting in via FirewallNotice when blocked, and hides when allowed', async () => {
    const backend = installBackend();
    const { rerender } = render(
      <LanguageProvider>
        <FirewallNotice
          profileID="srv-1"
          facts={{
            ...readyHostFacts,
            firewallBackend: 'firewalld',
            firewallStatus: 'blocked',
            firewallCommand: 'firewall-cmd --permanent --add-service=samba && firewall-cmd --reload',
          }}
          hideWhenAllowed
        />
      </LanguageProvider>,
    );

    expect(screen.getByText('Firewall aktiv (firewalld) — Samba nicht freigegeben')).toBeTruthy();
    expect(screen.getByText('firewall-cmd --permanent --add-service=samba && firewall-cmd --reload')).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: 'Ablehnen' }));
    expect(backend.AllowSambaFirewall).not.toHaveBeenCalled();
    expect(screen.getByText('Firewall (firewalld): aktiv — Samba-Freigabe abgelehnt')).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: 'Doch freigeben' }));
    await waitFor(() => {
      expect(backend.AllowSambaFirewall).toHaveBeenCalledWith('srv-1');
    });

    rerender(
      <LanguageProvider>
        <FirewallNotice
          profileID="srv-1"
          facts={{
            ...readyHostFacts,
            firewallBackend: 'firewalld',
            firewallStatus: 'allowed',
          }}
          hideWhenAllowed
        />
      </LanguageProvider>,
    );
    expect(screen.queryByText(/Firewall/)).toBeNull();
  });

  it('allows and removes Samba rules in FirewallCard inside System & Status', async () => {
    const backend = installBackend();
    const { rerender } = render(
      <LanguageProvider>
        <FirewallCard
          profileID="srv-1"
          facts={{
            ...readyHostFacts,
            firewallBackend: 'ufw',
            firewallStatus: 'blocked',
            firewallCommand: 'ufw allow Samba',
          }}
        />
      </LanguageProvider>,
    );

    expect(screen.getByText('Firewall (UFW)')).toBeTruthy();
    expect(screen.getByText('Samba/SMB (Port 445) nicht freigegeben')).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: 'Samba in Firewall freigeben' }));
    await waitFor(() => {
      expect(backend.AllowSambaFirewall).toHaveBeenCalledWith('srv-1');
    });

    rerender(
      <LanguageProvider>
        <FirewallCard
          profileID="srv-1"
          facts={{
            ...readyHostFacts,
            firewallBackend: 'firewalld',
            firewallStatus: 'allowed',
          }}
        />
      </LanguageProvider>,
    );

    expect(screen.getByText('Firewall (firewalld)')).toBeTruthy();
    expect(screen.getByText('Samba/SMB (Port 445) freigegeben')).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: 'Samba-Regel entfernen' }));
    await waitFor(() => {
      expect(backend.RemoveSambaFirewall).toHaveBeenCalledWith('srv-1');
    });
  });
});
