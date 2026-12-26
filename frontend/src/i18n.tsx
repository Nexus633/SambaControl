import { createContext, useCallback, useContext, useMemo, useState, type ReactNode } from 'react';
import { languages, type Language } from './lang';

export type { Language } from './lang';

type LanguageContextValue = {
  language: Language;
  setLanguage: (language: Language) => void;
  t: (key: string, vars?: Record<string, string | number>) => string;
};

const LanguageContext = createContext<LanguageContextValue | null>(null);

function interpolate(template: string, vars?: Record<string, string | number>) {
  if (!vars) return template;
  return template.replace(/\{(\w+)\}/g, (match, key: string) => (key in vars ? String(vars[key]) : match));
}

export function LanguageProvider({ children }: { children: ReactNode }) {
  const [language, setLanguageState] = useState<Language>(() =>
    localStorage.getItem('samba-control-language') === 'en' ? 'en' : 'de',
  );

  const setLanguage = useCallback((next: Language) => setLanguageState(next), []);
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