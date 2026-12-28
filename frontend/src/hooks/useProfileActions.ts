import type { Dispatch, SetStateAction } from "react";
import {
  createServerProfile,
  deleteServerPassword,
  deleteServerProfile,
  disconnectServer,
  saveServerPassword,
} from "../sshApi";
import type { ProfilePasswordAction } from "../components/ServerProfileDialog";
import type { ServerProfile } from "../models/serverProfile";
import type { AuditLevel } from "../components/AuditLogProvider";
import { formatBackendError } from "../lib/backendMessages";
import type { ToastTone } from "../components/Toast";
import { useLanguage } from "../i18n";

type ProfileActionsDeps = {
  profiles: ServerProfile[];
  setProfiles: Dispatch<SetStateAction<ServerProfile[]>>;
  selectedId: string | null;
  setSelectedId: Dispatch<SetStateAction<string | null>>;
  connectedIDs: string[];
  setConnectedIDs: Dispatch<SetStateAction<string[]>>;
  setStorageError: Dispatch<SetStateAction<string>>;
  setConnectionError: Dispatch<SetStateAction<string>>;
  refreshProfiles: () => Promise<void>;
  refreshCredentials?: () => Promise<void>;
  notify: (message: string, tone?: ToastTone) => void;
  clearShareData: (profileID: string) => void;
  addLog: (level: AuditLevel, message: string, detail?: string, params?: Record<string, string>) => void;
};

export function useProfileActions(deps: ProfileActionsDeps) {
  const { t } = useLanguage();
  async function saveServerProfile(
    profile: ServerProfile,
    passwordAction: ProfilePasswordAction = { kind: "keep" },
  ): Promise<boolean> {
    const isEdit = deps.profiles.some((candidate) => candidate.id === profile.id);
    let saved: ServerProfile;
    try {
      saved = await createServerProfile(profile);
    } catch (error) {
      const message = formatBackendError(error, t, t("app.profileSaveError"));
      deps.setStorageError(message);
      deps.addLog("error", "log.profileSaveFailed", message);
      deps.notify(t("app.profileSaveError"), "error");
      return false;
    }

    deps.setProfiles((current) =>
      isEdit
        ? current.map((item) => (item.id === saved.id ? saved : item))
        : [saved, ...current],
    );
    deps.setSelectedId(saved.id);

    try {
      if (passwordAction.kind === "set" && passwordAction.password) {
        await saveServerPassword(saved.id, passwordAction.password);
      } else if (passwordAction.kind === "delete") {
        await deleteServerPassword(saved.id);
      }
      await deps.refreshCredentials?.();
    } catch (error) {
      await deps.refreshCredentials?.();
      const message = formatBackendError(error, t, t("app.profileSaveError"));
      deps.setStorageError(message);
      deps.addLog("error", "log.profileSaveFailed", message);
      deps.notify(message, "error");
      return false;
    }

    deps.setStorageError("");
    deps.addLog(
      "success",
      isEdit ? "log.profileUpdatedNamed" : "log.profileSavedNamed",
      saved.id,
      { name: saved.name },
    );
    deps.notify(
      t(isEdit ? "app.profileUpdated" : "app.profileSaved", { name: saved.name }),
    );
    return true;
  }

  async function removeServer(profile: ServerProfile) {
    if (deps.connectedIDs.includes(profile.id)) {
      try {
        await disconnectServer(profile.id);
      } catch {
        // A removed profile must not remain marked as connected in this UI.
      }
      deps.setConnectedIDs((current) =>
        current.filter((id) => id !== profile.id),
      );
    }
    try {
      await deleteServerProfile(profile.id);
      await deps.refreshProfiles();
      deps.setStorageError("");
      deps.clearShareData(profile.id);
      deps.addLog(
        "success",
        "log.profileRemoved",
        profile.id,
        { name: profile.name },
      );
      deps.notify(t("app.profileRemoved", { name: profile.name }));
    } catch (error) {
      const message = formatBackendError(error, t, t("app.profilesDeleteError"));
      deps.setStorageError(message);
      deps.addLog("error", "log.profileDeleteFailed", message);
      deps.notify(t("app.profilesDeleteError"), "error");
    }
  }

  async function disconnectProfile(profileID: string) {
    const profile = deps.profiles.find(
      (candidate) => candidate.id === profileID,
    );
    const name = profile?.name ?? profileID;
    try {
      await disconnectServer(profileID);
      deps.setConnectionError("");
      deps.addLog("success", "log.disconnectedServerNamed", profileID, { name });
      deps.notify(t("app.disconnectedServer", { name }));
    } catch (error) {
      const message = formatBackendError(error, t, t("app.connectionError"));
      deps.setConnectionError(message);
      deps.addLog("error", "log.connectionError", message);
      deps.notify(t("app.connectionError"), "error");
    } finally {
      deps.setConnectedIDs((current) =>
        current.filter((id) => id !== profileID),
      );
      deps.clearShareData(profileID);
    }
  }

  return { saveServerProfile, removeServer, disconnectProfile };
}
