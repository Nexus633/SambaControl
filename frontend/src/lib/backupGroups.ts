import type { SambaBackupEntry, SambaBackupPreview } from '../models/sambaApi';
import { computeLineDiff } from './lineDiff';

export type BackupSnapshotGroup = {
  id: string;
  timestamp: string;
  totalSizeBytes: number;
  entries: SambaBackupEntry[];
  primaryKind: string;
  targetLabel: string;
  kinds: string[];
};

const KIND_PRIORITY: Record<string, number> = {
  global: 0,
  share: 1,
  main: 2,
  manifest: 3,
};

export function groupBackupEntries(entries: SambaBackupEntry[]): BackupSnapshotGroup[] {
  const byId = new Map<string, SambaBackupEntry[]>();
  for (const entry of entries) {
    const id = entry.snapshotId || entry.fileName;
    const bucket = byId.get(id);
    if (bucket) {
      bucket.push(entry);
    } else {
      byId.set(id, [entry]);
    }
  }

  const groups: BackupSnapshotGroup[] = [];
  for (const [id, rawEntries] of byId.entries()) {
    const sorted = [...rawEntries].sort((a, b) => {
      const pa = KIND_PRIORITY[a.kind] ?? 9;
      const pb = KIND_PRIORITY[b.kind] ?? 9;
      if (pa !== pb) return pa - pb;
      return a.targetName.localeCompare(b.targetName);
    });
    const kinds = Array.from(new Set(sorted.map((item) => item.kind)));
    const primaryKind = sorted.find((item) => item.kind !== 'manifest')?.kind ?? sorted[0].kind;
    const targetLabel = sorted.map((item) => item.targetName).join(' + ');
    const totalSizeBytes = sorted.reduce((sum, item) => sum + item.sizeBytes, 0);
    const timestamp = sorted.find((item) => item.timestamp)?.timestamp ?? '';
    groups.push({
      id,
      timestamp,
      totalSizeBytes,
      entries: sorted,
      primaryKind,
      targetLabel,
      kinds,
    });
  }

  groups.sort((a, b) => {
    if (a.timestamp !== b.timestamp) {
      return a.timestamp < b.timestamp ? 1 : -1;
    }
    return a.id < b.id ? 1 : -1;
  });
  return groups;
}

const INCLUDE_SHARE_PATTERN = /^include\s*=\s*.*\/([^/\\]+)\.conf$/i;

export function detectChangedShares(
  entries: SambaBackupEntry[],
  previews?: SambaBackupPreview[],
): string[] {
  const affected = new Set<string>();
  for (const entry of entries) {
    if (entry.kind === 'share') {
      affected.add(entry.targetName.replace(/\.conf$/i, ''));
    }
  }
  if (previews) {
    for (const preview of previews) {
      if (preview.entry.kind !== 'manifest') continue;
      for (const line of computeLineDiff(preview.currentContent, preview.backupContent)) {
        if (line.kind === 'same') continue;
        const match = line.text.trim().match(INCLUDE_SHARE_PATTERN);
        if (match && match[1]) {
          affected.add(match[1]);
        }
      }
    }
  }
  return Array.from(affected).sort((a, b) => a.localeCompare(b));
}
