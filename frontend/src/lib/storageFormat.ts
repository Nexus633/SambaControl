import type {
  StorageUnitScale,
  StorageUnitSystem,
} from '../models/serverProfile';

export type StorageFormatOptions = {
  system: StorageUnitSystem;
  scale: StorageUnitScale;
};

export const DEFAULT_STORAGE_FORMAT: StorageFormatOptions = {
  system: 'binary',
  scale: 'auto',
};

const BINARY_UNITS = ['B', 'KiB', 'MiB', 'GiB', 'TiB', 'PiB'] as const;
const DECIMAL_UNITS = ['B', 'KB', 'MB', 'GB', 'TB', 'PB'] as const;

const SCALE_INDEX: Record<Exclude<StorageUnitScale, 'auto'>, number> = {
  k: 1,
  m: 2,
  g: 3,
  t: 4,
};

export function normalizeStorageUnitSystem(value?: string): StorageUnitSystem {
  switch ((value ?? '').trim().toLowerCase()) {
    case 'decimal':
      return 'decimal';
    case 'windows':
      return 'windows';
    default:
      return 'binary';
  }
}

export function normalizeStorageUnitScale(value?: string): StorageUnitScale {
  switch ((value ?? '').trim().toLowerCase()) {
    case 'k':
      return 'k';
    case 'm':
      return 'm';
    case 'g':
      return 'g';
    case 't':
      return 't';
    default:
      return 'auto';
  }
}

export function unitLabelForScale(
  system: StorageUnitSystem,
  scale: Exclude<StorageUnitScale, 'auto'>,
): string {
  const units = system === 'binary' ? BINARY_UNITS : DECIMAL_UNITS;
  return units[SCALE_INDEX[scale]];
}

export function formatStorageBytes(
  bytes: number,
  options: StorageFormatOptions = DEFAULT_STORAGE_FORMAT,
  locale = 'de',
): string {
  const safeBytes = Number.isFinite(bytes) && bytes > 0 ? bytes : 0;
  const base = options.system === 'decimal' ? 1000 : 1024;
  const units = options.system === 'binary' ? BINARY_UNITS : DECIMAL_UNITS;

  let unitIndex = 0;
  if (options.scale === 'auto') {
    if (safeBytes > 0) {
      unitIndex = Math.min(
        Math.floor(Math.log(safeBytes) / Math.log(base)),
        units.length - 1,
      );
      if (unitIndex < 0) unitIndex = 0;
    }
  } else {
    unitIndex = SCALE_INDEX[options.scale];
  }

  const value = unitIndex === 0 ? safeBytes : safeBytes / base ** unitIndex;
  let maxDecimals = 0;
  if (unitIndex > 0 && value > 0) {
    if (value < 0.01) {
      maxDecimals = 3;
    } else if (value < 10) {
      maxDecimals = 2;
    } else if (value < 100) {
      maxDecimals = 1;
    }
  }

  const formatter = new Intl.NumberFormat(locale === 'de' ? 'de-DE' : 'en-US', {
    minimumFractionDigits: 0,
    maximumFractionDigits: maxDecimals,
  });
  return `${formatter.format(value)} ${units[unitIndex]}`;
}
