import type { NetworkDriveMapping } from "../sshApi";
import { forceRemoveNetworkDrive, removeNetworkDrive } from "../sshApi";
import { useEffect, useState } from "react";
import { useLanguage } from "../i18n";
import { useToast } from "./Toast";
import { sendNativeNotification } from "../lib/notifications";
import ConfirmDialog from "./ConfirmDialog";

type Props = {
  target: NetworkDriveMapping | null;
  getShareName: (mapping: NetworkDriveMapping) => string;
  onClose: () => void;
  onChanged: () => void;
};

type ErrorKind = "in-use" | "failed" | "force-failed" | null;

function networkDriveErrorKind(error: unknown): ErrorKind {
  const message = error instanceof Error ? error.message : String(error);
  if (message.includes("network-drive-force-remove-failed")) {
    return "force-failed";
  }
  if (message.includes("network-drive-detach-in-use")) {
    return "in-use";
  }
  if (message.includes("network-drive-detach-failed")) {
    return "failed";
  }
  return null;
}

export default function NetworkDriveDialogs({
  target,
  getShareName,
  onClose,
  onChanged,
}: Props) {
  const { t } = useLanguage();
  const { notify } = useToast();
  const [forceTarget, setForceTarget] = useState<NetworkDriveMapping | null>(
    null,
  );
  const [forceFailed, setForceFailed] = useState(false);
  const [detaching, setDetaching] = useState(false);
  const [forceDetaching, setForceDetaching] = useState(false);
  const [detachError, setDetachError] = useState("");
  const [forceError, setForceError] = useState("");

  useEffect(() => {
    setForceTarget(null);
    setForceFailed(false);
    setDetachError("");
    setForceError("");
  }, [target]);

  function notifyDetached(mapping: NetworkDriveMapping) {
    notify(
      t("app.networkDriveDetached", {
        drive: mapping.drive,
        share: getShareName(mapping),
      }),
    );
    sendNativeNotification({
      id: "network-drive-detached",
      title: t("app.networkDriveDetachedTitle"),
      body: t("app.networkDriveDetachedBody", {
        drive: mapping.drive,
        share: getShareName(mapping),
      }),
    });
  }

  async function confirmDetach() {
    if (!target) return;
    setDetaching(true);
    setDetachError("");
    try {
      await removeNetworkDrive(target.drive);
      notifyDetached(target);
      await onChanged();
      onClose();
    } catch (error) {
      const kind = networkDriveErrorKind(error);
      setDetachError(
        kind === "in-use" || kind === "failed"
          ? t("app.shareDetachFailed", { drive: target.drive })
          : t("app.shareDetachError"),
      );
      if (kind === "in-use") {
        setForceTarget(target);
      }
    } finally {
      setDetaching(false);
    }
  }

  async function confirmForceDetach() {
    if (!forceTarget) return;
    setForceDetaching(true);
    setForceError("");
    try {
      await forceRemoveNetworkDrive(forceTarget.drive);
      notifyDetached(forceTarget);
      await onChanged();
      onClose();
    } catch {
      setForceError(
        t("app.shareForceRemoveFailedMessage", {
          drive: forceTarget.drive,
        }),
      );
      setForceFailed(true);
      setForceTarget(null);
    } finally {
      setForceDetaching(false);
    }
  }

  return (
    <>
      {forceFailed ? (
        <ConfirmDialog
          title={t("app.shareForceRemoveFailedTitle")}
          message={forceError}
          confirmLabel={t("app.shareForceRemoveFailedClose")}
          busy={false}
          destructive={false}
          showCancel={false}
          sectionLabel={t("app.shareError")}
          onCancel={onClose}
          onConfirm={onClose}
        />
      ) : forceTarget ? (
        <ConfirmDialog
          title={t("app.shareForceDetachTitle")}
          message={`${t("app.shareForceDetachMessage", {
            drive: forceTarget.drive,
            detail: detachError,
          })}`}
          confirmLabel={t("app.shareForceDetach")}
          busy={forceDetaching}
          sectionLabel={t("app.securityQuestion")}
          onCancel={onClose}
          onConfirm={() => void confirmForceDetach()}
        />
      ) : target ? (
        <ConfirmDialog
          title={t("app.shareDetachTitle")}
          message={`${t("app.shareDetachMessage", {
            drive: target.drive,
            share: getShareName(target),
          })} ${t("app.shareDetachHint", { drive: target.drive })}`}
          confirmLabel={t("app.shareDetach")}
          busy={detaching}
          error={detachError}
          sectionLabel={t("app.securityQuestion")}
          onCancel={onClose}
          onConfirm={() => void confirmDetach()}
        />
      ) : null}
    </>
  );
}
