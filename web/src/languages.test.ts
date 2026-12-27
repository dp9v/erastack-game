import { expect, test } from 'vitest'
import { languageNames, legacyLanguage, pickLanguage } from './languages'

test.each([
  [['en', 'ru'], ['ru'], 'ru'],
  [['ru', 'en'], ['fr', null], 'en'],
  [['ru', 'uk'], ['fr'], 'ru'],
  [['en', 'ru'], [null, 'ru'], 'ru'],
  [['en', 'ru'], ['ru', 'en'], 'ru'],
])('from %j, a player who wants %j sees %s', (available, wanted, want) => {
  expect(pickLanguage(available, ...wanted)).toBe(want)
})

test.each([
  ['en', 'en'],
  ['EN-us', 'en'],
  [' Русский ', 'ru'],
  ['Čeština', 'Čeština'],
  ['', 'und'],
])('reads the old label "%s" as %s', (label, want) => {
  expect(legacyLanguage(label)).toBe(want)
})

test('names the languages of a set', () => {
  expect(languageNames(['en', 'ru'])).toBe('English, Русский')
  expect(languageNames(['Čeština'])).toBe('Čeština')
  expect(languageNames(['und'])).toBe('')
})
