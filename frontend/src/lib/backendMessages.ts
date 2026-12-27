import { EXACT_BACKEND_KEYS, PATTERN_BACKEND_RULES } from './backendMessageRules';

export type TranslateFn = (key: string, vars?: Record<string, string | number>) => string;

const PREFIX_KEY_MAP: Array<[string, string]> = [
  ['Samba-Benutzer konnten nicht gelesen werden', 'backend.sambaUsersReadFailed'],
  ['Samba-Benutzer konnte nicht angelegt werden', 'backend.sambaUserCreateFailed'],
  ['Samba-Passwort konnte nicht geändert werden', 'backend.sambaPasswordChangeFailed'],
  ['Samba-Benutzer konnte nicht gelöscht werden', 'backend.sambaUserDeleteFailed'],
  ['Gruppen konnten nicht gelesen werden', 'backend.groupsReadFailed'],
  ['Mitglieder primärer Gruppen konnten nicht gelesen werden', 'backend.primaryGroupMembersReadFailed'],
  ['Gruppe konnte nicht angelegt werden', 'backend.groupCreateFailed'],
  ['Mitglied konnte nicht hinzugefügt werden', 'backend.groupMemberAddFailed'],
  ['Gruppenzugehörigkeit konnte nicht gelesen werden', 'backend.groupMembershipReadFailed'],
  ['Primärgruppe konnte nicht gelesen werden', 'backend.primaryGroupReadFailed'],
  ['Mitglied konnte nicht entfernt werden', 'backend.groupMemberRemoveFailed'],
  ['Benutzerliste konnte nicht gelesen werden', 'backend.userListReadFailed'],
  ['Gruppe konnte nicht gelöscht werden', 'backend.groupDeleteFailed'],
  ['Unterordner konnten nicht gelesen werden', 'backend.subfoldersReadFailed'],
  ['Ordner konnte nicht angelegt werden', 'backend.folderCreateFailed'],
  ['Samba-Backup konnte nicht erstellt werden', 'backend.sambaBackupCreateFailed'],
  ['Samba-Konfigurationsdatei konnte nicht entfernt werden', 'backend.sambaConfigRemoveFailed'],
  ['Samba-Konfiguration konnte nicht geschrieben werden', 'backend.sambaConfigWriteFailed'],
  ['Samba-Konfigurationsdatei konnte nicht gesichert werden', 'backend.sambaConfigSecureFailed'],
  ['Samba-Konfigurationsdatei konnte nicht übernommen werden', 'backend.sambaConfigApplyFailed'],
  ['Samba-Konfiguration ist ungültig, Änderung wurde zurückgerollt', 'backend.sambaConfigInvalidRollback'],
  ['Reload fehlgeschlagen, Änderung wurde zurückgerollt', 'backend.sambaReloadRollback'],
  ['Änderung wurde nicht wirksam, ursprüngliche Konfiguration wurde wiederhergestellt', 'backend.sambaVerifyRollback'],
  ['SMB-Include-Verzeichnis konnte nicht vorbereitet werden', 'backend.smbIncludeDirFailed'],
  ['Backup-Verzeichnis konnte nicht vorbereitet werden', 'backend.backupDirFailed'],
  ['SMB-Drop-ins konnten nicht gelesen werden', 'backend.smbDropInsReadFailed'],
  ['Samba-Konfigurationsdatei konnte nicht ermittelt werden', 'backend.sambaConfigPathFailed'],
  ['Samba-Konfigurationsdatei konnte nicht gelesen werden', 'backend.sambaConfigReadFailed'],
  ['Alte Samba-Backups konnten nicht bereinigt werden', 'backend.oldBackupsCleanupFailed'],
  ['Alte Samba-Backups konnten nicht nach /etc/samba/backups verschoben werden', 'backend.oldBackupsMigrateFailed'],
  ['SMB-Verbindungen konnten nicht gelesen werden', 'backend.smbConnectionsReadFailed'],
  ['SMB-Verbindungsdaten konnten nicht gelesen werden', 'backend.smbConnectionsParseFailed'],
  ['Laufwerke konnten nicht gelesen werden', 'backend.drivesReadFailed'],
  ['SMB-Sessions konnten nicht gelesen werden', 'backend.smbSessionsReadFailed'],
  ['effektive Konfiguration konnte nicht gelesen werden', 'backend.effectiveConfigReadFailed'],
  ['read Samba share list', 'backend.shareListReadFailed'],
  ['close SSH connection', 'backend.closeSshConnectionFailed'],
  ['parse backup file', 'backend.parseBackupFailed'],
  ['parse GitHub release', 'backend.parseGithubReleaseFailed'],
  ['read private key file', 'backend.readPrivateKeyFailed'],
  ['prepare SSH host-key file', 'backend.prepareKnownHostsFailed'],
  ['read SSH host-key file', 'backend.readKnownHostsFailed'],
  ['update SSH host-key file', 'backend.updateKnownHostsFailed'],
  ['open SSH host-key file', 'backend.openKnownHostsFailed'],
  ['flush SSH host-key file', 'backend.flushKnownHostsFailed'],
];

export function translateBackendText(raw: string, t: TranslateFn): string {
  const trimmed = raw.trim();
  if (!trimmed) return raw;

  const exactKey = EXACT_BACKEND_KEYS[trimmed];
  if (exactKey) {
    return t(exactKey);
  }

  for (const rule of PATTERN_BACKEND_RULES) {
    const match = trimmed.match(rule.pattern);
    if (match) {
      return t(rule.key, rule.params ? rule.params(match) : undefined);
    }
  }

  for (const [prefix, key] of PREFIX_KEY_MAP) {
    if (trimmed === prefix) {
      return t(key, { detail: '' }).replace(/:\s*$/, '');
    }
    if (trimmed.startsWith(`${prefix}: `)) {
      const detail = trimmed.slice(prefix.length + 2).trim();
      return t(key, { detail: translateBackendText(detail, t) });
    }
  }

  return raw;
}

export function formatBackendError(error: unknown, t: TranslateFn, fallback: string): string {
  if (error instanceof Error) {
    return translateBackendText(error.message, t) || fallback;
  }
  if (typeof error === 'string' && error.trim()) {
    return translateBackendText(error, t);
  }
  return fallback;
}
