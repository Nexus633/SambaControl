import type {
  NetworkDriveMapping,
  RawNetworkDriveMapping,
  SSHAuth,
  SSHProfile,
  WailsApp,
} from "./models/sambaApi";
import type { AppSettings, ServerProfile, ServerSettings } from "./models/serverProfile";

export type {
  DirectoryAccessIssue,
  DirectoryEntry,
  Group,
  HostFacts,
  NetworkDriveMapping,
  SambaConnection,
  SambaUser,
  Share,
  SSHAuth,
  SSHConnectResult,
  SSHProfile,
  UpdateStatus,
} from "./models/sambaApi";

type WailsWindow = Window & {
  go?: { main?: { App?: WailsApp } };
};

function getWailsApp(): WailsApp {
  const app = (window as WailsWindow).go?.main?.App;
  if (!app)
    throw new Error("desktop-app-required");
  return app;
}

export function connectServer(
  profileID: string,
  profile: SSHProfile,
  auth: SSHAuth,
) {
  return getWailsApp().ConnectServer(profileID, profile, auth);
}

export function connectServerWithSavedPassword(
  profileID: string,
  profile: SSHProfile,
  auth: SSHAuth,
) {
  return getWailsApp().ConnectServerWithSavedPassword(profileID, profile, auth);
}

export function saveServerPassword(profileID: string, password: string) {
  return getWailsApp().SaveServerPassword(profileID, password);
}

export function getServerPassword(profileID: string) {
  return getWailsApp().GetServerPassword(profileID);
}

export function deleteServerPassword(profileID: string) {
  return getWailsApp().DeleteServerPassword(profileID);
}

export function trustServerHostKey(profile: SSHProfile, publicKey: string) {
  return getWailsApp().TrustServerHostKey(profile, publicKey);
}

export function replaceServerHostKey(profile: SSHProfile, publicKey: string) {
  return getWailsApp().ReplaceServerHostKey(profile, publicKey);
}

export function disconnectServer(profileID: string) {
  return getWailsApp().DisconnectServer(profileID);
}

export function setServerSudoPassword(profileID: string, password: string) {
  return getWailsApp().SetServerSudoPassword(profileID, password);
}

export function probeServer(profileID: string) {
  return getWailsApp().ProbeServer(profileID);
}

export function listShares(profileID: string) {
  return getWailsApp().ListShares(profileID);
}

export function prepareServer(profileID: string) {
  return getWailsApp().PrepareServer(profileID);
}

export function listSambaUsers(profileID: string) {
  return getWailsApp().ListSambaUsers(profileID);
}

export function createSambaUser(
  profileID: string,
  username: string,
  password: string,
  description = "",
) {
  return getWailsApp().CreateSambaUser(profileID, username, password, description);
}

export function changeSambaUserPassword(
  profileID: string,
  username: string,
  newPassword: string,
) {
  return getWailsApp().ChangeSambaUserPassword(
    profileID,
    username,
    newPassword,
  );
}

export function updateSambaUserDescription(
  profileID: string,
  username: string,
  description: string,
) {
  return getWailsApp().UpdateSambaUserDescription(
    profileID,
    username,
    description,
  );
}

export function deleteSambaUser(profileID: string, username: string) {
  return getWailsApp().DeleteSambaUser(profileID, username);
}

export function listSambaGroups(profileID: string) {
  return getWailsApp().ListSambaGroups(profileID);
}

export function createSambaGroup(profileID: string, name: string, description = "") {
  return getWailsApp().CreateSambaGroup(profileID, name, description);
}

export function updateSambaGroupDescription(
  profileID: string,
  group: string,
  description: string,
) {
  return getWailsApp().UpdateSambaGroupDescription(
    profileID,
    group,
    description,
  );
}

export function addSambaGroupMember(
  profileID: string,
  group: string,
  user: string,
) {
  return getWailsApp().AddSambaGroupMember(profileID, group, user);
}

export function removeSambaGroupMember(
  profileID: string,
  group: string,
  user: string,
) {
  return getWailsApp().RemoveSambaGroupMember(profileID, group, user);
}

export function deleteSambaGroup(profileID: string, group: string) {
  return getWailsApp().DeleteSambaGroup(profileID, group);
}

export function listSambaDirectories(profileID: string, path: string) {
  return getWailsApp().ListSambaDirectories(profileID, path);
}

export function createSambaDirectory(profileID: string, path: string) {
  return getWailsApp().CreateSambaDirectory(profileID, path);
}

export function createSambaShare(
  profileID: string,
  name: string,
  path: string,
  comment: string,
  readOnly: boolean,
  validUsers: string,
) {
  return getWailsApp().CreateSambaShare(
    profileID,
    name,
    path,
    comment,
    readOnly,
    validUsers,
  );
}

export function updateSambaShare(
  profileID: string,
  name: string,
  path: string,
  comment: string,
  readOnly: boolean,
  validUsers: string,
) {
  return getWailsApp().UpdateSambaShare(
    profileID,
    name,
    path,
    comment,
    readOnly,
    validUsers,
  );
}

export function deleteSambaShare(profileID: string, name: string) {
  return getWailsApp().DeleteSambaShare(profileID, name);
}

export function checkDirectoryAccess(
  profileID: string,
  path: string,
  validUsers: string,
) {
  return getWailsApp().CheckDirectoryAccess(profileID, path, validUsers);
}

export function selectPrivateKeyFile(
  dialogTitle: string,
  keyFilterLabel: string,
  allFilesLabel: string,
) {
  return getWailsApp().SelectPrivateKeyFile(
    dialogTitle,
    keyFilterLabel,
    allFilesLabel,
  );
}

export function listServerProfiles() {
  return getWailsApp().ListServerProfiles();
}

export function createServerProfile(profile: ServerProfile) {
  return getWailsApp().CreateServerProfile(profile);
}

export function deleteServerProfile(profileID: string) {
  return getWailsApp().DeleteServerProfile(profileID);
}

export function getServerSettings(profileID: string) {
  return getWailsApp().GetServerSettings(profileID);
}

export function saveServerSettings(
  profileID: string,
  settings: ServerSettings,
) {
  return getWailsApp().SaveServerSettings(profileID, settings);
}

export function getAppSettings(): Promise<AppSettings> {
  const app = (window as WailsWindow).go?.main?.App;
  if (!app || typeof app.GetAppSettings !== "function") {
    return Promise.resolve({ language: "", showSpecialShares: false });
  }
  return app.GetAppSettings();
}

export function saveAppSettings(settings: AppSettings): Promise<AppSettings> {
  const app = (window as WailsWindow).go?.main?.App;
  if (!app || typeof app.SaveAppSettings !== "function") {
    return Promise.resolve(settings);
  }
  return app.SaveAppSettings(settings);
}

export function getSambaLogs(profileID: string, lines: number) {
  return getWailsApp().GetSambaLogs(profileID, lines);
}

export function getSambaConfig(profileID: string) {
  return getWailsApp().GetSambaConfig(profileID);
}

export function saveSambaConfig(profileID: string, content: string) {
  return getWailsApp().SaveSambaConfig(profileID, content);
}

export function getSambaConnections(profileID: string) {
  return getWailsApp().GetSambaConnections(profileID);
}

export function listNetworkDriveLetters() {
  return getWailsApp().ListNetworkDriveLetters();
}

export function addNetworkDrive(
  profileID: string,
  shareName: string,
  driveLetter: string,
  username: string,
  password: string,
  savePassword: boolean,
) {
  return getWailsApp().AddNetworkDrive(
    profileID,
    shareName,
    driveLetter,
    username,
    password,
    savePassword,
  );
}

export function listNetworkDriveMappings(): Promise<NetworkDriveMapping[]> {
  return getWailsApp()
    .ListNetworkDriveMappings()
    .then((mappings) =>
      mappings.map((mapping) => {
        const raw = mapping as RawNetworkDriveMapping;
        return {
          drive: raw.drive ?? raw.Drive ?? "",
          remotePath: raw.remotePath ?? raw.RemotePath ?? "",
          status: raw.status ?? raw.Status ?? "",
        };
      }),
    );
}

export function removeNetworkDrive(drive: string) {
  return getWailsApp().RemoveNetworkDrive(drive);
}

export function forceRemoveNetworkDrive(drive: string) {
  return getWailsApp().ForceRemoveNetworkDrive(drive);
}

export function getAppLogs(limit: number) {
  return getWailsApp().GetAppLogs(limit);
}

export function clearAppLogs() {
  return getWailsApp().ClearAppLogs();
}

export function exportBackupFile(
  version: string,
  dialogTitle: string,
  filterLabel: string,
) {
  return getWailsApp().ExportBackup(version, dialogTitle, filterLabel);
}

export function importBackupFile(dialogTitle: string, filterLabel: string) {
  return getWailsApp().ImportBackup(dialogTitle, filterLabel);
}

export function getAppVersion() {
  return getWailsApp().GetAppVersion();
}

export function checkForUpdates() {
  return getWailsApp().CheckForUpdates();
}

export function downloadUpdate() {
  return getWailsApp().DownloadUpdate();
}

export function installUpdateAndRestart() {
  return getWailsApp().InstallUpdateAndRestart();
}

export function recordAppEvent(level: string, message: string, detail: string) {
  const app = (window as WailsWindow).go?.main?.App;
  if (!app || typeof app.RecordAppEvent !== "function")
    return Promise.resolve();
  return app.RecordAppEvent(level, message, detail);
}

export function recordAppEventWithParams(
  level: string,
  message: string,
  detail: string,
  params?: Record<string, string>,
) {
  const app = (window as WailsWindow).go?.main?.App;
  if (!app) return Promise.resolve();
  if (params && typeof app.RecordAppEventWithParams === "function") {
    return app.RecordAppEventWithParams(level, message, detail, params);
  }
  if (typeof app.RecordAppEvent === "function") {
    return app.RecordAppEvent(level, message, detail);
  }
  return Promise.resolve();
}
