import { expect, test } from 'vitest'
import { applyCards, applyTranslation, cardId, type CardImport, cardsPrompt, eventsOf, formatPrompt, parseImport, reviewPrompt, translated, type TranslationImport, translationPrompt } from './import'
import { type Draft, type DraftCard, emptyCard, emptyDraft, missing } from './sets'

const card = (text: DraftCard['text'], more: Partial<DraftCard> = {}): DraftCard => ({ ...emptyCard(), text, year: '1969', ...more })
const draft = (...cards: DraftCard[]): Draft => ({ ...emptyDraft('en'), title: { en: 'Mine' }, cards })
const json = (cards: unknown[], more: object = {}) => JSON.stringify({ version: 2, languages: ['en'], cards, ...more })
const cards = (text: string) => parseImport(text) as CardImport
const translation = (text: string) => parseImport(text) as TranslationImport
const moon = { text: { en: 'Moon' }, date: { year: 1969, month: 7, day: 20 } }

test.each([
  ['plain JSON', json([moon])],
  ['a code block', 'Here you are:\n```json\n' + json([moon]) + '\n```\nCheck [the dates]!'],
  ['text around it', `Sure! ${json([moon])} Enjoy.`],
  ['only the list', JSON.stringify([moon])],
])('finds the cards in %s', (_, text) => {
  const found = cards(text)
  expect(found.languages).toEqual(['en'])
  expect(found.cards).toMatchObject([{ card: { text: { en: 'Moon' }, year: '1969', month: 7, day: '20' } }])
  expect(found.cards[0]!.problem).toBeUndefined()
})

test.each([
  ['bad_json', 'hello'],
  ['bad_json', '{"cards": [}'],
  ['bad_json', '12'],
  ['no_cards', '{}'],
  ['no_cards', '[]'],
  ['unsupported_version', json([moon], { version: 1 })],
  ['bad_languages', json([moon], { languages: ['xx'] })],
  ['bad_languages', '[{"text":"Moon","date":{"year":1969}}]'],
  ['bad_title', json([moon], { title: { en: 'x'.repeat(101) } })],
  ['bad_description', json([moon], { description: { en: 'x'.repeat(1001) } })],
  ['bad_languages', '{"translation":"xx","cards":[]}'],
  ['bad_title', JSON.stringify({ translation: 'ru', title: 'x'.repeat(101), cards: [] })],
])('explains %s', (code, text) => {
  expect(() => parseImport(text)).toThrow(expect.objectContaining({ code }))
})

test.each([
  ['bad_card_text', { date: { year: 1 } }],
  ['bad_card_text', { text: { en: ' ' }, date: { year: 1 } }],
  ['bad_card_text', { text: { en: { a: 1 } }, date: { year: 1 } }],
  ['bad_card_text', { text: { en: 'x'.repeat(301) }, date: { year: 1 } }],
  ['bad_card_text', null],
  ['bad_card_date', { text: { en: 'A' } }],
  ['bad_card_date', { text: { en: 'A' }, date: { year: 0 } }],
  ['bad_card_date', { text: { en: 'A' }, date: { year: '44 BC' } }],
  ['bad_card_date', { text: { en: 'A' }, date: { year: 1969.5 } }],
  ['bad_card_date', { text: { en: 'A' }, date: { year: 1969, month: 13 } }],
  ['bad_card_date', { text: { en: 'A' }, date: { year: 1969, day: 3 } }],
])('leaves out a card: %s %j', (problem, bad) => {
  const found = cards(json([moon, bad]))
  expect(found.cards.map((c) => c.problem)).toEqual([undefined, problem])
  expect(applyCards(emptyDraft('en'), found, false).cards).toHaveLength(1)
})

test('keeps a card that is not translated yet', () => {
  const found = cards(json([moon, { text: { en: 'Mars', ru: 'x'.repeat(301) }, date: { year: 1 } }], { languages: ['en', 'ru'] }))
  expect(found.cards.map((c) => c.problem)).toEqual([undefined, 'bad_card_text'])
  expect(missing(applyCards(emptyDraft('en'), found, false), 'ru')).toBe(2) // the title too
})

test('a new draft takes over everything', () => {
  const found = cards(json([{ text: { ru: 'Луна' }, date: { year: 1969 } }], { languages: ['ru'], title: { ru: 'Космос' } }))
  const d = applyCards(emptyDraft('en'), found, false)
  expect(d).toMatchObject({ languages: ['ru'], title: { ru: 'Космос' } })
  expect(d.cards.map((c) => c.text)).toEqual([{ ru: 'Луна' }])
})

test('adds to a set without losing its texts, or replaces its cards', () => {
  const image = new Blob(['x'])
  const before = { ...draft(card({ en: 'Old' }, { image }), emptyCard()), setId: 'x' }
  const found = cards(json([{ text: { en: 'New', ru: 'Новое' }, date: { year: 1 } }], { languages: ['en', 'ru'], title: { en: 'Theirs', ru: 'Их' } }))
  const added = applyCards(before, found, false)
  expect(added).toMatchObject({ setId: 'x', languages: ['en', 'ru'], title: { en: 'Mine', ru: 'Их' } })
  expect(added.cards.map((c) => c.text)).toEqual([{ en: 'Old', ru: '' }, { en: 'New', ru: 'Новое' }])
  expect(added.cards[0]!.image).toBe(image)
  expect(missing(added, 'ru')).toBe(1)
  const replaced = applyCards(before, found, true)
  expect(replaced).toMatchObject({ setId: 'x', languages: ['en', 'ru'], title: { en: 'Theirs', ru: 'Их' } })
  expect(replaced.cards.map((c) => c.text.en)).toEqual(['New'])
  const untitled = applyCards(before, cards(json([moon])), true)
  expect(untitled.title).toEqual({ en: 'Mine' })
})

test('the answer to the translation prompt fills in the language', () => {
  const image = new Blob(['x'])
  const d = draft(card({ en: 'Moon' }, { month: 7, image }), card({ en: 'Caesar' }))
  const prompt = translationPrompt(d, 'en', 'ru')
  expect(prompt).toContain('Russian ("ru")')
  // What an AI would answer: the same JSON with other texts, and one card forgotten.
  const answer = JSON.parse(prompt.slice(prompt.indexOf('{\n')))
  expect(answer).toMatchObject({ translation: 'ru', title: 'Mine', cards: [{ text: 'Moon' }, { text: 'Caesar' }] })
  expect(answer).not.toHaveProperty('description')
  answer.title = 'Моё'
  answer.cards = [{ ...answer.cards[0], text: 'Луна' }, { id: 'unknown', text: '?' }, { id: answer.cards[1].id, text: ' ' }, null]
  const found = translation('```\n' + JSON.stringify(answer) + '\n```')
  expect(translated(d, found)).toEqual([d.cards[0]])
  const after = applyTranslation(d, found)
  expect(after).toMatchObject({ languages: ['en', 'ru'], title: { en: 'Mine', ru: 'Моё' } })
  expect(after.cards[0]).toEqual({ ...d.cards[0], text: { en: 'Moon', ru: 'Луна' } })
  expect(missing(after, 'ru')).toBe(1)
  // The next prompt asks only for what is left.
  const next = translationPrompt(after, 'en', 'ru')
  expect(next).toContain(cardId(d.cards[1]!))
  expect(next).not.toContain(cardId(d.cards[0]!))
  expect(next).not.toContain('"title": ')
})

test('the prompt lists the events that the set already has', () => {
  const d = { ...draft(card({ en: ' Moon\nlanding ', ru: 'Луна' }), emptyCard(), card({ en: '', ru: 'Спутник' })), languages: ['en', 'ru'] }
  expect(eventsOf(d)).toEqual(['Moon landing', 'Спутник'])
  expect(cardsPrompt('Space', 5, ['en'], eventsOf(d))).toMatch(/already has[^]*\n- Moon landing\n- Спутник$/)
  expect(cardsPrompt('Space', 5, ['en'], eventsOf(emptyDraft('en')))).not.toContain('already has')
})

test('the prompt for a list of the user has the list and the format', () => {
  const prompt = formatPrompt('\n12.04.1961 Gagarin\nMoon, 1969 \n', ['en', 'ru'])
  expect(prompt).toMatch(/My list:\n\n12\.04\.1961 Gagarin\nMoon, 1969$/)
  const found = cards(prompt.slice(prompt.indexOf('{\n'), prompt.lastIndexOf('}') + 1))
  expect(found.languages).toEqual(['en', 'ru'])
  expect(found.cards.map((c) => c.problem)).toEqual([undefined, undefined])
})

test('the example in the prompt is in the format that can be imported', () => {
  const prompt = cardsPrompt(' Space ', 12, ['ru', 'en'])
  expect(prompt).toContain('a set of 12 cards')
  expect(prompt).toContain('Topic: Space\n')
  expect(prompt).toContain('Russian ("ru"), English ("en")')
  const found = cards(prompt.slice(prompt.indexOf('{\n'), prompt.lastIndexOf('}') + 1))
  expect(found.languages).toEqual(['ru', 'en'])
  expect(found.cards.map((c) => c.problem)).toEqual([undefined, undefined])
})

test('the prompt for a review has the whole set', () => {
  const d = { ...draft(card({ en: 'Moon', ru: 'Луна' }, { month: 7, day: '20' }), card({ en: 'Caesar', ru: 'Цезарь' }, { year: '44', bc: true })), languages: ['ru', 'en'] }
  const prompt = reviewPrompt(d, 'en')
  expect(prompt).toContain('all 2 of them')
  expect(prompt).toContain('Answer in English ("en")')
  expect(prompt).toContain('for the author in Russian ("ru")')
  expect(prompt).toContain('between the languages')
  expect(JSON.parse(prompt.slice(prompt.indexOf('{\n')))).toEqual({
    languages: ['ru', 'en'],
    title: { en: 'Mine' },
    description: {},
    cards: [
      { n: 1, text: { en: 'Moon', ru: 'Луна' }, date: { year: 1969, month: 7, day: 20 } },
      { n: 2, text: { en: 'Caesar', ru: 'Цезарь' }, date: { year: -44 } },
    ],
  })
  expect(reviewPrompt(draft(card({ en: 'Moon' })), 'ru')).not.toContain('between the languages')
})
