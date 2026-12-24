import { strToU8, zipSync } from 'fflate'
import { afterEach, expect, test, vi } from 'vitest'
import { cardDate, checkDraft, type Draft, type DraftCard, download, emptyCard, emptyDraft, readZip, shrinkImage, writeZip } from './sets'

afterEach(() => vi.unstubAllGlobals())

const card = (c: Partial<DraftCard> = {}): DraftCard => ({ ...emptyCard(), text: 'Event', year: '1969', ...c })
const draft = (...cards: DraftCard[]): Draft => ({ ...emptyDraft('en'), title: 'Space', cards })
const zip = (files: Record<string, string>) =>
  new Blob([zipSync(Object.fromEntries(Object.entries(files).map(([k, v]) => [k, strToU8(v)]))) as Uint8Array<ArrayBuffer>])

test.each([
  ['a year', { year: '1969' }, { year: 1969 }],
  ['a BC year', { year: '44', bc: true }, { year: -44 }],
  ['a month', { month: 7 }, { year: 1969, month: 7 }],
  ['a full date', { month: 7, day: '20' }, { year: 1969, month: 7, day: 20 }],
  ['a leap day', { year: '2000', month: 2, day: '29' }, { year: 2000, month: 2, day: 29 }],
  ['a Julian leap day', { year: '1500', month: 2, day: '29' }, { year: 1500, month: 2, day: 29 }],
  ['no leap day in 1900', { year: '1900', month: 2, day: '29' }, null],
  ['no 31 April', { month: 4, day: '31' }, null],
  ['no day 0', { month: 4, day: '0' }, null],
  ['no day without a month', { day: '20' }, null],
  ['no text as a day', { month: 4, day: 'x' }, null],
  ['no year 0', { year: '0' }, null],
  ['no empty year', { year: '' }, null],
  ['no year after 9999', { year: '10000' }, null],
  ['no year before the universe', { year: '20000000001', bc: true }, null],
])('accepts %s', (_, c, want) => {
  expect(cardDate(card(c))).toEqual(want)
})

test('finds the first problem in a draft', () => {
  expect(checkDraft(draft(card()), 5)).toBeNull()
  expect(checkDraft({ ...draft(card()), title: ' ' }, 5)?.code).toBe('bad_title')
  expect(checkDraft(draft(), 5)?.code).toBe('no_cards')
  expect(checkDraft(draft(card(), card()), 1)?.code).toBe('too_many_cards')
  expect(checkDraft(draft(card(), card({ text: ' ' })), 5)).toMatchObject({ code: 'bad_card_text', card: 2 })
  expect(checkDraft(draft(card({ year: '' })), 5)).toMatchObject({ code: 'bad_card_date', card: 1 })
})

test('a set survives being written and read', async () => {
  const picture = (type: string) => new Blob([new Uint8Array([1, 2, 3])], { type })
  const before = draft(
    card({ text: 'Moon', month: 7, day: '20', image: picture('image/png') }),
    card({ text: 'Caesar', year: '44', bc: true, image: picture('image/jpeg') }),
    card({ text: 'Plain' }),
  )
  const after = await readZip(await writeZip(before))
  const plain = (d: Draft) => ({ ...d, cards: d.cards.map(({ key: _key, image, ...c }) => ({ ...c, type: image?.type })) })
  expect(plain(after)).toEqual(plain(before))
  expect(new Uint8Array(await after.cards[0]!.image!.arrayBuffer())).toEqual(new Uint8Array([1, 2, 3]))
})

test('fills in what a set leaves out', async () => {
  const d = await readZip(zip({ 'set.json': '{"version":1,"cards":[{"image":"images/missing.png"}]}' }))
  expect(d).toMatchObject({ title: '', description: '', language: '' })
  expect(d.cards[0]).toMatchObject({ text: '', year: '', bc: false, month: 0, day: '', image: undefined })
})

test.each([
  ['not_a_zip', new Blob(['hello'])],
  ['missing_set_json', zip({ 'other.txt': '' })],
  ['bad_set_json', zip({ 'set.json': '{' })],
  ['unsupported_version', zip({ 'set.json': '{"version":2}' })],
  ['no_cards', zip({ 'set.json': '{"version":1,"cards":[]}' })],
])('refuses a file: %s', async (code, file) => {
  await expect(readZip(file)).rejects.toMatchObject({ code })
})

test('shrinks large pictures and keeps their shape', async () => {
  const canvas = {
    width: 0,
    height: 0,
    getContext: () => ({ fillRect() {}, drawImage() {} }),
    toBlob: (done: (b: Blob) => void, type: string) => done(new Blob(['small'], { type })),
  }
  vi.stubGlobal('document', { createElement: () => canvas })
  vi.stubGlobal('createImageBitmap', async () => ({ width: 4000, height: 3000, close() {} }))
  expect((await shrinkImage(new Blob())).type).toBe('image/jpeg')
  expect([canvas.width, canvas.height]).toEqual([1000, 750])
})

test('refuses a broken picture', async () => {
  vi.stubGlobal('createImageBitmap', () => Promise.reject(new Error('broken')))
  await expect(shrinkImage(new Blob())).rejects.toMatchObject({ code: 'bad_image' })
})

test('downloads under a name that is safe on every system', () => {
  vi.useFakeTimers()
  const link = { href: '', download: '', click: vi.fn() }
  const revoke = vi.spyOn(URL, 'revokeObjectURL')
  vi.stubGlobal('document', { createElement: () => link })
  download(new Blob(['x']), 'a/b: "c"?.zip')
  expect(link.download).toBe('a_b_ _c_.zip')
  expect(link.click).toHaveBeenCalledOnce()
  vi.runAllTimers()
  expect(revoke).toHaveBeenCalledWith(link.href)
  vi.useRealTimers()
  revoke.mockRestore()
})
