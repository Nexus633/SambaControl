// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { useState } from 'react';
import { LanguageProvider } from '../src/i18n';
import { ToastProvider } from '../src/components/Toast';
import ServerLogsCard from '../src/components/ServerLogsCard';
import type { SambaLogResult } from '../src/models/serverProfile';
import { installBackend } from './fixtures';

afterEach(() => {
  cleanup();
  localStorage.clear();
  Object.defineProperty(window, 'go', { configurable: true, value: undefined });
});

function renderLogsCard(initial: SambaLogResult) {
  function Harness() {
    const [logs, setLogs] = useState<SambaLogResult | null>(initial);
    const [lines, setLines] = useState(200);
    return (
      <LanguageProvider>
        <ToastProvider>
          <ServerLogsCard
            profileID="srv-1"
            logs={logs}
            logLines={lines}
            loading={false}
            onLogLinesChange={setLines}
            onLogsChange={setLogs}
            onError={vi.fn()}
          />
        </ToastProvider>
      </LanguageProvider>
    );
  }
  return render(<Harness />);
}

describe('Improved Samba server logs', () => {
  it('switches log sources and selects individual client log files', async () => {
    const backend = installBackend();
    backend.GetSambaLogsFromSource
      .mockResolvedValueOnce({
        source: '/var/log/samba/log.smbd',
        entries: ['smbd started cleanly'],
        truncated: false,
        clientFiles: ['log.192.168.178.10', 'log.win11'],
      })
      .mockResolvedValueOnce({
        source: '/var/log/samba/log.%m (per client)',
        entries: ['==> /var/log/samba/log.win11 <==', 'win11 auth ok'],
        truncated: false,
        clientFiles: ['log.win11', 'log.192.168.178.10'],
        emptyClientFiles: ['log.192.168.178.10'],
      })
      .mockResolvedValueOnce({
        source: '/var/log/samba/log.win11',
        entries: ['win11 specific line'],
        truncated: false,
        clientFiles: ['log.win11', 'log.192.168.178.10'],
        emptyClientFiles: ['log.192.168.178.10'],
      })
      .mockResolvedValueOnce({
        source: 'unavailable',
        entries: [],
        truncated: false,
        clientFiles: ['log.win11', 'log.192.168.178.10'],
        emptyClientFiles: ['log.192.168.178.10'],
        warning: 'client-logs-empty',
      });

    renderLogsCard({
      source: 'systemd-journald',
      entries: ['journald line'],
      truncated: false,
      clientFiles: ['log.win11', 'log.192.168.178.10'],
      emptyClientFiles: ['log.192.168.178.10'],
    });

    const sourceSelect = screen.getByLabelText('Log-Quelle') as HTMLSelectElement;
    fireEvent.change(sourceSelect, { target: { value: 'smbd' } });

    await waitFor(() => expect(backend.GetSambaLogsFromSource).toHaveBeenCalledWith('srv-1', 200, 'smbd', ''));
    expect(await screen.findByText('smbd started cleanly')).toBeTruthy();

    fireEvent.change(sourceSelect, { target: { value: 'client' } });
    await waitFor(() => expect(backend.GetSambaLogsFromSource).toHaveBeenCalledWith('srv-1', 200, 'client', ''));
    expect(await screen.findByText(/win11 auth ok/)).toBeTruthy();

    const clientSelect = screen.getByLabelText('Client-Logdatei') as HTMLSelectElement;
    expect(screen.getByRole('option', { name: 'log.192.168.178.10 (leer)' })).toBeTruthy();
    fireEvent.change(clientSelect, { target: { value: 'log.win11' } });
    await waitFor(() => expect(backend.GetSambaLogsFromSource).toHaveBeenCalledWith('srv-1', 200, 'client', 'log.win11'));
    expect(await screen.findByText('win11 specific line')).toBeTruthy();

    fireEvent.change(clientSelect, { target: { value: 'log.192.168.178.10' } });
    expect(await screen.findByText(/Die ausgewählte Client-Logdatei ist aktuell leer/i)).toBeTruthy();
  });

  it('filters log entries by text and severity and prunes unmatched file headers', () => {
    installBackend();
    renderLogsCard({
      source: '/var/log/samba/log.%m (per client)',
      entries: [
        '==> /var/log/samba/log.192.168.178.10 <==',
        'user alice connected to share media',
        '==> /var/log/samba/log.win11 <==',
        'WARNING: client timeout',
        'NT_STATUS_ACCESS_DENIED opening /srv/secret',
      ],
      truncated: false,
      clientFiles: ['log.192.168.178.10', 'log.win11'],
    });

    const levelSelect = screen.getByLabelText('Schweregrad');
    fireEvent.change(levelSelect, { target: { value: 'errors' } });

    expect(screen.queryByText(/log\.192\.168\.178\.10/)).toBeNull();
    expect(screen.queryByText(/alice connected/)).toBeNull();
    expect(screen.queryByText(/WARNING: client timeout/)).toBeNull();
    expect(screen.getByText(/==> \/var\/log\/samba\/log\.win11 <==/)).toBeTruthy();
    expect(screen.getByText(/NT_STATUS_ACCESS_DENIED/)).toBeTruthy();

    const searchInput = screen.getByLabelText('Filter / Suche');
    fireEvent.change(searchInput, { target: { value: 'nonexistent' } });
    expect(screen.getByText('Keine Log-Einträge passen zum aktuellen Filter.')).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: 'Filter zurücksetzen' }));
    expect(screen.getByText(/alice connected/)).toBeTruthy();
  });
});
