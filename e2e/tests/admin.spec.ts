import { expect, test } from '@playwright/test'
import { createRoom, fitsWidth, login, loginAdmin, newPage, unique } from './helpers'

test('the running build reports itself', async ({ page, request }) => {
  const build = await (await request.get('/api/version')).json()
  // e2e/stack.sh sets only the version.
  expect(build).toEqual({ version: 'e2e', commit: 'unknown', builtAt: expect.stringMatching(/^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$/) })
  await page.goto('/')
  await expect(page.getByRole('contentinfo')).toContainText('Erastack e2e')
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
