import type { EventDate } from './api'

/** 20 July 1969, July 1969, 44 BC, 66 million BC */
export function formatDate(d: EventDate, lang: string): string {
  const locale = lang === 'en' ? 'en-GB' : lang
  const abs = Math.abs(d.year)
  let year = String(abs)
  if (abs >= 1_000_000) {
    year = new Intl.NumberFormat(locale, { notation: 'compact', compactDisplay: 'long', maximumFractionDigits: 3 }).format(abs)
  } else if (abs >= 10_000) {
    year = new Intl.NumberFormat(locale).format(abs)
  }
  if (d.year < 0) year += lang === 'ru' ? ' до н. э.' : ' BC'
  if (!d.month) return year
  const date = new Date(Date.UTC(2000, d.month - 1, d.day || 1))
  const month = new Intl.DateTimeFormat(locale, {
    timeZone: 'UTC',
    month: 'long',
    day: d.day ? 'numeric' : undefined,
  }).format(date)
  return `${month} ${year}`
}

export function monthNames(lang: string): string[] {
  const f = new Intl.DateTimeFormat(lang, { timeZone: 'UTC', month: 'long' })
  return Array.from({ length: 12 }, (_, i) => f.format(Date.UTC(2000, i, 1)))
}

const bounds = [-1_000_000, -3000, 0, 500, 1500, 1800, 1900, 1950, 2000]

/** The layer of rock a revealed card is coloured by, 0 (deepest) to 9. */
export const stratum = (d: EventDate) => bounds.filter((b) => d.year >= b).length

const pad = (n: number) => String(n).padStart(2, '0')

export function clock(iso: string): string {
  const d = new Date(iso)
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`
}

export const calendar = (iso: string, lang: string) =>
  new Date(iso).toLocaleDateString(lang === 'en' ? 'en-GB' : lang, { day: 'numeric', month: 'long', year: 'numeric' })
