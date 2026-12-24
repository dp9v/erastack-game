import { expect, test } from '@playwright/test'
import { createRoom, login, unique, zipFile } from './helpers'

// This setup deletes rooms and private sets after 8 seconds.

test('an expired room is deleted', async ({ page }) => {
  await createRoom(page, { name: 'Ann', cards: 1 })
  await expect(page.getByRole('heading', { name: 'This room is closed' })).toBeVisible({ timeout: 20_000 })
  await page.reload()
  await expect(page.getByRole('heading', { name: 'This room is closed' })).toBeVisible()
})

test('an expired private set is deleted', async ({ page }) => {
  await login(page, unique('ann'), 'password-1', true)
  await page.goto('/editor')
  await page.locator('.row input[type=file]').setInputFiles(zipFile('Short-lived', 3))
  await page.getByRole('button', { name: 'Save to my sets' }).click()
  await expect(page.getByText('Short-lived')).toBeVisible()
  await expect(async () => {
    await page.reload()
    await expect(page.getByText('You have no saved sets yet.')).toBeVisible({ timeout: 1000 })
  }).toPass({ timeout: 20_000 })
})
