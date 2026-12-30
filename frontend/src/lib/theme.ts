export type ThemePreference = 'system' | 'light' | 'dark';

export const THEME_STORAGE_KEY = 'sambacontrol-theme';

export function normalizeTheme(raw?: string): ThemePreference {
  const cleaned = (raw ?? '').trim().toLowerCase();
  if (cleaned === 'light' || cleaned === 'dark' || cleaned === 'system') {
    return cleaned;
  }
  return 'system';
}

export function getSystemResolvedTheme(): 'light' | 'dark' {
  if (typeof window !== 'undefined' && typeof window.matchMedia === 'function') {
    return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
  }
  return 'light';
}

export function applyTheme(theme: ThemePreference): void {
  if (typeof document === 'undefined') return;
  const normalized = normalizeTheme(theme);
  const metaContent = normalized === 'system' ? 'light dark' : normalized;

  let meta = document.querySelector<HTMLMetaElement>('meta[name="color-scheme"]');
  if (!meta && document.head) {
    meta = document.createElement('meta');
    meta.name = 'color-scheme';
    document.head.appendChild(meta);
  }
  if (meta) {
    meta.content = metaContent;
  }

  document.documentElement.dataset.theme = normalized;

  try {
    if (normalized === 'system') {
      localStorage.removeItem(THEME_STORAGE_KEY);
    } else {
      localStorage.setItem(THEME_STORAGE_KEY, normalized);
    }
  } catch {
    // Ignore storage restrictions
  }
}

export function subscribeSystemTheme(callback: (resolved: 'light' | 'dark') => void): () => void {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') {
    return () => undefined;
  }
  const media = window.matchMedia('(prefers-color-scheme: dark)');
  const onChange = (event: MediaQueryListEvent) => {
    callback(event.matches ? 'dark' : 'light');
  };
  if (typeof media.addEventListener === 'function') {
    media.addEventListener('change', onChange);
    return () => media.removeEventListener('change', onChange);
  }
  return () => undefined;
}
