// @vitest-environment jsdom
import { afterEach, describe, expect, it } from 'vitest';
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from '@testing-library/react';
import App from '../src/App';
import { installBackend } from './fixtures';

afterEach(() => {
  cleanup();
  localStorage.clear();
  Object.defineProperty(window, 'go', { configurable: true, value: undefined });
  Object.defineProperty(window, 'runtime', { configurable: true, value: undefined });
});

describe('MCP Opt-In-Einstellung in den App-Einstellungen', () => {
  it('ist standardmäßig deaktiviert und speichert mcpEnabled: true nach Aktivierung', async () => {
    const backend = installBackend();
    render(<App />);
    await waitFor(() => expect(screen.getByRole('button', { name: /^NAS Zuhause/ })).toBeTruthy());

    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));
    fireEvent.click(screen.getByRole('tab', { name: 'KI-Agenten (MCP)' }));

    const mcpCheckbox = screen.getByRole('checkbox', { name: 'MCP-Server aktivieren' }) as HTMLInputElement;
    expect(mcpCheckbox.checked).toBe(false);

    fireEvent.click(mcpCheckbox);
    expect(mcpCheckbox.checked).toBe(true);

    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));

    await waitFor(() =>
      expect(backend.SaveAppSettings).toHaveBeenCalledWith(
        expect.objectContaining({
          mcpEnabled: true,
        }),
      ),
    );
  });

  it('zeigt MCP-Badges nur wenn mcpEnabled aktiv ist und blendet sie bei stopped aus', async () => {
    const backend = installBackend();
    const handlers: Record<string, (data?: unknown) => void> = {};
    Object.defineProperty(window, 'runtime', {
      configurable: true,
      value: {
        EventsOnMultiple: (event: string, cb: (data?: unknown) => void) => {
          handlers[event] = cb;
          return () => {
            delete handlers[event];
          };
        },
        EventsOn: (event: string, cb: (data?: unknown) => void) => {
          handlers[event] = cb;
          return () => {
            delete handlers[event];
          };
        },
        EventsOff: (event: string) => {
          delete handlers[event];
        },
      },
    });

    // 1) Mit deaktiviertem MCP darf kein Badge erscheinen.
    render(<App />);
    await waitFor(() => expect(screen.getByRole('button', { name: /^NAS Zuhause/ })).toBeTruthy());

    handlers['mcp:session']?.({
      scope: 'mcpSession',
      action: 'connected',
      profileId: 'srv-1',
      connectedProfileIds: ['srv-1'],
      timestamp: '2026-12-31T15:00:00Z',
    });
    expect(screen.queryByText('MCP aktiv')).toBeNull();
    expect(screen.queryByText('MCP')).toBeNull();

    // 2) Nach Aktivierung in den Einstellungen erscheinen Topbar- und Profil-Badge.
    fireEvent.click(screen.getByRole('button', { name: /App-Einstellungen/ }));
    fireEvent.click(screen.getByRole('tab', { name: 'KI-Agenten (MCP)' }));
    fireEvent.click(screen.getByRole('checkbox', { name: 'MCP-Server aktivieren' }));
    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }));
    await waitFor(() => expect(backend.SaveAppSettings).toHaveBeenCalled());

    await waitFor(() => expect(screen.getByText('MCP aktiv')).toBeTruthy());
    expect(screen.getByText('MCP')).toBeTruthy();

    handlers['mcp:session']?.({
      scope: 'mcpSession',
      action: 'stopped',
      timestamp: '2026-12-31T15:00:10Z',
    });

    await waitFor(() => expect(screen.queryByText('MCP aktiv')).toBeNull());
    expect(screen.queryByText('MCP')).toBeNull();
  });
});
