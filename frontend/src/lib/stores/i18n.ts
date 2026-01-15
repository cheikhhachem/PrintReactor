import { writable, derived } from 'svelte/store';
import type { Language, Translations } from '$lib/i18n/translations';
import { getTranslation } from '$lib/i18n/translations';
import { GetLanguage, SetLanguage } from '$lib/wailsjs/go/main/App';

// Get stored language from backend
async function getStoredLanguage(): Promise<Language> {
  try {
    const lang = await GetLanguage();
    if (lang === 'en' || lang === 'fr') {
      return lang;
    }
  } catch (error) {
    console.error('Failed to get language from backend:', error);
  }
  
  // Fallback to browser language detection
  if (typeof window !== 'undefined') {
    const browserLang = navigator.language.toLowerCase();
    if (browserLang.startsWith('fr')) {
      return 'fr';
    }
  }
  return 'en';
}

// Create the language store
function createLanguageStore() {
  const { subscribe, set } = writable<Language>('en');

  // Initialize from backend
  getStoredLanguage().then(lang => set(lang));

  return {
    subscribe,
    setLanguage: async (lang: Language) => {
      try {
        await SetLanguage(lang);
        set(lang);
      } catch (error) {
        console.error('Failed to set language:', error);
        throw error;
      }
    },
  };
}

export const currentLanguage = createLanguageStore();

// Derived store for translations
export const t = derived<typeof currentLanguage, Translations>(
  currentLanguage,
  ($currentLanguage) => getTranslation($currentLanguage)
);
