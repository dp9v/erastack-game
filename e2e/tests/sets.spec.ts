import { expect, test } from '@playwright/test'
import { strToU8, zipSync } from 'fflate'
import { createRoom, fitsWidth, login, loginAdmin, newPage, png, unique } from './helpers'

test('a set is made, downloaded, reopened, published, approved and played', async ({ page, browser, contextOptions, baseURL }) => {
  const title = unique('Set ')
  page.on('dialog', (d) => d.accept())
  await login(page, unique('ann'), 'password-1', true)
  await page.goto('/editor')
  await page.getByLabel('Set name').fill(title)
  const events = [
    ['First', '44', 'BC'],
    ['Second', '1200', 'AD'],
    ['Third', '1969', 'AD'],
  ] as const
  for (const [i, [text, year, era]] of events.entries()) {
    if (i > 0) await page.getByRole('button', { name: 'Add a card' }).click()
    const card = page.locator('.edit-card').nth(i)
    await card.getByLabel('Event').fill(text)
    await card.getByLabel('Year').fill(year)
    await card.getByLabel('Era').selectOption(era)
  }
  const third = page.locator('.edit-card').nth(2)
  await third.getByLabel('Month').selectOption('July')
  await third.getByLabel('Day').fill('40')
  await page.getByRole('button', { name: 'Download ZIP' }).click()
  await expect(page.getByRole('alert')).toContainText('Card 3')
  await third.getByLabel('Day').fill('20')
  await expect(third.getByText('20 July 1969')).toBeVisible()
  await third.locator('input[type=file]').setInputFiles({ name: 'moon.png', mimeType: 'image/png', buffer: png() })
  await expect(third.locator('img')).toBeVisible()
  await fitsWidth(page)

  // A second language has to be complete.
  await page.getByRole('button', { name: 'Add Русский' }).click()
  await expect(page.getByRole('button', { name: 'Русский · 4 missing' })).toBeVisible()
  await expect(third).toContainText('Not translated. English: Third')
  await page.getByLabel('Set name').fill(`${title} по-русски`)
  for (const [i, text] of ['Первое', 'Второе'].entries()) await page.locator('.edit-card').nth(i).getByLabel('Event').fill(text)
  await page.getByRole('button', { name: 'Download ZIP' }).click()
  await expect(page.getByRole('alert')).toContainText('Card 3, Русский:')
  await third.getByLabel('Event').fill('Третье')
  await fitsWidth(page)
  await page.getByRole('button', { name: 'English', exact: true }).click()
  await expect(third.getByLabel('Event')).toHaveValue('Third')

  const [file] = await Promise.all([page.waitForEvent('download'), page.getByRole('button', { name: 'Download ZIP' }).click()])
  const path = await file.path()
  await page.getByRole('button', { name: 'New set' }).click()
  await expect(page.locator('.edit-card')).toHaveCount(1)
  await page.locator('.row input[type=file]').setInputFiles({ name: 'x.zip', mimeType: 'application/zip', buffer: await (await import('node:fs/promises')).readFile(path) })
  await expect(page.locator('.edit-card')).toHaveCount(3)
  await expect(page.locator('.edit-card').nth(2).locator('img')).toBeVisible()
  await expect(page.getByText('44 BC')).toBeVisible()

  await page.getByRole('button', { name: 'Save to my sets' }).click()
  const mine = page.locator('.list li', { hasText: title })
  await expect(mine).toContainText('private')
  await expect(mine).toContainText('Will be deleted on')
  await mine.getByRole('button', { name: 'Publish' }).click()
  await expect(mine).toContainText('waiting for review')

  // Rejected with a reason, sent again, approved.
  const admin = await newPage(browser, { ...contextOptions, baseURL })
  await loginAdmin(admin)
  await admin.goto('/admin')
  const item = admin.locator('.review', { hasText: title })
  await item.getByRole('button', { name: 'Show cards' }).click()
  await expect(item.locator('.card')).toHaveCount(3)
  await item.getByRole('button', { name: 'Русский' }).click()
  await expect(item.locator('.card').nth(2)).toContainText('Третье')
  await fitsWidth(admin)
  await item.getByRole('button', { name: 'Reject…' }).click()
  await item.getByLabel('Reason').fill('Needs a description')
  await item.getByRole('button', { name: 'Reject the set' }).click()
  await expect(item).toHaveCount(0)
  await page.reload()
  await expect(mine).toContainText('Needs a description')
  await mine.getByRole('button', { name: 'Publish' }).click()
  await admin.reload()
  await item.getByRole('button', { name: 'Approve' }).click()
  await expect(item).toHaveCount(0)

  const guest = await newPage(browser, { ...contextOptions, baseURL })
  await createRoom(guest, { name: 'Guest', cards: 1, set: title })
  await expect(guest.getByText(title)).toBeVisible()
})

test('an old set in an unknown language can be played, and gets a language when edited', async ({ page }) => {
  const set = { version: 1, title: 'Dějiny', language: 'Čeština', cards: [1, 2, 3].map((year) => ({ text: `Rok ${year}`, date: { year } })) }
  const file = { name: 'x.zip', mimeType: 'application/zip', buffer: Buffer.from(zipSync({ 'set.json': strToU8(JSON.stringify(set)) })) }
  await page.goto('/create')
  await page.locator('input[type=file]').setInputFiles(file)
  await expect(page.getByRole('radio', { name: /Dějiny.*Čeština/ })).toBeChecked()
  await page.getByLabel('Maximum players').fill('2')
  await page.getByLabel('Cards per player').fill('1')
  await page.getByLabel('Your name').fill('Ann')
  await page.getByRole('button', { name: 'Create room' }).click()
  await expect(page.locator('.room-bar')).toContainText('Dějiny')

  await page.goto('/editor')
  await page.locator('.row input[type=file]').setInputFiles(file)
  await expect(page.getByLabel('Set name')).toHaveValue('Dějiny')
  await page.getByRole('button', { name: 'Download ZIP' }).click()
  await expect(page.locator('.save-bar').getByRole('alert')).toContainText('Choose the language')
  await page.getByLabel('These texts are in').selectOption('English')
  await expect(page.getByLabel('Set name')).toHaveValue('Dějiny')
  await Promise.all([page.waitForEvent('download'), page.getByRole('button', { name: 'Download ZIP' }).click()])
})

test('a broken upload is explained', async ({ page }) => {
  await page.goto('/create')
  await page.locator('input[type=file]').setInputFiles({ name: 'x.zip', mimeType: 'application/zip', buffer: Buffer.from('nope') })
  await expect(page.getByRole('alert')).toContainText('not a readable ZIP')
})

test('the administrator manages users and rooms', async ({ page, browser, contextOptions, baseURL }) => {
  const name = unique('bob')
  const bob = await newPage(browser, { ...contextOptions, baseURL })
  await login(bob, name, 'password-1', true)
  await bob.goto('/admin')
  await expect(bob).toHaveURL(/\/$/)
  const room = (await createRoom(bob, { name: 'Bob', cards: 1 })).split('/').pop()!

  page.on('dialog', (d) => d.accept())
  await loginAdmin(page)
  await page.goto('/admin')
  await page.getByRole('button', { name: 'Rooms' }).click()
  const row = page.locator('.list li', { hasText: room })
  const closing = await row.locator('.muted').innerText()
  await row.getByRole('button', { name: 'Extend' }).click()
  await expect(row.locator('.muted')).not.toHaveText(closing)

  await page.getByRole('button', { name: 'Users' }).click()
  const user = page.locator('.list li', { hasText: name })
  await user.getByRole('button', { name: 'Reset password' }).click()
  const password = await user.locator('code').innerText()
  await login(await newPage(browser, { ...contextOptions, baseURL }), name, password)
  await user.getByRole('button', { name: 'Block' }).click()
  await expect(user).toContainText('blocked')
  await bob.goto('/login')
  await bob.getByLabel('Username').fill(name)
  await bob.getByLabel('Password').fill(password)
  await bob.locator('form').getByRole('button').click()
  await expect(bob.getByRole('alert')).toContainText('blocked')
})
