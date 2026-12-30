import { useEffect, useState } from 'react';
import { useLanguage } from '../i18n';
import { languageNames, type Language } from '../lang';
import { getSystemResolvedTheme, subscribeSystemTheme } from '../lib/theme';
import type { ThemePreference } from '../models/serverProfile';

type Props = {
  language: Language;
  theme: ThemePreference;
  onLanguageChange: (language: Language) => void;
  onThemeChange: (theme: ThemePreference) => void;
};

export default function AppearanceSettingsCard({
  language,
  theme,
  onLanguageChange,
  onThemeChange,
}: Props) {
  const { t } = useLanguage();
  const [systemTheme, setSystemTheme] = useState<'light' | 'dark'>(() =>
    getSystemResolvedTheme(),
  );

  useEffect(() => {
    return subscribeSystemTheme(setSystemTheme);
  }, []);

  const currentSystemLabel =
    systemTheme === 'dark' ? t('app.themeDark') : t('app.themeLight');

  return (
    <div className="settings-card">
      <div className="settings-card-heading">
        <div>
          <h2>{t('app.appearanceTitle')}</h2>
          <p>{t('app.appearanceHint')}</p>
        </div>
      </div>
      <div className="settings-stack-fields">
        <label className="settings-field">
          <span>{t('app.language')}</span>
          <select
            value={language}
            onChange={(event) => onLanguageChange(event.target.value as Language)}
          >
            {(Object.entries(languageNames) as [Language, string][]).map(
              ([code, name]) => (
                <option key={code} value={code}>
                  {name}
                </option>
              ),
            )}
          </select>
        </label>
        <label className="settings-field">
          <span>{t('app.theme')}</span>
          <select
            value={theme}
            onChange={(event) =>
              onThemeChange(event.target.value as ThemePreference)
            }
          >
            <option value="system">
              {t('app.themeSystem', { current: currentSystemLabel })}
            </option>
            <option value="light">{t('app.themeLight')}</option>
            <option value="dark">{t('app.themeDark')}</option>
          </select>
        </label>
      </div>
    </div>
  );
}
