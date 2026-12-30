import type {
  AppLogEntry,
  AppSettings,
  ServerProfile,
  ServerSettings,
  SambaLogResult,
} from "./serverProfile";
import type {
  QuickConnectDriveRequest,
  QuickMountConnectRequest,
  QuickMountData,
  QuickMountSharesResult,
} from "./tray";

import type { SSHAgentStatus } from "../sshAgentApi";

export type SSHProfile = {
  name: string;
  host: string;
  port: number;
  username: string;
};

export type SSHAuth = {
  method: "password" | "private-key" | "ssh-agent";
  password?: string;
  privateKeyPath?: string;
  privateKeyPassphrase?: string;
};

export type SSHConnectResult = {
  connected: boolean;
  requiresTrust: boolean;
  hostKeyChanged?: boolean;
  requiresPassphrase?: boolean;
  fingerprint?: string;
  previousFingerprints?: string[];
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
  configPrepared?: boolean;
  preflightPassed: boolean;
  ready: boolean;
  packageManager: string;
  missingPackages: string[];
  missingCommands: string[];
  installCommands: string[];
  serviceCommands: string[];
  services: { name: string; active: boolean }[];
  aclStatus: string;
  selinuxMode?: string;
  firewallBackend?: string;
  firewallStatus?: string;
  firewallCommand?: string;
  privilegeMode?: string;
  issues: string[];
  warnings: string[];
};

export type ShareDiskUsage = {
  totalBytes: number;
  usedBytes: number;
  availableBytes: number;
  usedPercent: number;
  mountPoint?: string;
};

export type ShareOptions = {
  hidden: boolean;
  recycleBin: boolean;
  recycleDir?: string;
  recycleExcludeTemp: boolean;
  hideRecycleDir: boolean;
  macOS: boolean;
  timeMachine: boolean;
  showDotFiles: boolean;
  blockJunkFiles: boolean;
  guestOK: boolean;
};

export type Share = {
  name: string;
  path: string;
  comment: string;
  readOnly: boolean;
  validUsers: string;
  special: boolean;
  available: boolean;
  hidden?: boolean;
  recycleBin?: boolean;
  recycleDir?: string;
  recycleExcludeTemp?: boolean;
  hideRecycleDir?: boolean;
  macOS?: boolean;
  timeMachine?: boolean;
  showDotFiles?: boolean;
  blockJunkFiles?: boolean;
  guestOK?: boolean;
  diskUsage?: ShareDiskUsage;
};

export type SambaUser = {
  name: string;
  uid: string;
  description?: string;
};

export type Group = {
  name: string;
  gid: string;
  members: string[];
  description?: string;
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

export type RawNetworkDriveMapping = {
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

export type SambaBackupKind = "global" | "share" | "main" | "manifest";

export type SambaBackupEntry = {
  fileName: string;
  snapshotId?: string;
  targetName: string;
  targetPath: string;
  kind: SambaBackupKind | string;
  timestamp: string;
  sizeBytes: number;
};

export type SambaBackupPreview = {
  entry: SambaBackupEntry;
  backupContent: string;
  currentContent: string;
  currentExists: boolean;
};

export type UpdateStatus = {
  currentVersion: string;
  latestVersion?: string;
  updateAvailable: boolean;
  downloaded: boolean;
  installerPath?: string;
  releaseUrl?: string;
  releaseNotes?: string;
  assetName?: string;
  assetUrl?: string;
  expectedSha256?: string;
  mockMode?: boolean;
};

export type WailsApp = {
  ListServerProfiles(): Promise<ServerProfile[]>;
  CreateServerProfile(profile: ServerProfile): Promise<ServerProfile>;
  DeleteServerProfile(profileID: string): Promise<void>;
  GetServerSettings(profileID: string): Promise<ServerSettings>;
    GetSSHAgentStatus?: () => Promise<SSHAgentStatus>;
    SaveServerSettings(
      profileID: string,
    settings: ServerSettings,
  ): Promise<ServerSettings>;
  GetAppSettings(): Promise<AppSettings>;
  SaveAppSettings(settings: AppSettings): Promise<AppSettings>;
  ExportBackup(
    version: string,
    dialogTitle: string,
    filterLabel: string,
  ): Promise<string>;
  ImportBackup(dialogTitle: string, filterLabel: string): Promise<string>;
  GetAppVersion(): Promise<string>;
  CheckForUpdates(): Promise<UpdateStatus>;
  DownloadUpdate(): Promise<UpdateStatus>;
  InstallUpdateAndRestart(): Promise<void>;
  GetSambaLogs(profileID: string, lines: number): Promise<SambaLogResult>;
  GetSambaLogsFromSource?(
    profileID: string,
    lines: number,
    source: string,
    clientFile: string,
  ): Promise<SambaLogResult>;
  GetSambaConfig(profileID: string): Promise<string>;
  SaveSambaConfig(profileID: string, content: string): Promise<void>;
  ListSambaBackups?(profileID: string): Promise<SambaBackupEntry[]>;
  PreviewSambaBackup?(
    profileID: string,
    fileName: string,
  ): Promise<SambaBackupPreview>;
  RestoreSambaBackup?(
    profileID: string,
    fileName: string,
  ): Promise<SambaBackupEntry>;
  RestoreSambaBackupSnapshot?(
    profileID: string,
    fileNames: string[],
  ): Promise<SambaBackupEntry[]>;
  DeleteSambaBackups?(profileID: string, fileNames: string[]): Promise<void>;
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
  CleanupServerNetworkSessions(profileID: string): Promise<number>;
  GetAppLogs(limit: number): Promise<AppLogEntry[]>;
  ClearAppLogs(): Promise<void>;
  RecordAppEvent(level: string, message: string, detail: string): Promise<void>;
  RecordAppEventWithParams?: (
    level: string,
    message: string,
    detail: string,
    params: Record<string, string>,
  ) => Promise<void>;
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
  ReplaceServerHostKey(profile: SSHProfile, publicKey: string): Promise<void>;
  DisconnectServer(profileID: string): Promise<void>;
  SetServerSudoPassword(profileID: string, password: string): Promise<void>;
  ProbeServer(profileID: string): Promise<HostFacts>;
  PrepareServer(profileID: string): Promise<HostFacts>;
  AllowSambaFirewall?(profileID: string): Promise<HostFacts>;
  RemoveSambaFirewall?(profileID: string): Promise<HostFacts>;
  ListShares(profileID: string): Promise<Share[]>;
  ListSambaUsers(profileID: string): Promise<SambaUser[]>;
  CreateSambaUser(
    profileID: string,
    username: string,
    password: string,
    description: string,
  ): Promise<void>;
  ChangeSambaUserPassword(
    profileID: string,
    username: string,
    newPassword: string,
  ): Promise<void>;
  UpdateSambaUserDescription(
    profileID: string,
    username: string,
    description: string,
  ): Promise<void>;
  DeleteSambaUser(profileID: string, username: string): Promise<void>;
  ListSambaGroups(profileID: string): Promise<Group[]>;
  CreateSambaGroup(
    profileID: string,
    name: string,
    description: string,
  ): Promise<void>;
  UpdateSambaGroupDescription(
    profileID: string,
    group: string,
    description: string,
  ): Promise<void>;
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
    options: ShareOptions,
  ): Promise<void>;
  UpdateSambaShare(
    profileID: string,
    name: string,
    path: string,
    comment: string,
    readOnly: boolean,
    validUsers: string,
    options: ShareOptions,
  ): Promise<void>;
  DeleteSambaShare(profileID: string, name: string): Promise<void>;
  CheckDirectoryAccess(
    profileID: string,
    path: string,
    validUsers: string,
  ): Promise<DirectoryAccessIssue[]>;
  ApplyShareSELinuxContext?(profileID: string, path: string): Promise<void>;
  SelectPrivateKeyFile(
    dialogTitle: string,
    keyFilterLabel: string,
    allFilesLabel: string,
  ): Promise<string>;
  SetHasUnsavedChanges?(dirty: boolean): Promise<void>;
  ConfirmQuit?(): Promise<void>;
  ConfirmMinimizeToTray?(): Promise<void>;
  CloseQuickMountWindow?(): Promise<void>;
  ShowMainWindow?(): Promise<void>;
  GetQuickMountData?(): Promise<QuickMountData>;
  LoadQuickMountServerShares?(req: QuickMountConnectRequest): Promise<QuickMountSharesResult>;
  QuickConnectNetworkDrive?(req: QuickConnectDriveRequest): Promise<void>;
  CleanupHostNetworkSessions?(host: string): Promise<number>;
  RemoveQuickMountEntry?(host: string, shareName: string): Promise<void>;
};
