import { expect, test } from '@playwright/test'
import { createRoom, fitsWidth, login, loginAdmin, newPage, openMenu, unique, zipFile } from './helpers'

test('the running build reports itself', async ({ page, request }) => {
  const build = await (await request.get('/api/version')).json()
  // e2e/stack.sh sets only the version.
  expect(build).toEqual({ version: 'e2e', commit: 'unknown', builtAt: expect.stringMatching(/^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$/) })
  await page.goto('/')
  await openMenu(page)
  await expect(page.locator('#menu')).toContainText('Erastack e2e')
})

test('the administrator deletes a user and closes a room', async ({ page, browser, contextOptions, baseURL }) => {
  const options = { ...contextOptions, baseURL, locale: 'en-GB' }
  const name = unique('gone')
  await login(page, name, 'password-1', true)

  const host = await newPage(browser, options)
  const path = await createRoom(host, { name: 'Host', cards: 2 })
  const code = path.split('/').pop()!

  const admin = await newPage(browser, options)
  await loginAdmin(admin)
  await admin.goto('/admin')
  let answer = false
  admin.on('dialog', (d) => (answer ? d.accept() : d.dismiss()))

  await admin.getByRole('button', { name: 'Users' }).click()
  const user = admin.locator('.list li', { hasText: name })
  await expect(admin.locator('.list li', { has: admin.getByText('admin', { exact: true }) }).getByRole('button')).toHaveCount(0)
  await fitsWidth(admin)
  await user.getByRole('button', { name: 'Delete' }).click() // and cancel
  await page.reload()
  await expect(page.getByRole('heading', { name: 'My sets' })).toBeVisible()
  answer = true
  await user.getByRole('button', { name: 'Delete' }).click()
  await expect(user).toHaveCount(0)
  await page.reload()
  await expect(page.getByRole('heading', { name: 'Log in' })).toBeVisible()

  await admin.getByRole('button', { name: 'Rooms' }).click()
  const room = admin.locator('.list li', { hasText: code })
  await fitsWidth(admin)
  answer = false
  await room.getByRole('button', { name: 'Close' }).click()
  await expect(host.getByText(code).first()).toBeVisible()
  answer = true
  await room.getByRole('button', { name: 'Close' }).click()
  await expect(admin.getByRole('alert')).toContainText('Someone is connected')
  await expect(host.getByText(code).first()).toBeVisible()

  await host.goto('/')
  // The server notices that the host left a moment later.
  await expect(async () => {
    await room.getByRole('button', { name: 'Close' }).click({ timeout: 1000 })
    await expect(room).toHaveCount(0, { timeout: 1000 })
  }).toPass()
  await host.goto(path)
  await expect(host.getByRole('heading', { name: 'This room is closed' })).toBeVisible()
})

test('the administrator is told that the owner has sent a newer version', async ({ page, browser, contextOptions, baseURL }) => {
  const title = unique('Set ')
  await login(page, unique('eve'), 'password-1', true)
  await page.goto('/editor')
  await page.locator('.row input[type=file]').setInputFiles(zipFile(title, 1))
  await expect(page.getByLabel('Set name')).toHaveValue(title)
  await page.getByRole('button', { name: 'Save to my sets' }).click()
  const mine = page.locator('.list li', { hasText: title })
  await mine.getByRole('button', { name: 'Publish' }).click()
  await expect(mine).toContainText('waiting for review')

  const admin = await newPage(browser, { ...contextOptions, baseURL, locale: 'en-GB' })
  await loginAdmin(admin)
  await admin.clock.install()
  await admin.goto('/admin')
  const item = admin.locator('.review', { hasText: title })
  await expect(item).toBeVisible()
  // The list must not refresh by itself before the administrator answers.
  await admin.clock.pauseAt(Date.now() + 1000)

  const sendAgain = async (event: string) => {
    await mine.getByRole('button', { name: 'Edit' }).click()
    await page.locator('.edit-card').getByLabel('Event').fill(event)
    await page.getByRole('button', { name: 'Save changes' }).click()
    await mine.getByRole('button', { name: 'Publish' }).click()
    await expect(mine.getByRole('button', { name: 'Publish' })).toHaveCount(0)
  }
  const told = 'The owner has sent a different version'

  await sendAgain('Second version')
  await item.getByRole('button', { name: 'Approve' }).click()
  await expect(item.getByRole('alert')).toContainText(told)

  await sendAgain('Third version')
  await item.getByRole('button', { name: 'Reject…' }).click()
  await expect(item.getByRole('alert')).toContainText(told) // until the next answer
  await item.getByLabel('Reason').fill('Outdated')
  await item.getByRole('button', { name: 'Reject the set' }).click()
  await expect(item.getByLabel('Reason')).toHaveCount(0) // the newer version is shown
  await expect(item.getByRole('alert')).toContainText(told)

  // The newest version can be answered, and the message goes away.
  await item.getByRole('button', { name: 'Approve' }).click()
  await expect(item).toHaveCount(0)
  await expect(admin.getByRole('alert')).toHaveCount(0)
})

test('a user asks to delete the account, and the administrator keeps a public set', async ({ page, browser, contextOptions, baseURL }) => {
  const title = unique('Set ')
  const name = unique('dan')
  page.on('dialog', (d) => d.accept())
  await login(page, name, 'password-1', true)
  await page.goto('/editor')
  await page.locator('.row input[type=file]').setInputFiles(zipFile(title, 1))
  await expect(page.getByLabel('Set name')).toHaveValue(title)
  await page.getByRole('button', { name: 'Save to my sets' }).click()
  const mine = page.locator('.list li', { hasText: title })
  await mine.getByRole('button', { name: 'Publish' }).click()
  await expect(mine).toContainText('waiting for review')

  const admin = await newPage(browser, { ...contextOptions, baseURL, locale: 'en-GB' })
  admin.on('dialog', (d) => d.accept())
  await loginAdmin(admin)
  await admin.goto('/admin')
  await admin.locator('.review', { hasText: title }).getByRole('button', { name: 'Approve' }).click()
  await expect(admin.locator('.review', { hasText: title })).toHaveCount(0)

  // Asked for, taken back and asked for again.
  await page.getByRole('button', { name: 'Delete my account' }).click()
  await expect(page.getByRole('status')).toContainText('The administrator has to approve it')
  await fitsWidth(page)
  await page.getByRole('button', { name: 'Cancel the request' }).click()
  await page.getByRole('button', { name: 'Delete my account' }).click()
  await expect(page.getByRole('status')).toContainText('The administrator has to approve it')

  await admin.getByRole('button', { name: 'Deletion requests' }).click()
  const request = admin.locator('.list li', { hasText: name })
  await request.getByRole('checkbox', { name: title }).check()
  await fitsWidth(admin)
  await request.getByRole('button', { name: 'Delete the account' }).click()
  await expect(request).toHaveCount(0)

  await page.reload()
  await expect(page.getByRole('heading', { name: 'Log in' })).toBeVisible()
  await admin.getByRole('button', { name: 'Sets', exact: true }).click()
  await expect(admin.locator('.list li', { hasText: title })).toContainText('by admin')
})
