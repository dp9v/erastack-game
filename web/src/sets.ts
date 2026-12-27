import { strFromU8, strToU8, unzipSync, zipSync } from 'fflate'
import { ApiError, type EventDate } from './api'
import { isLanguage, legacyLanguage, type Texts } from './languages'

/** A card in the editor. Date parts are text so that half-typed values are kept. */
export interface DraftCard {
  key: string
  text: Texts
  year: string
  bc: boolean
  month: number
  day: string
  image?: Blob
}

export interface Draft {
  /** The saved set this draft belongs to. */
  setId?: string
  /** The main one first. */
  languages: string[]
  title: Texts
  description: Texts
  cards: DraftCard[]
}

interface SetJson {
  version: 2
  languages: string[]
  title: Texts
  description?: Texts
  cards: { text: Texts; date: EventDate; image?: string }[]
}

export const emptyCard = (): DraftCard => ({ key: crypto.randomUUID?.() ?? String(Math.random()), text: {}, year: '', bc: false, month: 0, day: '' })
export const emptyDraft = (language: string): Draft => ({ languages: [language], title: {}, description: {}, cards: [emptyCard()] })

const types: Record<string, string> = { jpg: 'image/jpeg', jpeg: 'image/jpeg', png: 'image/png', webp: 'image/webp' }

export async function readZip(file: Blob): Promise<Draft> {
  let files: Record<string, Uint8Array<ArrayBuffer>>
  let set: any // not checked yet
  try {
    files = unzipSync(new Uint8Array(await file.arrayBuffer())) as typeof files
  } catch {
    throw new ApiError('not_a_zip')
  }
  if (!files['set.json']) throw new ApiError('missing_set_json')
  try {
    set = JSON.parse(strFromU8(files['set.json']))
  } catch {
    throw new ApiError('bad_set_json')
  }
  if (set?.version !== 1 && set?.version !== 2) throw new ApiError('unsupported_version')
  const old = set.version === 1
  const languages: string[] = old ? [legacyLanguage(String(set.language ?? ''))] : set.languages
  if (!Array.isArray(languages) || !languages.length) throw new ApiError('bad_languages')
  const texts = (v: any): Texts => Object.fromEntries(languages.map((l) => [l, String((old ? v : v?.[l]) ?? '')]))
  if (!Array.isArray(set.cards) || !set.cards.length) throw new ApiError('no_cards')
  return {
    languages,
    title: texts(set.title),
    description: texts(set.description),
    cards: set.cards.map((c: any) => {
      const image = c?.image ? files[c.image] : undefined
      const year = Number(c?.date?.year) || 0
      return {
        ...emptyCard(),
        text: texts(c?.text),
        year: year ? String(Math.abs(year)) : '',
        bc: year < 0,
        month: Number(c?.date?.month) || 0,
        day: c?.date?.day ? String(c.date.day) : '',
        image: image && new Blob([image], { type: types[c.image!.split('.').pop()!.toLowerCase()] ?? '' }),
      }
    }),
  }
}

/** The card's date, or null while it is incomplete or impossible. */
export function cardDate(c: DraftCard): EventDate | null {
  if (!/^\d{1,11}$/.test(c.year.trim())) return null
  const abs = Number(c.year)
  const year = c.bc ? -abs : abs
  if (!abs || year > 9999 || year < -20e9) return null
  const date: EventDate = { year }
  if (c.month) date.month = c.month
  const day = c.day.trim()
  if (day) {
    if (!c.month || !/^\d{1,2}$/.test(day)) return null
    const leap = year < 1583 || (year % 4 === 0 && (year % 100 !== 0 || year % 400 === 0))
    const last = [31, leap ? 29 : 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31][c.month - 1]!
    date.day = Number(day)
    if (date.day < 1 || date.day > last) return null
  }
  return date
}

const has = (t: Texts, lang: string) => !!t[lang]?.trim()
const described = (d: Draft) => d.languages.some((l) => has(d.description, l))

/** Whether the draft has anything worth keeping. */
export const isUsed = (d: Draft) => [d.title, ...d.cards.map((c) => c.text)].some((t) => Object.values(t).some((x) => x.trim()))

/** How many texts still have to be written in this language. */
export const missing = (d: Draft, lang: string) =>
  [d.title, ...(described(d) ? [d.description] : []), ...d.cards.map((c) => c.text)].filter((t) => !has(t, lang)).length

/** Changes the languages of the draft and drops the texts of removed ones. */
function relabel(d: Draft, languages: string[], from: (lang: string) => string): Draft {
  const texts = (t: Texts): Texts => Object.fromEntries(languages.map((l) => [l, t[from(l)] ?? '']))
  return { ...d, languages, title: texts(d.title), description: texts(d.description), cards: d.cards.map((c) => ({ ...c, text: texts(c.text) })) }
}

export const addLanguage = (d: Draft, lang: string) => relabel(d, [...d.languages, lang], (l) => l)
export const removeLanguage = (d: Draft, lang: string) => relabel(d, d.languages.filter((l) => l !== lang), (l) => l)
/** Says that the texts of one language are really in another. */
export const renameLanguage = (d: Draft, old: string, lang: string) =>
  relabel(d, d.languages.map((l) => (l === old ? lang : l)), (l) => (l === lang ? old : l))

export function checkDraft(d: Draft, maxCards: number): ApiError | null {
  if (!d.languages.every(isLanguage)) return new ApiError('bad_languages')
  // The language only matters when there are several.
  const lacking = (t: Texts) => {
    const lang = d.languages.find((l) => !has(t, l))
    return lang && { lang: d.languages.length > 1 ? lang : '' }
  }
  const title = lacking(d.title)
  if (title) return new ApiError('bad_title', 0, title.lang)
  const description = described(d) && lacking(d.description)
  if (description) return new ApiError('missing_description', 0, description.lang)
  if (!d.cards.length) return new ApiError('no_cards')
  if (d.cards.length > maxCards) return new ApiError('too_many_cards')
  for (const [i, c] of d.cards.entries()) {
    const text = lacking(c.text)
    if (text) return new ApiError('bad_card_text', i + 1, text.lang)
    if (!cardDate(c)) return new ApiError('bad_card_date', i + 1)
  }
  return null
}

export async function writeZip(d: Draft): Promise<Blob> {
  const files: Record<string, [Uint8Array, { level: 0 | 6 }]> = {}
  const texts = (t: Texts): Texts => Object.fromEntries(d.languages.map((l) => [l, t[l]?.trim() ?? '']))
  const set: SetJson = { version: 2, languages: d.languages, title: texts(d.title), cards: [] }
  if (described(d)) set.description = texts(d.description)
  for (const [i, c] of d.cards.entries()) {
    const card: SetJson['cards'][number] = { text: texts(c.text), date: cardDate(c)! }
    if (c.image) {
      const ext = { 'image/png': 'png', 'image/webp': 'webp' }[c.image.type] ?? 'jpg'
      card.image = `images/${i + 1}.${ext}`
      files[card.image] = [new Uint8Array(await c.image.arrayBuffer()), { level: 0 }]
    }
    set.cards.push(card)
  }
  files['set.json'] = [strToU8(JSON.stringify(set, null, 2)), { level: 6 }]
  return new Blob([zipSync(files) as Uint8Array<ArrayBuffer>], { type: 'application/zip' })
}

export function download(blob: Blob, name: string) {
  const a = document.createElement('a')
  a.href = URL.createObjectURL(blob)
  a.download = name.replace(/[\\/:*?"<>|]+/g, '_')
  a.click()
  setTimeout(() => URL.revokeObjectURL(a.href), 10_000)
}

/** Shrinks a picked photo, so that phone pictures fit the size limit. */
export async function shrinkImage(file: Blob): Promise<Blob> {
  const max = 1000
  try {
    const bmp = await createImageBitmap(file)
    const scale = Math.min(1, max / Math.max(bmp.width, bmp.height))
    const canvas = document.createElement('canvas')
    canvas.width = Math.max(1, Math.round(bmp.width * scale))
    canvas.height = Math.max(1, Math.round(bmp.height * scale))
    const ctx = canvas.getContext('2d')!
    ctx.fillStyle = '#fff' // JPEG has no transparency
    ctx.fillRect(0, 0, canvas.width, canvas.height)
    ctx.drawImage(bmp, 0, 0, canvas.width, canvas.height)
    bmp.close()
    const out = await new Promise<Blob | null>((done) => canvas.toBlob(done, 'image/jpeg', 0.85))
    if (out) return out
  } catch {
    // reported below
  }
  throw new ApiError('bad_image')
}

// The draft lives in IndexedDB, because pictures do not fit in localStorage.

function withStore<T>(mode: IDBTransactionMode, use: (s: IDBObjectStore) => IDBRequest<T>): Promise<T> {
  return new Promise((resolve, reject) => {
    const open = indexedDB.open('erastack', 1)
    open.onupgradeneeded = () => open.result.createObjectStore('drafts')
    open.onerror = () => reject(open.error)
    open.onsuccess = () => {
      const db = open.result
      const tx = db.transaction('drafts', mode)
      const req = use(tx.objectStore('drafts'))
      tx.oncomplete = () => {
        db.close()
        resolve(req.result)
      }
      tx.onerror = tx.onabort = () => {
        db.close()
        reject(tx.error)
      }
    }
  })
}

/** Drafts kept by earlier versions of the editor have one language, and plain texts. */
export function upgradeDraft(d: any): Draft | undefined {
  if (!d || Array.isArray(d.languages)) return d
  const { language, ...rest } = d
  const lang = legacyLanguage(language)
  return {
    ...rest,
    languages: [lang],
    title: { [lang]: d.title },
    description: { [lang]: d.description },
    cards: d.cards.map((c: any) => ({ ...c, text: { [lang]: c.text } })),
  }
}

export const loadDraft = () => withStore<unknown>('readonly', (s) => s.get('current')).then(upgradeDraft).catch(() => undefined)
export const storeDraft = (d: Draft) => withStore('readwrite', (s) => s.put(d, 'current'))
