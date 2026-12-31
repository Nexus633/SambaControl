export type ServerProfile = {
  id: string;
  name: string;
  host: string;
  port: number;
  username: string;
    keyPath?: string;
    useSshAgent?: boolean;
  };

export type ShareDefaults = {
  hidden: boolean;
  recycleBin: boolean;
  recycleDir?: string;
  recycleExcludeTemp?: boolean;
  hideRecycleDir?: boolean;
  macOS: boolean;
  timeMachine: boolean;
  showDotFiles?: boolean;
  blockJunkFiles?: boolean;
};

export type ServerSettings = {
  profileId: string;
  logLines: number;
  backupRetentionDays: number;
  shareDefaults?: ShareDefaults;
  updatedAt: string;
};

export type StorageUnitSystem = 'binary' | 'decimal' | 'windows';
export type StorageUnitScale = 'auto' | 'k' | 'm' | 'g' | 't';
export type ThemePreference = 'system' | 'light' | 'dark';

export type AppSettings = {
  language: '' | 'de' | 'en';
  theme?: ThemePreference;
  showSpecialShares: boolean;
  autoCheckUpdates?: boolean;
  storageUnitSystem?: StorageUnitSystem;
  storageUnitScale?: StorageUnitScale;
  startWithWindows?: boolean;
  minimizeToTrayOnClose?: boolean;
  mcpEnabled?: boolean;
  updatedAt?: string;
};

export type AppLogEntry = {
  timestamp: string;
  level: string;
  message: string;
  params?: Record<string, string>;
  detail?: string;
};

export type SambaLogSource = 'auto' | 'journald' | 'smbd' | 'client';

export type SambaLogResult = {
  source: string;
  sourceKind?: string;
  entries: string[];
  truncated: boolean;
  clientFiles?: string[];
  emptyClientFiles?: string[];
  configuredLogFile?: string;
  warning?: string;
};

export type SSHProfile = Omit<ServerProfile, 'id'>;

export function toSSHProfile(profile: ServerProfile): SSHProfile {
  return { name: profile.name, host: profile.host, port: profile.port, username: profile.username };
}
