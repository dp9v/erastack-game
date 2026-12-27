import { expect, test } from 'vitest'
import { languageNames, pickLanguage } from './languages'

test.each([
  [['en', 'ru'], ['ru'], 'ru'],
  [['ru', 'en'], ['fr', null], 'en'],
  [['ru', 'uk'], ['fr'], 'ru'],
  [['en', 'ru'], [null, 'ru'], 'ru'],
  [['en', 'ru'], ['ru', 'en'], 'ru'],
])('from %j, a player who wants %j sees %s', (available, wanted, want) => {
  expect(pickLanguage(available, ...wanted)).toBe(want)
})

test('names the languages of a set', () => {
  expect(languageNames(['en', 'ru'])).toBe('English, Русский')
})
