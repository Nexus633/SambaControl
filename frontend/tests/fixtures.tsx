import { vi } from "vitest";
import type {
  AppLogEntry,
  AppSettings,
  ServerProfile,
  ServerSettings,
  SambaLogResult,
} from "../src/models/serverProfile";

export const STORAGE_KEY = "samba-client.server-profiles";

export const readyHostFacts = {
  osName: "Debian GNU/Linux",
  osVersion: "12",
  osFamily: "debian",
  initSystem: "systemd",
  sambaVersion: "4.17.12",
  configPath: "/etc/samba/smb.conf",
  smbdPath: "/usr/sbin/smbd",
  testparmPath: "/usr/bin/testparm",
  binaries: { smbd: "/usr/sbin/smbd", testparm: "/usr/bin/testparm" },
  serviceNames: ["smbd", "nmbd"],
  configValid: true,
  configPrepared: true,
  preflightPassed: true,
  ready: true,
  packageManager: "apt-get",
  missingPackages: [],
  missingCommands: [],
  installCommands: [],
  serviceCommands: [],
  services: [],
  aclStatus: "ok",
  issues: [],
  warnings: [],
};

export const savedProfile = {
  id: "srv-1",
  name: "NAS Zuhause",
  host: "192.168.1.20",
  port: 22,
  username: "samba-admin",
};

export function installBackend() {
  const profiles: ServerProfile[] = [savedProfile];
  let appSettings: AppSettings = {
    language: "",
    showSpecialShares: false,
    updatedAt: new Date(0).toISOString(),
  };
  const backend = {
    ListServerProfiles: vi.fn(async () =>
      profiles.map((profile) => ({ ...profile })),
    ),
    CreateServerProfile: vi.fn(async (profile: ServerProfile) => {
      const saved = {
        ...profile,
        id: profile.id || `srv-${profiles.length + 1}`,
      };
      const index = profiles.findIndex((item) => item.id === saved.id);
      if (index >= 0) profiles[index] = saved;
      else profiles.push(saved);
      return saved;
    }),
    DeleteServerProfile: vi.fn(async (profileID: string) => {
      const index = profiles.findIndex((profile) => profile.id === profileID);
      if (index >= 0) profiles.splice(index, 1);
    }),
    GetServerSettings: vi.fn(
      async (profileID: string): Promise<ServerSettings> => ({
        profileId: profileID,
        logLines: 200,
        backupRetentionDays: 30,
        updatedAt: new Date(0).toISOString(),
      }),
    ),
    GetSambaConfig: vi.fn(async () => "[global]\n   workgroup = WORKGROUP"),
    SaveSambaConfig: vi.fn(async () => undefined),
    ListSambaBackups: vi.fn(async () => []),
    PreviewSambaBackup: vi.fn(),
    RestoreSambaBackup: vi.fn(),
    RestoreSambaBackupSnapshot: vi.fn(),
    DeleteSambaBackups: vi.fn(async () => undefined),
    SaveServerSettings: vi.fn(
      async (
        profileID: string,
        settings: ServerSettings,
      ): Promise<ServerSettings> => ({
        ...settings,
        profileId: profileID,
      }),
    ),
    GetAppSettings: vi.fn(async (): Promise<AppSettings> => ({ ...appSettings })),
    SaveAppSettings: vi.fn(async (settings: AppSettings): Promise<AppSettings> => {
      appSettings = { ...settings, updatedAt: new Date().toISOString() };
      return { ...appSettings };
    }),
    ExportBackup: vi.fn().mockResolvedValue("C:\\Users\\Andre\\Documents\\samba-control-backup.json"),
    ImportBackup: vi.fn().mockResolvedValue("C:\\Users\\Andre\\Documents\\samba-control-backup.json"),
    GetAppVersion: vi.fn().mockResolvedValue("1.0.0"),
    CheckForUpdates: vi.fn().mockResolvedValue({
      currentVersion: "1.0.0",
      latestVersion: "1.0.0",
      updateAvailable: false,
      downloaded: false,
    }),
    DownloadUpdate: vi.fn().mockResolvedValue({
      currentVersion: "1.0.0",
      latestVersion: "1.0.0",
      updateAvailable: false,
      downloaded: false,
    }),
    InstallUpdateAndRestart: vi.fn().mockResolvedValue(undefined),
    GetSambaLogs: vi.fn(async (): Promise<SambaLogResult> => ({
      source: "systemd-journald",
      entries: ["2026-12-25INFO smbd test log"],
      truncated: false,
    })),
    GetSambaLogsFromSource: vi.fn(async (): Promise<SambaLogResult> => ({
      source: "systemd-journald",
      entries: ["2026-12-25INFO smbd test log"],
      truncated: false,
      clientFiles: ["log.192.168.178.10", "log.win11"],
    })),
    GetAppLogs: vi.fn(async (): Promise<AppLogEntry[]> => []),
    ClearAppLogs: vi.fn(async () => undefined),
    RecordAppEvent: vi.fn(async () => undefined),
    RecordAppEventWithParams: vi.fn(async () => undefined),
    ConnectServer: vi.fn(),
    ConnectServerWithSavedPassword: vi.fn(),
    SaveServerPassword: vi.fn().mockResolvedValue(undefined),
    GetServerPassword: vi.fn().mockResolvedValue(""),
    DeleteServerPassword: vi.fn().mockResolvedValue(undefined),
    TrustServerHostKey: vi.fn().mockResolvedValue(undefined),
    ReplaceServerHostKey: vi.fn().mockResolvedValue(undefined),
    DisconnectServer: vi.fn().mockResolvedValue(undefined),
    SetServerSudoPassword: vi.fn().mockResolvedValue(undefined),
    ProbeServer: vi.fn().mockResolvedValue(readyHostFacts),
    PrepareServer: vi.fn().mockResolvedValue(readyHostFacts),
    AllowSambaFirewall: vi.fn().mockResolvedValue({
      ...readyHostFacts,
      firewallBackend: "firewalld",
      firewallStatus: "allowed",
    }),
    RemoveSambaFirewall: vi.fn().mockResolvedValue({
      ...readyHostFacts,
      firewallBackend: "firewalld",
      firewallStatus: "blocked",
      firewallCommand: "firewall-cmd --permanent --add-service=samba && firewall-cmd --reload",
    }),
    ListShares: vi.fn().mockResolvedValue([]),
    ListNetworkDriveLetters: vi.fn().mockResolvedValue([]),
    ListNetworkDriveMappings: vi.fn().mockResolvedValue([]),
    AddNetworkDrive: vi.fn().mockResolvedValue(undefined),
    RemoveNetworkDrive: vi.fn().mockResolvedValue(undefined),
    ForceRemoveNetworkDrive: vi.fn().mockResolvedValue(undefined),
    CleanupServerNetworkSessions: vi.fn().mockResolvedValue(1),
    ListSambaUsers: vi.fn().mockResolvedValue([]),
    CreateSambaUser: vi.fn().mockResolvedValue(undefined),
    ChangeSambaUserPassword: vi.fn().mockResolvedValue(undefined),
    UpdateSambaUserDescription: vi.fn().mockResolvedValue(undefined),
    DeleteSambaUser: vi.fn().mockResolvedValue(undefined),
    ListSambaGroups: vi.fn().mockResolvedValue([]),
    CreateSambaGroup: vi.fn().mockResolvedValue(undefined),
    UpdateSambaGroupDescription: vi.fn().mockResolvedValue(undefined),
    AddSambaGroupMember: vi.fn().mockResolvedValue(undefined),
    RemoveSambaGroupMember: vi.fn().mockResolvedValue(undefined),
    DeleteSambaGroup: vi.fn().mockResolvedValue(undefined),
    ListSambaDirectories: vi.fn().mockResolvedValue([]),
    CreateSambaDirectory: vi.fn().mockResolvedValue(undefined),
    CheckDirectoryAccess: vi.fn().mockResolvedValue([]),
    ApplyShareSELinuxContext: vi.fn().mockResolvedValue(undefined),
    CreateSambaShare: vi.fn().mockResolvedValue(undefined),
    UpdateSambaShare: vi.fn().mockResolvedValue(undefined),
    DeleteSambaShare: vi.fn().mockResolvedValue(undefined),
    SelectPrivateKeyFile: vi.fn().mockResolvedValue(""),
    GetSSHAgentStatus: vi.fn().mockResolvedValue({
      available: false,
      keyCount: 0,
      keys: [],
    }),
    SetHasUnsavedChanges: vi.fn().mockResolvedValue(undefined),
    ConfirmQuit: vi.fn().mockResolvedValue(undefined),
    ConfirmMinimizeToTray: vi.fn().mockResolvedValue(undefined),
    CloseQuickMountWindow: vi.fn().mockResolvedValue(undefined),
    ShowMainWindow: vi.fn().mockResolvedValue(undefined),
    GetQuickMountData: vi.fn().mockResolvedValue({
      profiles: profiles.map((profile) => ({ ...profile })),
      sharesByProfile: {
        "srv-1": [{ name: "media", comment: "Media", guestOK: false }],
      },
      recentMounts: [],
      activeMappings: [],
      freeDrives: ["Z:", "Y:"],
    }),
    LoadQuickMountServerShares: vi.fn().mockResolvedValue({
      connected: true,
      shares: [{ name: "media", comment: "Media", guestOK: false }],
      users: [{ name: "alice", uid: "1001" }],
      groups: [],
    }),
    QuickConnectNetworkDrive: vi.fn().mockResolvedValue(undefined),
    CleanupHostNetworkSessions: vi.fn().mockResolvedValue(1),
    RemoveQuickMountEntry: vi.fn().mockResolvedValue(undefined),
  };
  Object.defineProperty(window, "go", {
    configurable: true,
    value: { main: { App: backend } },
  });
  return backend;
}
