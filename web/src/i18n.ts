import i18n from 'i18next'
import { initReactI18next } from 'react-i18next'
import { isLanguage, type Language } from './languages'
import en from './locales/en.json'
import ru from './locales/ru.json'

// To add a language, add it to languages.json and its texts here.
const resources: Record<Language, { translation: object }> = { en: { translation: en }, ru: { translation: ru } }

const stored = localStorage.getItem('erastack:lang')
const browser = navigator.language.toLowerCase().split('-')[0]!
const lang = isLanguage(stored) ? stored : isLanguage(browser) ? browser : 'en'

i18n.on('languageChanged', (l) => (document.documentElement.lang = l))

i18n.use(initReactI18next).init({
  resources,
  lng: lang,
  fallbackLng: 'en',
  interpolation: { escapeValue: false },
})

export function setLanguage(l: string) {
  localStorage.setItem('erastack:lang', l)
  i18n.changeLanguage(l)
}
