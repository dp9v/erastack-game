import names from './languages.json'

/** A language of the interface. Card sets can use the same ones. */
export type Language = keyof typeof names

/** One text in several languages, by language code. */
export type Texts = Record<string, string>

export const languages = Object.keys(names) as Language[]

export const isLanguage = (code: string | null): code is Language => languages.some((l) => l === code)

/** The language's own name. */
export const languageName = (code: string) => (isLanguage(code) ? names[code] : code)

export const languageNames = (codes: string[]) => codes.map(languageName).join(', ')

/** The first wanted language that a set has, else English, else the set's main one. */
export const pickLanguage = (available: string[], ...wanted: (string | null)[]): string =>
  [...wanted, 'en'].find((l) => l !== null && available.includes(l)) ?? available[0]!
