import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import { languages, type Language } from './lang';
import { onMCPDataChanged } from './mcpApi';
import { getAppSettings, recordAppEvent, saveAppSettings } from './sshApi';

export type { Language } from './lang';

type LanguageContextValue = {
  language: Language;
  setLanguage: (language: Language, options?: { persist?: boolean }) => void;
  t: (key: string, vars?: Record<string, string | number>) => string;
};

const LanguageContext = createContext<LanguageContextValue | null>(null);

export function detectSystemLanguage(
  browserLanguages: readonly string[] | undefined = typeof navigator !== 'undefined' ? navigator.languages : undefined,
  browserLanguage: string | undefined = typeof navigator !== 'undefined' ? navigator.language : undefined,
): Language {
  const candidates = browserLanguages && browserLanguages.length > 0
    ? browserLanguages
    : browserLanguage
      ? [browserLanguage]
      : [];
  for (const locale of candidates) {
    const base = locale.trim().split(/[-_]/)[0]?.toLowerCase();
    if (base === 'de') return 'de';
    if (base === 'en') return 'en';
  }
  return 'en';
}

function interpolate(template: string, vars?: Record<string, string | number>) {
  if (!vars) return template;
  return template.replace(/\{(\w+)\}/g, (match, key: string) => (key in vars ? String(vars[key]) : match));
}

export function LanguageProvider({ children }: { children: ReactNode }) {
  const [language, setLanguageState] = useState<Language>(() => detectSystemLanguage());
  const userChangedRef = useRef(false);

  useEffect(() => {
    let active = true;
    void getAppSettings()
      .then((saved) => {
        if (!active || userChangedRef.current) return;
        if (saved.language === 'de' || saved.language === 'en') {
          setLanguageState(saved.language);
        }
      })
      .catch(() => {
        // Keep system language when settings are unavailable outside Wails.
      });
    return () => {
      active = false;
    };
  }, []);

  useEffect(() => {
    return onMCPDataChanged((event) => {
      if (event.scope !== 'appSettings' && event.scope !== 'all') return;
      void getAppSettings()
        .then((saved) => {
          setLanguageState(
            saved.language === 'de' || saved.language === 'en'
              ? saved.language
              : detectSystemLanguage(),
          );
        })
        .catch(() => {
          // Ignore refresh errors outside Wails.
        });
    });
  }, []);

  const setLanguage = useCallback((next: Language, options?: { persist?: boolean }) => {
    userChangedRef.current = true;
    setLanguageState(next);
    if (options?.persist === false) return;
    void getAppSettings()
      .then((current) => saveAppSettings({ ...current, language: next }))
      .catch((error: unknown) => {
        const detail = error instanceof Error ? error.message : String(error);
        void recordAppEvent('error', 'log.appSettingsSaveFailed', detail).catch((logErr: unknown) => {
          console.warn('Failed to log settings save error:', logErr);
        });
      });
  }, []);

  useEffect(() => {
    if (typeof document !== 'undefined') {
      document.documentElement.lang = language;
    }
  }, [language]);

  const t = useCallback((key: string, vars?: Record<string, string | number>) => {
    const value = languages[language][key] ?? languages.de[key] ?? key;
    return interpolate(value, vars);
  }, [language]);

  const value = useMemo(() => ({ language, setLanguage, t }), [language, setLanguage, t]);

  return (
    <LanguageContext.Provider value={value}>
      {children}
    </LanguageContext.Provider>
  );
}

export function useLanguage(): LanguageContextValue {
  const context = useContext(LanguageContext);
  if (!context) throw new Error('useLanguage must be used inside LanguageProvider');
  return context;
}
