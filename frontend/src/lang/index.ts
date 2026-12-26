import de from './de.json';
import en from './en.json';

// Add a language by adding <code>.json and an entry in languageMessages/languageNames.
export type Messages = Record<string, string>;

const languageMessages = {
  de: de as Messages,
  en: en as Messages,
};

export const languages = languageMessages;

export type Language = keyof typeof languageMessages;

export const languageNames: Record<Language, string> = {
  de: 'Deutsch',
  en: 'English',
};