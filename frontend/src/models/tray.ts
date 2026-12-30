import type { NetworkDriveMapping, SambaUser, Group } from "./sambaApi";
import type { ServerProfile } from "./serverProfile";

export type QuickMountConnectRequest = {
  profileId: string;
  password?: string;
  passphrase?: string;
  sudoPassword?: string;
};

export type QuickMountSharesResult = {
  connected: boolean;
  shares: CachedShare[];
  users: SambaUser[];
  groups: Group[];
  requiresPassword?: boolean;
  requiresPassphrase?: boolean;
  requiresTrust?: boolean;
  hostKeyChanged?: boolean;
  requiresSudo?: boolean;
};

export type CachedShare = {
  name: string;
  comment?: string;
  guestOK?: boolean;
  validUsers?: string;
  special?: boolean;
};

export type RecentMount = {
  profileId?: string;
  profileName?: string;
  host: string;
  shareName: string;
  driveLetter?: string;
  username?: string;
  guest?: boolean;
  lastUsedAt: string;
};

export type QuickMountRequest = {
  profileId?: string;
  host?: string;
  shareName?: string;
  driveLetter?: string;
  username?: string;
  guest?: boolean;
  compact?: boolean;
};

export type TrayForceDetachRequest = {
  drive: string;
  remotePath?: string;
  compact?: boolean;
};

export type QuickMountData = {
  profiles: ServerProfile[];
  sharesByProfile: Record<string, CachedShare[]>;
  recentMounts: RecentMount[];
  activeMappings: NetworkDriveMapping[];
  freeDrives: string[];
};

export type QuickConnectDriveRequest = {
  profileId?: string;
  host?: string;
  shareName: string;
  driveLetter: string;
  username?: string;
  password?: string;
  savePassword: boolean;
  guest: boolean;
};
