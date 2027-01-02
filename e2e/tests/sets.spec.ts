import { expect, test } from '@playwright/test'
import { createRoom, fitsWidth, login, loginAdmin, newPage, openAdmin, png, unique, zipFile } from './helpers'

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
  await expect(page.getByText('Private sets: 1 of 5')).toBeVisible()
  await mine.getByRole('button', { name: 'Publish' }).click()
  await expect(mine).toContainText('waiting for review')

  // Rejected with a reason, sent again, approved.
  const admin = await newPage(browser, { ...contextOptions, baseURL })
  await loginAdmin(admin)
  await admin.goto('/admin')
  const item = admin.locator('.review', { hasText: title })
  await item.getByRole('button', { name: 'Check with an AI chat' }).click()
  await expect(item.getByRole('textbox', { name: 'Prompt' })).toHaveValue(/all 3 of them/)
  await expect(item.getByRole('button', { name: 'Copy the prompt' })).toBeVisible()
  await fitsWidth(admin)
  await item.getByRole('button', { name: 'Check with an AI chat' }).click()
  await expect(item.getByRole('textbox', { name: 'Prompt' })).toHaveCount(0)
  await item.getByRole('button', { name: 'Show cards' }).click()
  await expect(item.locator('.card')).toHaveCount(3)
  // Cards without their own picture show the clock.
  await expect(item.locator('.card img.stock')).toHaveCount(2)
  await expect(item.locator('.card img.stock').first()).toHaveJSProperty('naturalWidth', 300)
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

test('cards are made and translated through an AI chat', async ({ page }) => {
  await page.goto('/editor')
  const tools = page.locator('.import')
  await tools.getByText('Make cards with an AI chat').click()
  await tools.getByLabel('Topic').fill('Space flight')
  await tools.getByLabel('Number of cards').fill('3')
  await expect(tools.getByRole('textbox', { name: 'Prompt' })).toHaveValue(/set of 3 cards[\s\S]*Topic: Space flight/)
  await fitsWidth(page)
  await tools.getByText('Make cards with an AI chat').click()

  await tools.getByText('Turn your own list into cards').click()
  await tools.getByLabel('Your events').fill('4.10.1957 Sputnik')
  await expect(tools.getByRole('textbox', { name: 'Prompt' })).toHaveValue(/Turn my list[\s\S]*4\.10\.1957 Sputnik$/)
  await fitsWidth(page)
  await tools.getByText('Turn your own list into cards').click()

  // The answer has text around the JSON, and one impossible date.
  const card = (en: string, date: object) => ({ text: { en }, date })
  const set = {
    version: 2,
    languages: ['en'],
    title: { en: 'Space flight' },
    cards: [card('Sputnik', { year: 1957, month: 10, day: 4 }), card('Broken', { year: 1960, month: 13 }), card('Moon', { year: 1969 })],
  }
  await tools.getByText('Import JSON', { exact: true }).click()
  const paste = tools.locator('textarea:visible:not([readonly])') // the prompts are read-only
  await paste.fill('oops')
  await expect(tools.getByRole('alert')).toContainText('No readable JSON')
  await paste.fill('Here it is:\n```json\n' + JSON.stringify(set, null, 2) + '\n```')
  await expect(tools.locator('.found li')).toHaveCount(3)
  await expect(tools.locator('.found li').nth(1)).toContainText('Card 2: The date is not valid')
  await expect(tools).toContainText('Check the dates')
  await fitsWidth(page)
  await tools.getByRole('button', { name: 'Import 2 cards' }).click()
  await expect(page.locator('.edit-card')).toHaveCount(2)
  await expect(page.getByLabel('Set name')).toHaveValue('Space flight')

  // More cards from a file are added to the ones already there.
  const more = Buffer.from(JSON.stringify([card('Station', { year: 1998 })]))
  await tools.locator('input[type=file]').setInputFiles({ name: 'more.json', mimeType: 'application/json', buffer: more })
  await tools.getByRole('button', { name: 'Import 1 card' }).click()
  await expect(page.locator('.edit-card')).toHaveCount(3)

  // The next request for cards names the ones that are already there.
  await tools.getByText('Make cards with an AI chat').click()
  await expect(tools.getByRole('textbox', { name: 'Prompt' })).toHaveValue(/already has[\s\S]*- Sputnik\n- Moon\n- Station$/)
  await tools.getByText('Make cards with an AI chat').click()

  await tools.getByText('Translate the set with an AI chat').click()
  await expect(tools.getByLabel('Translate to')).toHaveValue('ru')
  const prompt = await tools.getByRole('textbox', { name: 'Prompt' }).inputValue()
  const answer = JSON.parse(prompt.slice(prompt.indexOf('{\n')))
  answer.title = 'Космос'
  for (const c of answer.cards) c.text = `${c.text} по-русски`
  await paste.fill(JSON.stringify(answer))
  await expect(tools).toContainText('Русский: 3 cards translated')
  await tools.getByRole('button', { name: 'Use this translation' }).click()
  await expect(page.locator('.tabs').getByRole('button', { name: 'Русский', exact: true })).toHaveAttribute('aria-pressed', 'true')
  await expect(page.getByLabel('Set name')).toHaveValue('Космос')
  await expect(page.locator('.edit-card').first().getByLabel('Event')).toHaveValue('Sputnik по-русски')
  await expect(tools).toContainText('Everything is translated.')
  await Promise.all([page.waitForEvent('download'), page.getByRole('button', { name: 'Download ZIP' }).click()])
})

test('texts typed under the wrong language are moved to the right one', async ({ page }) => {
  await page.goto('/editor')
  await page.getByLabel('Set name').fill('Космос')
  await page.getByLabel('These texts are in').selectOption('Русский')
  await expect(page.getByLabel('Set name')).toHaveValue('Космос')
  await expect(page.locator('.tabs').getByRole('button')).toHaveText(['Русский'])
  await fitsWidth(page)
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
  await openAdmin(page, 'Rooms')
  const row = page.locator('.list li', { hasText: room })
  const closing = await row.locator('.muted').innerText()
  await row.getByRole('button', { name: 'Extend' }).click()
  await expect(row.locator('.muted')).not.toHaveText(closing)

  await openAdmin(page, 'Users')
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

test('a user changes their password, which logs out other devices', async ({ page, browser, contextOptions, baseURL }) => {
  const name = unique('cat')
  await login(page, name, 'password-1', true)
  const other = await newPage(browser, { ...contextOptions, baseURL })
  await login(other, name, 'password-1')

  await page.getByText('Change password').click()
  await page.getByLabel('Current password').fill('not-the-password')
  await page.getByLabel('New password').fill('password-2')
  await page.getByLabel('Repeat it').fill('password-3')
  await page.getByRole('button', { name: 'Change the password' }).click()
  await expect(page.getByRole('alert')).toContainText('passwords differ')
  await page.getByLabel('Repeat it').fill('password-2')
  await page.getByRole('button', { name: 'Change the password' }).click()
  await expect(page.getByRole('alert')).toContainText('current password is wrong')
  await page.getByLabel('Current password').fill('password-1')
  await page.getByRole('button', { name: 'Change the password' }).click()
  await expect(page.getByText('The password is changed.')).toBeVisible()
  await fitsWidth(page)

  await other.reload()
  await expect(other).toHaveURL(/\/login$/)
  await login(other, name, 'password-2')
  await page.reload()
  await expect(page.getByRole('heading', { name: 'My sets' })).toBeVisible()
})

test('a set just saved opens for editing without a question about the draft', async ({ page }) => {
  const title = unique('Quick ')
  // The browser is slow to keep the saved draft, so the delayed save of the editor comes due meanwhile.
  await page.addInitScript(() => {
    const put = IDBObjectStore.prototype.put
    IDBObjectStore.prototype.put = function (value, key) {
      const request = put.call(this, value, key)
      if (value.setId) for (const end = performance.now() + 600; performance.now() < end; );
      return request
    }
  })
  await login(page, unique('quick'), 'password-1', true)
  await page.goto('/editor')
  await page.locator('.row input[type=file]').setInputFiles(zipFile(title, 1))
  await expect(page.getByLabel('Set name')).toHaveValue(title)
  await page.getByRole('button', { name: 'Save to my sets' }).click()

  const questions: string[] = []
  page.on('dialog', (d) => {
    questions.push(d.message())
    void d.accept()
  })
  await page.locator('.list li', { hasText: title }).getByRole('button', { name: 'Edit' }).click()
  await expect(page.getByRole('button', { name: 'Save changes' })).toBeVisible()
  expect(questions).toEqual([])
})
