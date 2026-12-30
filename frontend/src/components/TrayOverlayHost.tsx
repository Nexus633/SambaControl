import { useState, type ReactNode } from 'react';
import { useLanguage } from '../i18n';
import { sendNativeNotification } from '../lib/notifications';
import { forceRemoveNetworkDrive } from '../sshApi';
import { useTrayBridge } from '../hooks/useTrayBridge';
import ConfirmDialog from './ConfirmDialog';
import QuickMountDialog from './QuickMountDialog';
import { useOptionalToast } from './Toast';

type Props = {
  children: ReactNode;
};

export default function TrayOverlayHost({ children }: Props) {
  const { t } = useLanguage();
  const toast = useOptionalToast();
  const {
    quickMountRequest,
    forceDetachRequest,
    compactActive,
    closeQuickMount,
    closeForceDetach,
  } = useTrayBridge();
  const [forceBusy, setForceBusy] = useState(false);
  const [forceError, setForceError] = useState('');

  async function confirmForceDetach() {
    if (!forceDetachRequest || forceBusy) return;
    setForceBusy(true);
    setForceError('');
    try {
      await forceRemoveNetworkDrive(forceDetachRequest.drive);
      toast?.notify(
        t('app.networkDriveDetached', {
          drive: forceDetachRequest.drive,
          share: forceDetachRequest.remotePath || forceDetachRequest.drive,
        }),
      );
      sendNativeNotification({
        id: 'network-drive-detached',
        title: t('app.networkDriveDetachedTitle'),
        body: t('app.networkDriveDetachedBody', {
          drive: forceDetachRequest.drive,
          share: forceDetachRequest.remotePath || forceDetachRequest.drive,
        }),
      });
      closeForceDetach();
    } catch {
      setForceError(
        t('app.shareForceRemoveFailedMessage', {
          drive: forceDetachRequest.drive,
        }),
      );
    } finally {
      setForceBusy(false);
    }
  }

  return (
    <>
      {!compactActive && children}
      {quickMountRequest && (
        <QuickMountDialog
          key={`${quickMountRequest.profileId ?? ''}|${quickMountRequest.host ?? ''}|${quickMountRequest.shareName ?? ''}|${quickMountRequest.driveLetter ?? ''}`}
          request={quickMountRequest}
          compact={Boolean(quickMountRequest.compact)}
          onClose={closeQuickMount}
        />
      )}
      {forceDetachRequest && (
        <div className={forceDetachRequest.compact ? 'compact-tray-shell' : undefined}>
          <ConfirmDialog
            title={t('app.shareForceDetachTitle')}
            message={t('app.shareForceDetachMessage', {
              drive: forceDetachRequest.drive,
              detail: t('app.shareDetachFailed', {
                drive: forceDetachRequest.drive,
              }),
            })}
            confirmLabel={t('app.shareForceDetach')}
            busy={forceBusy}
            error={forceError}
            sectionLabel={t('app.securityQuestion')}
            onCancel={() => {
              setForceError('');
              closeForceDetach();
            }}
            onConfirm={() => void confirmForceDetach()}
          />
        </div>
      )}
    </>
  );
}
