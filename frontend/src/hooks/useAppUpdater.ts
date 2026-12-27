import { useCallback, useEffect, useRef, useState } from 'react';
import { useLanguage } from '../i18n';
import { sendNativeNotification } from '../lib/notifications';
import type { ToastTone } from '../components/Toast';
import {
  checkForUpdates,
  downloadUpdate,
  getAppVersion,
  installUpdateAndRestart,
  recordAppEvent,
  type UpdateStatus,
} from '../sshApi';

type Options = {
  autoCheckUpdates: boolean;
  preferencesLoaded: boolean;
  notify: (message: string, tone?: ToastTone) => void;
};

export type AppUpdaterState = ReturnType<typeof useAppUpdater>;

export function useAppUpdater({ autoCheckUpdates, preferencesLoaded, notify }: Options) {
  const { t } = useLanguage();
  const [appVersion, setAppVersion] = useState('1.0.0');
  const [status, setStatus] = useState<UpdateStatus | null>(null);
  const [checking, setChecking] = useState(false);
  const [downloading, setDownloading] = useState(false);
  const [installing, setInstalling] = useState(false);
  const [error, setError] = useState('');
  const [checkedUpToDate, setCheckedUpToDate] = useState(false);
  const [bannerDismissed, setBannerDismissed] = useState(false);
  const autoCheckedRef = useRef(false);
  const notifiedVersionRef = useRef('');

  useEffect(() => {
    let active = true;
    void Promise.resolve()
      .then(() => getAppVersion())
      .then((version) => {
        if (active && version) setAppVersion(version);
      })
      .catch((err: unknown) => {
        if (!active) return;
        const hasDesktopBackend = Boolean(
          (window as Window & { go?: { main?: { App?: unknown } } }).go?.main?.App,
        );
        if (!hasDesktopBackend) return;
        const detail = err instanceof Error ? err.message : String(err);
        void recordAppEvent('error', 'log.appVersionLoadFailed', detail).catch((logErr: unknown) => {
          console.warn('Failed to log app version error:', logErr);
        });
      });
    return () => {
      active = false;
    };
  }, []);

  const announceReady = useCallback(
    (next: UpdateStatus) => {
      if (!next.downloaded || !next.latestVersion) return;
      if (notifiedVersionRef.current === next.latestVersion) return;
      notifiedVersionRef.current = next.latestVersion;
      setBannerDismissed(false);
      const title = t('app.updateReadyTitle', { version: next.latestVersion });
      notify(title, 'info');
      sendNativeNotification({
        id: `samba-control-update-${next.latestVersion}`,
        title: t('app.updateNotificationTitle'),
        body: t('app.updateReadyMessage'),
      });
    },
    [notify, t],
  );

  const downloadNow = useCallback(async () => {
    setDownloading(true);
    setError('');
    try {
      const next = await downloadUpdate();
      setStatus(next);
      announceReady(next);
    } catch {
      setError(t('app.updateDownloadError'));
    } finally {
      setDownloading(false);
    }
  }, [announceReady, t]);

  const runCheck = useCallback(
    async (autoDownload: boolean, silentErrors: boolean) => {
      setChecking(true);
      if (!silentErrors) {
        setError('');
        setCheckedUpToDate(false);
      }
      try {
        const next = await checkForUpdates();
        setStatus(next);
        if (!next.updateAvailable) {
          if (!silentErrors) setCheckedUpToDate(true);
          return;
        }
        if (next.downloaded) {
          announceReady(next);
          return;
        }
        if (autoDownload) {
          setChecking(false);
          await downloadNow();
        }
      } catch {
        if (!silentErrors) setError(t('app.updatesError'));
      } finally {
        setChecking(false);
      }
    },
    [announceReady, downloadNow, t],
  );

  useEffect(() => {
    if (!preferencesLoaded || !autoCheckUpdates || autoCheckedRef.current) return;
    autoCheckedRef.current = true;
    void runCheck(true, true);
  }, [autoCheckUpdates, preferencesLoaded, runCheck]);

  const checkNow = useCallback(() => runCheck(false, false), [runCheck]);

  const installAndRestart = useCallback(async () => {
    setInstalling(true);
    setError('');
    try {
      await installUpdateAndRestart();
    } catch {
      setError(t('app.updateInstallError'));
      setInstalling(false);
    }
  }, [t]);

  const bannerVisible = Boolean(status?.downloaded && status.latestVersion && !bannerDismissed);

  return {
    appVersion,
    status,
    checking,
    downloading,
    installing,
    error,
    checkedUpToDate,
    bannerVisible,
    checkNow,
    downloadNow,
    installAndRestart,
    dismissBanner: () => setBannerDismissed(true),
  };
}
