export type ServerProfile = {
  id: string;
  name: string;
  host: string;
  port: number;
  username: string;
  keyPath?: string;
};

export type Preset = {
  id: string;
  name: string;
  description: string;
  logLines?: number;
};

export type ServerSettings = {
  profileId: string;
  logLines: number;
  presets: Preset[];
  updatedAt: string;
};

export type AppLogEntry = {
  timestamp: string;
  level: string;
  message: string;
  detail?: string;
};

export type SambaLogResult = {
  source: string;
  entries: string[];
  truncated: boolean;
  warning?: string;
};

export type SSHProfile = Omit<ServerProfile, 'id'>;

export const SERVER_PROFILES_STORAGE_KEY = 'samba-client.server-profiles';

function isServerProfile(value: unknown): value is ServerProfile {
  if (typeof value !== 'object' || value === null) return false;
  const profile = value as Partial<ServerProfile>;
  return typeof profile.id === 'string'
    && typeof profile.name === 'string'
    && profile.name.trim().length > 0
    && typeof profile.host === 'string'
    && profile.host.trim().length > 0
    && typeof profile.port === 'number'
    && Number.isInteger(profile.port)
    && profile.port >= 1
    && profile.port <= 65535
    && typeof profile.username === 'string'
    && profile.username.trim().length > 0;
}

export function loadServerProfiles(): ServerProfile[] {
  try {
    const stored = localStorage.getItem(SERVER_PROFILES_STORAGE_KEY);
    if (!stored) return [];
    const parsed: unknown = JSON.parse(stored);
    return Array.isArray(parsed) ? parsed.filter(isServerProfile) : [];
  } catch {
    return [];
  }
}

export function persistServerProfiles(profiles: ServerProfile[]) {
  localStorage.setItem(SERVER_PROFILES_STORAGE_KEY, JSON.stringify(profiles));
}

export function toSSHProfile(profile: ServerProfile): SSHProfile {
  return { name: profile.name, host: profile.host, port: profile.port, username: profile.username };
}
