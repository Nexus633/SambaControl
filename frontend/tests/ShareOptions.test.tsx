// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { LanguageProvider } from '../src/i18n';
import { ToastProvider } from '../src/components/Toast';
import ShareDefaultsCard from '../src/components/ShareDefaultsCard';
import ShareEditDialog from '../src/components/ShareEditDialog';
import SharesPanel from '../src/components/SharesPanel';
import { installBackend } from './fixtures';

afterEach(() => {
  cleanup();
  localStorage.clear();
  Object.defineProperty(window, 'go', { configurable: true, value: undefined });
});

describe('Share convenience options', () => {
  it('renders hidden, recycle bin, macOS, and Time Machine badges in SharesPanel', () => {
    installBackend();
    render(
      <LanguageProvider>
        <ToastProvider>
          <SharesPanel
            profileID="srv-1"
            host="192.168.178.10"
            shares={[
              {
                name: 'tm',
                path: '/srv/tm',
                comment: 'Backups',
                readOnly: false,
                validUsers: 'alice',
                special: false,
                available: true,
                hidden: true,
                recycleBin: true,
                recycleDir: '#recycle',
                macOS: true,
                timeMachine: true,
              },
              {
                name: 'macfiles',
                path: '/srv/mac',
                comment: '',
                readOnly: true,
                validUsers: '',
                special: false,
                available: true,
                macOS: true,
                guestOK: true,
              },
            ]}
            loading={false}
            showSpecialShares={false}
            onRefresh={vi.fn()}
            onCreateShare={vi.fn()}
            onEdit={vi.fn()}
            onDelete={vi.fn()}
          />
        </ToastProvider>
      </LanguageProvider>,
    );

    expect(screen.getByText('Versteckt')).toBeTruthy();
    expect(screen.getByText('Papierkorb')).toBeTruthy();
    expect(screen.getByText('Time Machine')).toBeTruthy();
    expect(screen.getByText('macOS')).toBeTruthy();
    expect(screen.getByText('Gastzugriff')).toBeTruthy();
    expect(screen.getByText('Gäste (ohne Anmeldung)')).toBeTruthy();
  });

  it('collapses convenience options without technical directives and allows custom recycle folder name', () => {
    installBackend();
    const onSubmit = vi.fn();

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
          onSubmit={onSubmit}
        />
      </LanguageProvider>,
    );

    // Technical Samba directives must not appear in user-facing UI.
    expect(screen.queryByText(/browseable/i)).toBeNull();
    expect(screen.queryByText(/vfs_recycle/i)).toBeNull();
    expect(screen.queryByText(/vfs_fruit/i)).toBeNull();
    expect(screen.queryByText(/streams_xattr/i)).toBeNull();
    expect(screen.queryByText(/veto files/i)).toBeNull();
    expect(screen.queryByText(/hide dot files/i)).toBeNull();
    expect(screen.queryByText(/guest ok/i)).toBeNull();

    const details = document.querySelector('details.share-options') as HTMLDetailsElement;
    expect(details).toBeTruthy();
    expect(details.open).toBe(false);

    fireEvent.click(screen.getByText('Komfortfunktionen'));

    const hiddenBox = screen.getByLabelText(/Versteckte Freigabe/i) as HTMLInputElement;
    const recycleBox = screen.getByLabelText(/Papierkorb aktivieren/i) as HTMLInputElement;
    const macBox = screen.getByLabelText(/macOS-Optimierung/i) as HTMLInputElement;
    const tmBox = screen.getByLabelText(/Als Time-Machine-Ziel freigeben/i) as HTMLInputElement;
    const dotBox = screen.getByLabelText(/Punktdateien im Explorer anzeigen/i) as HTMLInputElement;
    const junkBox = screen.getByLabelText(/System-Mülldateien blockieren/i) as HTMLInputElement;
    const guestBox = screen.getByLabelText(/Schreibgeschützten Gastzugriff erlauben/i) as HTMLInputElement;
    const readOnlyBox = screen.getByLabelText(/Nur lesen/i) as HTMLInputElement;

    expect(tmBox.disabled).toBe(true);
    expect(guestBox.disabled).toBe(true);
    fireEvent.click(hiddenBox);
    fireEvent.click(recycleBox);
    fireEvent.change(screen.getByLabelText(/Ordnername für Papierkorb/i), { target: { value: '#recycle' } });
    fireEvent.click(screen.getByLabelText(/Temporäre Dateien vom Papierkorb ausschließen/i));
    fireEvent.click(screen.getByLabelText(/Papierkorb-Ordner im Explorer ausblenden/i));
    fireEvent.click(macBox);
    expect(tmBox.disabled).toBe(false);
    fireEvent.click(tmBox);
    expect(tmBox.checked).toBe(true);
    fireEvent.click(dotBox);
    fireEvent.click(junkBox);

    fireEvent.click(readOnlyBox);
    expect(tmBox.disabled).toBe(true);
    expect(tmBox.checked).toBe(false);
    expect(guestBox.disabled).toBe(false);
    fireEvent.click(guestBox);
    expect(screen.getByText(/Solange zusätzlich Benutzer\/Gruppen eingetragen sind/i)).toBeTruthy();

    fireEvent.click(readOnlyBox);
    expect(guestBox.disabled).toBe(true);
    expect(guestBox.checked).toBe(false);
    fireEvent.click(tmBox);

    fireEvent.click(screen.getByRole('button', { name: 'Schicken' }));
    expect(onSubmit).toHaveBeenCalledWith({
      name: 'media',
      path: '/srv/media',
      comment: '',
      readOnly: false,
      validUsers: 'staff',
      options: {
        hidden: true,
        recycleBin: true,
        recycleDir: '#recycle',
        recycleExcludeTemp: true,
        hideRecycleDir: true,
        macOS: true,
        timeMachine: true,
        showDotFiles: true,
        blockJunkFiles: true,
        guestOK: false,
      },
    });
  });

  it('preselects per-server shareDefaults when creating a share and saves defaults in ShareDefaultsCard', async () => {
    const backend = installBackend();
    backend.GetServerSettings.mockResolvedValue({
      profileId: 'srv-1',
      logLines: 200,
      backupRetentionDays: 30,
      shareDefaults: {
        hidden: true,
        recycleBin: true,
        recycleDir: 'Papierkorb',
        recycleExcludeTemp: true,
        hideRecycleDir: false,
        macOS: false,
        timeMachine: false,
        showDotFiles: true,
        blockJunkFiles: true,
      },
      updatedAt: new Date(0).toISOString(),
    });

    const onSubmit = vi.fn();
    const { unmount } = render(
      <LanguageProvider>
        <ShareEditDialog profileID="srv-1" mode="create" onCancel={vi.fn()} onSubmit={onSubmit} />
      </LanguageProvider>,
    );

    expect(await screen.findByText(/Versteckt · Papierkorb \(Papierkorb\) · Punktdateien sichtbar · Mülldateien blockiert/)).toBeTruthy();
    unmount();

    const onSave = vi.fn().mockResolvedValue(true);
    render(
      <LanguageProvider>
        <ShareDefaultsCard
          value={{ hidden: false, recycleBin: true, recycleDir: '.recycle', macOS: false, timeMachine: false }}
          onSave={onSave}
        />
      </LanguageProvider>,
    );

    expect(screen.queryByLabelText(/Gastzugriff/i)).toBeNull();
    fireEvent.change(screen.getByLabelText(/Ordnername für Papierkorb/i), { target: { value: '#recycle' } });
    fireEvent.click(screen.getByLabelText(/Versteckte Freigabe/i));
    fireEvent.click(screen.getByLabelText(/Temporäre Dateien vom Papierkorb ausschließen/i));
    fireEvent.click(screen.getByLabelText(/Punktdateien im Explorer anzeigen/i));
    fireEvent.click(screen.getByLabelText(/System-Mülldateien blockieren/i));
    fireEvent.click(screen.getByRole('button', { name: 'Standards speichern' }));

    await waitFor(() => {
      expect(onSave).toHaveBeenCalledWith({
        hidden: true,
        recycleBin: true,
        recycleDir: '#recycle',
        recycleExcludeTemp: true,
        hideRecycleDir: false,
        macOS: false,
        timeMachine: false,
        showDotFiles: true,
        blockJunkFiles: true,
      });
    });
  });
});
