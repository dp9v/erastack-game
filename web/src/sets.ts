import { strFromU8, strToU8, unzipSync, zipSync } from 'fflate'
import { ApiError, type EventDate } from './api'

/** A card in the editor. Date parts are text so that half-typed values are kept. */
export interface DraftCard {
  key: string
  text: string
  year: string
  bc: boolean
  month: number
  day: string
  image?: Blob
}

export interface Draft {
  /** The saved set this draft belongs to. */
  setId?: string
  title: string
  description: string
  language: string
  cards: DraftCard[]
}

interface SetJson {
  version: number
  title: string
  description?: string
  language?: string
  cards: { text: string; date: EventDate; image?: string }[]
}

export const emptyCard = (): DraftCard => ({ key: crypto.randomUUID?.() ?? String(Math.random()), text: '', year: '', bc: false, month: 0, day: '' })
export const emptyDraft = (language: string): Draft => ({ title: '', description: '', language, cards: [emptyCard()] })

const types: Record<string, string> = { jpg: 'image/jpeg', jpeg: 'image/jpeg', png: 'image/png', webp: 'image/webp' }

export async function readZip(file: Blob): Promise<Draft> {
  let files: Record<string, Uint8Array<ArrayBuffer>>
  let set: SetJson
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
  if (set.version !== 1) throw new ApiError('unsupported_version')
  if (!Array.isArray(set.cards) || !set.cards.length) throw new ApiError('no_cards')
  return {
    title: String(set.title ?? ''),
    description: String(set.description ?? ''),
    language: String(set.language ?? ''),
    cards: set.cards.map((c) => {
      const image = c.image ? files[c.image] : undefined
      const year = Number(c.date?.year) || 0
      return {
        ...emptyCard(),
        text: String(c.text ?? ''),
        year: year ? String(Math.abs(year)) : '',
        bc: year < 0,
        month: Number(c.date?.month) || 0,
        day: c.date?.day ? String(c.date.day) : '',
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

export function checkDraft(d: Draft, maxCards: number): ApiError | null {
  if (!d.title.trim()) return new ApiError('bad_title')
  if (!d.cards.length) return new ApiError('no_cards')
  if (d.cards.length > maxCards) return new ApiError('too_many_cards')
  for (const [i, c] of d.cards.entries()) {
    if (!c.text.trim()) return new ApiError('bad_card_text', i + 1)
    if (!cardDate(c)) return new ApiError('bad_card_date', i + 1)
  }
  return null
}

export async function writeZip(d: Draft): Promise<Blob> {
  const files: Record<string, [Uint8Array, { level: 0 | 6 }]> = {}
  const set: SetJson = { version: 1, title: d.title.trim(), description: d.description.trim(), language: d.language.trim(), cards: [] }
  for (const [i, c] of d.cards.entries()) {
    const card: SetJson['cards'][number] = { text: c.text.trim(), date: cardDate(c)! }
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

export const loadDraft = () => withStore<Draft | undefined>('readonly', (s) => s.get('current')).catch(() => undefined)
export const storeDraft = (d: Draft) => withStore('readwrite', (s) => s.put(d, 'current'))
