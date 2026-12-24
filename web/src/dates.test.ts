import { expect, test } from 'vitest'
import { calendar, clock, formatDate, monthNames, stratum } from './dates'

test.each([
  [{ year: 1969, month: 7, day: 20 }, 'en', '20 July 1969'],
  [{ year: 1969, month: 7 }, 'en', 'July 1969'],
  [{ year: 1969 }, 'en', '1969'],
  [{ year: -44 }, 'en', '44 BC'],
  [{ year: -44 }, 'ru', '44 до н. э.'],
  [{ year: -12_000 }, 'en', '12,000 BC'],
  [{ year: -66_000_000 }, 'en', '66 million BC'],
  [{ year: 1961, month: 4, day: 12 }, 'ru', '12 апреля 1961'],
  [{ year: 2000, month: 2, day: 29 }, 'en', '29 February 2000'],
])('formats %o in %s', (date, lang, want) => {
  expect(formatDate(date, lang)).toBe(want)
})

test('lists months in order', () => {
  const names = monthNames('en')
  expect(names).toHaveLength(12)
  expect([names[0], names[11]]).toEqual(['January', 'December'])
})

test.each([
  [-66_000_000, 0],
  [-1_000_000, 1],
  [-1, 2],
  [1, 3],
  [1999, 8],
  [2000, 9],
])('puts year %i in layer %i', (year, want) => {
  expect(stratum({ year })).toBe(want)
})

test('shows local times', () => {
  // No time zone in the text, so it is read as local time on any machine.
  expect(clock('2026-03-05T07:04:00')).toBe('07:04')
  expect(calendar('2026-03-05T07:04:00', 'en')).toBe('5 March 2026')
})
