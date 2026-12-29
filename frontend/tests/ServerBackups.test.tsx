// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { LanguageProvider } from '../src/i18n';
import { ToastProvider } from '../src/components/Toast';
import ServerBackupsPanel from '../src/components/ServerBackupsPanel';
import { computeLineDiff, summarizeDiff } from '../src/lib/lineDiff';
import { installBackend } from './fixtures';

afterEach(() => {
  cleanup();
  localStorage.clear();
  Object.defineProperty(window, 'go', { configurable: true, value: undefined });
});

describe('Samba backup history, grouping, deletion, and pagination', () => {
  it('computes line-by-line diffs cleanly', () => {
    const diff = computeLineDiff('[global]\n\tworkgroup = NEW\n', '[global]\n\tworkgroup = OLD\n\tlog level = 1\n');
    expect(summarizeDiff(diff)).toEqual({ added: 2, removed: 1 });
    expect(diff[0]).toEqual({ kind: 'same', text: '[global]' });
  });

  it('groups snapshot files, previews multi-file diff, restores, and deletes backups', async () => {
    const backend = installBackend();
    const globalBackup = {
      fileName: '00-global.conf.20261229T183520.942166800.bak',
      snapshotId: '20261229T183520.942166800',
      targetName: '00-global.conf',
      targetPath: '/etc/samba/smb.d/00-global.conf',
      kind: 'global',
      timestamp: '2026-12-29T18:35:20Z',
      sizeBytes: 630,
    };
    const manifestBackup = {
      fileName: 'managed-includes.conf.20261229T183520.942166800.bak',
      snapshotId: '20261229T183520.942166800',
      targetName: 'managed-includes.conf',
      targetPath: '/etc/samba/smb.d/managed-includes.conf',
      kind: 'manifest',
      timestamp: '2026-12-29T18:35:20Z',
      sizeBytes: 224,
    };
    const shareBackup = {
      fileName: 'media.conf.20261229T170000.000000001.bak',
      snapshotId: '20261229T170000.000000001',
      targetName: 'media.conf',
      targetPath: '/etc/samba/smb.d/media.conf',
      kind: 'share',
      timestamp: '2026-12-29T17:00:00Z',
      sizeBytes: 256,
    };
    backend.ListSambaBackups.mockResolvedValue([manifestBackup, globalBackup, shareBackup]);
    backend.PreviewSambaBackup
      .mockResolvedValueOnce({
        entry: globalBackup,
        backupContent: '[global]\n\tworkgroup = OLD\n',
        currentContent: '[global]\n\tworkgroup = NEW\n',
        currentExists: true,
      })
      .mockResolvedValueOnce({
        entry: manifestBackup,
        backupContent: 'include = /etc/samba/smb.d/media.conf\n',
        currentContent: 'include = /etc/samba/smb.d/media.conf\ninclude = /etc/samba/smb.d/Test3.conf\n',
        currentExists: true,
      });
    backend.RestoreSambaBackupSnapshot.mockResolvedValue([globalBackup, manifestBackup]);

    const onRestored = vi.fn();
    render(
      <LanguageProvider>
        <ToastProvider>
          <ServerBackupsPanel
            profileID="srv-1"
            retentionDays={30}
            onRetentionChange={vi.fn()}
            onRestored={onRestored}
          />
        </ToastProvider>
      </LanguageProvider>,
    );

    expect(await screen.findByText('Globale Konfiguration')).toBeTruthy();
    expect(screen.getByText('00-global.conf · managed-includes.conf')).toBeTruthy();
    expect(screen.getByText('2 Dateien')).toBeTruthy();
    expect(screen.getByText('Freigabe „media“')).toBeTruthy();
    expect(screen.queryByText(/\.942166800\.bak/)).toBeNull();

    fireEvent.click(screen.getAllByRole('button', { name: 'Vergleichen' })[0]);
    const diffDialog = await screen.findByRole('dialog', { name: /Vergleich: Globale Konfiguration/i });
    expect(within(diffDialog).getByRole('tab', { name: '00-global.conf' })).toBeTruthy();
    expect(within(diffDialog).getByRole('tab', { name: 'managed-includes.conf' })).toBeTruthy();
    expect(within(diffDialog).getByText('workgroup = OLD').closest('.diff-line-add')).toBeTruthy();
    expect(within(diffDialog).getByText('workgroup = NEW').closest('.diff-line-remove')).toBeTruthy();

    fireEvent.click(within(diffDialog).getByRole('tab', { name: 'managed-includes.conf' }));
    expect(within(diffDialog).getByText(/Test3\.conf/).closest('.diff-line-remove')).toBeTruthy();

    fireEvent.click(within(diffDialog).getByRole('button', { name: 'Wiederherstellen' }));
    const confirmRestore = await screen.findByRole('alertdialog', { name: 'Konfigurations-Backup wiederherstellen?' });
    expect(within(confirmRestore).getByText(/Warnung:.*Test3/i)).toBeTruthy();
    fireEvent.click(within(confirmRestore).getByRole('button', { name: 'Wiederherstellen' }));

    await waitFor(() =>
      expect(backend.RestoreSambaBackupSnapshot).toHaveBeenCalledWith('srv-1', [
        globalBackup.fileName,
        manifestBackup.fileName,
      ]),
    );
    await waitFor(() => expect(onRestored).toHaveBeenCalledTimes(2));

    // Delete the share backup with confirmation.
    fireEvent.click(screen.getAllByRole('button', { name: 'Löschen' })[1]);
    const confirmDelete = await screen.findByRole('alertdialog', { name: 'Backup löschen?' });
    fireEvent.click(within(confirmDelete).getByRole('button', { name: 'Löschen' }));
    await waitFor(() => expect(backend.DeleteSambaBackups).toHaveBeenCalledWith('srv-1', [shareBackup.fileName]));
  });

  it('paginates backup snapshots when more than 10 exist', async () => {
    const backend = installBackend();
    const manyBackups = Array.from({ length: 12 }, (_, idx) => {
      const n = String(12 - idx).padStart(2, '0');
      return {
        fileName: `share${n}.conf.20261229T1800${n}.000000001.bak`,
        snapshotId: `20261229T1800${n}.000000001`,
        targetName: `share${n}.conf`,
        targetPath: `/etc/samba/smb.d/share${n}.conf`,
        kind: 'share',
        timestamp: `2026-12-29T18:00:${n}Z`,
        sizeBytes: 100,
      };
    });
    backend.ListSambaBackups.mockResolvedValue(manyBackups);

    render(
      <LanguageProvider>
        <ToastProvider>
          <ServerBackupsPanel profileID="srv-1" retentionDays={30} onRetentionChange={vi.fn()} onRestored={vi.fn()} />
        </ToastProvider>
      </LanguageProvider>,
    );

    expect(await screen.findByText('1–10 von 12')).toBeTruthy();
    expect(screen.getByText('Freigabe „share12“')).toBeTruthy();
    expect(screen.queryByText('Freigabe „share01“')).toBeNull();

    fireEvent.click(screen.getByRole('button', { name: 'Weiter' }));
    expect(screen.getByText('11–12 von 12')).toBeTruthy();
    expect(screen.getByText('Freigabe „share01“')).toBeTruthy();
  });
});
