import type { Dispatch, SetStateAction } from "react";
import {
  createServerProfile,
  deleteServerProfile,
  disconnectServer,
} from "../sshApi";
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
  notify: (message: string, tone?: ToastTone) => void;
  clearShareData: (profileID: string) => void;
  addLog: (level: AuditLevel, message: string, detail?: string, params?: Record<string, string>) => void;
};

export function useProfileActions(deps: ProfileActionsDeps) {
  const { t } = useLanguage();
  async function saveServerProfile(profile: ServerProfile): Promise<boolean> {
    try {
      const saved = await createServerProfile(profile);
      deps.setProfiles((current) => [saved, ...current]);
      deps.setSelectedId(saved.id);
      deps.setStorageError("");
      deps.addLog(
        "success",
        "log.profileSavedNamed",
        saved.id,
        { name: saved.name },
      );
      deps.notify(t("app.profileSaved", { name: saved.name }));
      return true;
    } catch (error) {
      const message = formatBackendError(error, t, t("app.profileSaveError"));
      deps.setStorageError(message);
      deps.addLog("error", "log.profileSaveFailed", message);
      deps.notify(t("app.profileSaveError"), "error");
      return false;
    }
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
