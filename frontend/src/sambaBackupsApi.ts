import type {
  SambaBackupEntry,
  SambaBackupPreview,
  WailsApp,
} from "./models/sambaApi";

type WailsWindow = Window & {
  go?: { main?: { App?: WailsApp } };
};

function getApp(): WailsApp {
  const app = (window as WailsWindow).go?.main?.App;
  if (!app) {
    throw new Error("desktop-app-required");
  }
  return app;
}

export function listSambaBackups(profileID: string): Promise<SambaBackupEntry[]> {
  const app = getApp();
  if (typeof app.ListSambaBackups === "function") {
    return app.ListSambaBackups(profileID);
  }
  return Promise.resolve([]);
}

export function previewSambaBackup(
  profileID: string,
  fileName: string,
): Promise<SambaBackupPreview> {
  const app = getApp();
  if (typeof app.PreviewSambaBackup !== "function") {
    throw new Error("desktop-app-required");
  }
  return app.PreviewSambaBackup(profileID, fileName);
}

export async function restoreSambaBackupSnapshot(
  profileID: string,
  fileNames: string[],
): Promise<SambaBackupEntry[]> {
  const app = getApp();
  if (typeof app.RestoreSambaBackupSnapshot === "function") {
    return app.RestoreSambaBackupSnapshot(profileID, fileNames);
  }
  if (typeof app.RestoreSambaBackup === "function" && fileNames.length === 1) {
    return [await app.RestoreSambaBackup(profileID, fileNames[0])];
  }
  throw new Error("desktop-app-required");
}

export function deleteSambaBackups(
  profileID: string,
  fileNames: string[],
): Promise<void> {
  const app = getApp();
  if (typeof app.DeleteSambaBackups !== "function") {
    throw new Error("desktop-app-required");
  }
  return app.DeleteSambaBackups(profileID, fileNames);
}
