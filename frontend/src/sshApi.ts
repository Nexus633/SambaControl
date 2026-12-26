export type SSHProfile = {
  name: string;
  host: string;
  port: number;
  username: string;
};

export type SSHAuth = {
  method: "password" | "private-key";
  password?: string;
  privateKeyPath?: string;
  privateKeyPassphrase?: string;
};

export type SSHConnectResult = {
  connected: boolean;
  requiresTrust: boolean;
  requiresPassphrase?: boolean;
  fingerprint?: string;
  publicKey?: string;
};

export type HostFacts = {
  osName: string;
  osVersion: string;
  osFamily: string;
  initSystem: string;
  sambaVersion: string;
  configPath: string;
  smbdPath: string;
  testparmPath: string;
  binaries: Record<string, string>;
  serviceNames: string[];
  configValid: boolean;
  preflightPassed: boolean;
  ready: boolean;
  packageManager: string;
  missingPackages: string[];
  missingCommands: string[];
  installCommands: string[];
  serviceCommands: string[];
  services: { name: string; active: boolean }[];
  aclStatus: string;
  issues: string[];
  warnings: string[];
};

export type Share = {
  name: string;
  path: string;
  comment: string;
  readOnly: boolean;
  validUsers: string;
  special: boolean;
  available: boolean;
};

export type SambaUser = {
  name: string;
  uid: string;
};

export type Group = {
  name: string;
  gid: string;
  members: string[];
};

export type DirectoryEntry = {
  name: string;
  path: string;
};

export type SambaConnection = {
  username: string;
  remote_machine: string;
  hostname: string;
  connect_time?: string;
};

export type NetworkDriveMapping = {
  drive: string;
  remotePath: string;
  status: string;
};

type RawNetworkDriveMapping = {
  drive?: string;
  remotePath?: string;
  status?: string;
  Drive?: string;
  RemotePath?: string;
  Status?: string;
};

export type DirectoryAccessIssue = {
  principal: string;
  reason: string;
};

import type {
  AppLogEntry,
  ServerProfile,
  ServerSettings,
  SambaLogResult,
} from "./models/serverProfile";

type WailsApp = {
  ListServerProfiles(): Promise<ServerProfile[]>;
  CreateServerProfile(profile: ServerProfile): Promise<ServerProfile>;
  DeleteServerProfile(profileID: string): Promise<void>;
  GetServerSettings(profileID: string): Promise<ServerSettings>;
  SaveServerSettings(
    profileID: string,
    settings: ServerSettings,
  ): Promise<ServerSettings>;
  GetSambaLogs(profileID: string, lines: number): Promise<SambaLogResult>;
  GetSambaConfig(profileID: string): Promise<string>;
  SaveSambaConfig(profileID: string, content: string): Promise<void>;
  GetSambaConnections(profileID: string): Promise<SambaConnection[]>;
  ListNetworkDriveLetters(): Promise<string[]>;
  ListNetworkDriveMappings(): Promise<NetworkDriveMapping[]>;
  AddNetworkDrive(
    profileID: string,
    shareName: string,
    driveLetter: string,
    username: string,
    password: string,
    savePassword: boolean,
  ): Promise<void>;
  RemoveNetworkDrive(drive: string): Promise<void>;
  ForceRemoveNetworkDrive(drive: string): Promise<void>;
  GetAppLogs(limit: number): Promise<AppLogEntry[]>;
  ClearAppLogs(): Promise<void>;
  RecordAppEvent(level: string, message: string, detail: string): Promise<void>;
  ConnectServer(
    profileID: string,
    profile: SSHProfile,
    auth: SSHAuth,
  ): Promise<SSHConnectResult>;
  ConnectServerWithSavedPassword(
    profileID: string,
    profile: SSHProfile,
    auth: SSHAuth,
  ): Promise<SSHConnectResult>;
  SaveServerPassword(profileID: string, password: string): Promise<void>;
  GetServerPassword(profileID: string): Promise<string>;
  DeleteServerPassword(profileID: string): Promise<void>;
  TrustServerHostKey(profile: SSHProfile, publicKey: string): Promise<void>;
  DisconnectServer(profileID: string): Promise<void>;
  ProbeServer(profileID: string): Promise<HostFacts>;
  PrepareServer(profileID: string): Promise<HostFacts>;
  ListShares(profileID: string): Promise<Share[]>;
  ListSambaUsers(profileID: string): Promise<SambaUser[]>;
  CreateSambaUser(
    profileID: string,
    username: string,
    password: string,
  ): Promise<void>;
  ChangeSambaUserPassword(
    profileID: string,
    username: string,
    newPassword: string,
  ): Promise<void>;
  DeleteSambaUser(profileID: string, username: string): Promise<void>;
  ListSambaGroups(profileID: string): Promise<Group[]>;
  CreateSambaGroup(profileID: string, name: string): Promise<void>;
  AddSambaGroupMember(
    profileID: string,
    group: string,
    user: string,
  ): Promise<void>;
  RemoveSambaGroupMember(
    profileID: string,
    group: string,
    user: string,
  ): Promise<void>;
  DeleteSambaGroup(profileID: string, group: string): Promise<void>;
  ListSambaDirectories(
    profileID: string,
    path: string,
  ): Promise<DirectoryEntry[]>;
  CreateSambaDirectory(profileID: string, path: string): Promise<void>;
  CreateSambaShare(
    profileID: string,
    name: string,
    path: string,
    comment: string,
    readOnly: boolean,
    validUsers: string,
  ): Promise<void>;
  UpdateSambaShare(
    profileID: string,
    name: string,
    path: string,
    comment: string,
    readOnly: boolean,
    validUsers: string,
  ): Promise<void>;
  DeleteSambaShare(profileID: string, name: string): Promise<void>;
  CheckDirectoryAccess(
    profileID: string,
    path: string,
    validUsers: string,
  ): Promise<DirectoryAccessIssue[]>;
  SelectPrivateKeyFile(): Promise<string>;
};

type WailsWindow = Window & {
  go?: { main?: { App?: WailsApp } };
};

function getWailsApp(): WailsApp {
  const app = (window as WailsWindow).go?.main?.App;
  if (!app)
    throw new Error(
      "SSH-Verbindungen sind nur in der Desktop-Anwendung verfügbar.",
    );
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

export function disconnectServer(profileID: string) {
  return getWailsApp().DisconnectServer(profileID);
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
) {
  return getWailsApp().CreateSambaUser(profileID, username, password);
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

export function deleteSambaUser(profileID: string, username: string) {
  return getWailsApp().DeleteSambaUser(profileID, username);
}

export function listSambaGroups(profileID: string) {
  return getWailsApp().ListSambaGroups(profileID);
}

export function createSambaGroup(profileID: string, name: string) {
  return getWailsApp().CreateSambaGroup(profileID, name);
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

export function selectPrivateKeyFile() {
  return getWailsApp().SelectPrivateKeyFile();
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

export function recordAppEvent(level: string, message: string, detail: string) {
  const app = (window as WailsWindow).go?.main?.App;
  if (!app || typeof app.RecordAppEvent !== "function")
    return Promise.resolve();
  return app.RecordAppEvent(level, message, detail);
}
