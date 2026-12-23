import i18n from 'i18next'
import { initReactI18next } from 'react-i18next'
import en from './locales/en.json'
import ru from './locales/ru.json'

const stored = localStorage.getItem('erastack:lang')
const lang = stored ?? (navigator.language.toLowerCase().startsWith('ru') ? 'ru' : 'en')

i18n.on('languageChanged', (l) => (document.documentElement.lang = l))

i18n.use(initReactI18next).init({
  resources: { en: { translation: en }, ru: { translation: ru } },
  lng: lang,
  fallbackLng: 'en',
  interpolation: { escapeValue: false },
})

export function setLanguage(l: string) {
  localStorage.setItem('erastack:lang', l)
  i18n.changeLanguage(l)
}
