import { expect, type Browser, type BrowserContextOptions, type Page } from '@playwright/test'
import { deflateSync, crc32 } from 'node:zlib'
import { strToU8, zipSync } from 'fflate'

/** A plain picture, big enough to be a real PNG. */
export function png(): Buffer {
  const chunk = (type: string, data: Buffer) => {
    const body = Buffer.concat([Buffer.from(type), data])
    const out = Buffer.alloc(body.length + 8)
    out.writeUInt32BE(data.length, 0)
    body.copy(out, 4)
    out.writeUInt32BE(crc32(body), body.length + 4)
    return out
  }
  const size = 32
  const head = Buffer.from([0, 0, 0, size, 0, 0, 0, size, 8, 2, 0, 0, 0])
  const row = Buffer.concat([Buffer.from([0]), Buffer.alloc(size * 3, 150)])
  const rows = Buffer.concat(Array.from({ length: size }, () => row))
  return Buffer.concat([Buffer.from('\x89PNG\r\n\x1a\n', 'latin1'), chunk('IHDR', head), chunk('IDAT', deflateSync(rows)), chunk('IEND', Buffer.alloc(0))])
}

/**
 * Cards named "Event <year>", so that a test knows the right place. With a Russian title
 * the set has both languages.
 */
export function zipFile(title: string, count: number, russian = '') {
  const cards = Array.from({ length: count }, (_, i) => ({
    text: russian ? { en: `Event ${1000 + i * 10}`, ru: `Событие ${1000 + i * 10}` } : { en: `Event ${1000 + i * 10}` },
    date: { year: 1000 + i * 10 },
    image: 'images/a.png',
  }))
  const set = {
    version: 2,
    languages: russian ? ['en', 'ru'] : ['en'],
    title: russian ? { en: title, ru: russian } : { en: title },
    cards,
  }
  const zip = zipSync({ 'set.json': strToU8(JSON.stringify(set)), 'images/a.png': png() })
  return { name: 'set.zip', mimeType: 'application/zip', buffer: Buffer.from(zip) }
}

export const unique = (s: string) => `${s}${Math.random().toString(36).slice(2, 8)}`

export async function newPage(browser: Browser, options: BrowserContextOptions) {
  return (await browser.newContext(options)).newPage()
}

export async function createRoom(page: Page, o: { name: string; cards: number; set?: string; count?: number; open?: boolean; russian?: string }) {
  await page.goto('/create')
  if (o.set) await page.getByRole('radio', { name: o.set }).check()
  else await page.locator('input[type=file]').setInputFiles(zipFile('Uploaded set', o.count ?? 12, o.russian))
  await page.getByLabel('Maximum players').fill('2')
  await page.getByLabel('Cards per player').fill(String(o.cards))
  if (o.open) await page.getByRole('radio', { name: /^Public/ }).check()
  await page.getByLabel('Your name').fill(o.name)
  await page.getByRole('button', { name: 'Create room' }).click()
  await expect(page).toHaveURL(/\/room\/[A-Z0-9]{6}$/)
  return new URL(page.url()).pathname
}

export async function joinRoom(page: Page, path: string, name: string) {
  await page.goto(path)
  await page.getByLabel('Your name').fill(name)
  await page.getByRole('button', { name: 'Join the game' }).click()
  await page.getByRole('button', { name: "I'm ready" }).click()
}

const year = (s: string) => Number(s.match(/Event (\d+)/)![1])

/** Plays one turn as whoever has it. */
export async function playTurn(pages: Page[], right = true) {
  const mine = (p: Page) => p.getByText('Your turn. Pick a card').isVisible()
  let page: Page | undefined
  await expect(async () => {
    for (const p of pages) if (await mine(p)) page = p
    expect(page).toBeTruthy()
  }).toPass()
  const moves = page!.locator('.log li')
  const before = await moves.count()
  const line = (await page!.locator('.rail .card').allInnerTexts()).map(year)
  const card = page!.locator('.hand .card').first()
  const value = year(await card.innerText())
  let slot = line.filter((y) => y < value).length
  if (!right) slot = slot === 0 ? line.length : 0
  await card.click()
  await page!.locator('.slot').nth(slot).click()
  for (const p of pages) await expect(p.locator('.log li')).toHaveCount(before + 1)
  return page!
}

export async function login(page: Page, username: string, password: string, create = false) {
  await page.goto('/login')
  if (create) await page.getByRole('button', { name: /Create one/ }).click()
  await page.getByLabel('Username').fill(username)
  await page.getByLabel('Password').fill(password)
  await page.locator('form').getByRole('button').click()
  await expect(page.getByRole('heading', { name: 'My sets' })).toBeVisible()
}

export const loginAdmin = (page: Page) => login(page, 'admin', 'e2e-admin-password')

/** Fails when the page can be scrolled sideways, which breaks phones. */
export async function fitsWidth(page: Page) {
  const extra = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
  expect(extra, page.url()).toBeLessThanOrEqual(0)
}

/** Opens the menu on a narrow screen, where it is closed at first. Tells if it did. */
export async function openMenu(page: Page) {
  if (page.viewportSize()!.width >= 1200) return false
  const button = page.getByRole('banner').getByRole('button', { name: /^(Menu|Меню)$/ })
  // A menu that has just been closed is reported as open for a moment.
  await expect(button).toHaveAttribute('aria-expanded', 'false')
  await button.click()
  return true
}

export async function switchToRussian(page: Page) {
  const opened = await openMenu(page)
  await page.getByLabel('Interface language').selectOption('ru')
  if (opened) await page.getByRole('button', { name: 'Закрыть меню' }).click()
}

/** Opens a section of the administration from the menu. */
export async function openAdmin(page: Page, section: string) {
  await openMenu(page)
  const group = page.getByRole('button', { name: 'Administration' })
  if ((await group.getAttribute('aria-expanded')) === 'false') await group.click()
  await page.getByRole('link', { name: section, exact: true }).click()
  await expect(page.getByRole('heading', { name: section, level: 1 })).toBeVisible()
}
