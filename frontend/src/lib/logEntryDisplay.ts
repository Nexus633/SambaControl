import type { AppLogEntry } from '../models/serverProfile';

const legacyInUsePromptPattern =
  /\(j\/n\)|\(y\/n\)|dateien geöffnet|suche in den verzeichnissen|soll die verbindung getrennt werden|open files|incomplete directory searches|unfinished searches|continue disconnecting|systemfehler 32|system error 32/i;

export function formatAppLogEntry(
  entry: AppLogEntry,
  t: (key: string, params?: Record<string, string>) => string,
): { message: string; detail?: string } {
  if (
    entry.message === 'log.networkDriveDetachFailed' &&
    entry.detail &&
    legacyInUsePromptPattern.test(entry.detail)
  ) {
    const drive = entry.detail.match(/\b([A-Za-z]:)/);
    return {
      message: drive
        ? t('log.networkDriveDetachInUse', { drive: drive[1].toUpperCase() })
        : t('log.networkDriveDetachInUseGeneric'),
      detail: undefined,
    };
  }
  return {
    message: t(entry.message, entry.params),
    detail: entry.detail || undefined,
  };
}
