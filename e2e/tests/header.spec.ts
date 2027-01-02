import { expect, test } from '@playwright/test'
import { fitsWidth, login, openMenu, switchToRussian, unique } from './helpers'

test('the menu is a sidebar on a wide screen and slides over a narrow one', async ({ page, isMobile }) => {
  const name = unique('header-').padEnd(30, 'x')
  await login(page, name, 'password-for-header', true)
  const header = page.getByRole('banner')
  const menu = header.getByRole('button', { name: 'Menu' })
  const editor = page.getByRole('link', { name: 'Card editor' })

  const panel = page.locator('#menu')
  await expect(header.getByText(name)).toHaveCount(0)
  if (isMobile) {
    const drawer = page.getByRole('dialog', { name: 'Menu' })
    await expect(editor).toBeHidden()
    await menu.click()
    await expect(drawer.getByRole('link', { name: 'My sets' })).toBeVisible()
    await expect(drawer.getByText(name)).toBeVisible()
    await expect(drawer.getByRole('link', { name: 'Administration' })).toHaveCount(0)
    expect((await drawer.boundingBox())!.height).toBe(page.viewportSize()!.height)
    await fitsWidth(page)
    await page.keyboard.press('Escape')
    await expect(drawer).toBeHidden()

    await menu.click()
    await drawer.getByRole('button', { name: 'Close menu' }).click()
    await expect(drawer).toBeHidden()

    await menu.click()
    await page.mouse.click(10, 300)
    await expect(drawer).toBeHidden()

    await menu.click()
    await editor.click()
    await expect(drawer).toBeHidden()
  } else {
    await expect(panel.getByText(name)).toBeVisible()
    await expect(page.getByRole('link', { name: 'My sets' })).toBeVisible()
    await expect(page.getByRole('link', { name: 'Administration' })).toHaveCount(0)
    await fitsWidth(page)
    await menu.click()
    await expect(editor).toBeHidden()
    await menu.click()
    await editor.click()
    await expect(editor).toBeVisible()
  }
  await expect(page).toHaveURL(/\/editor$/)

  await expect(page.getByRole('contentinfo')).toHaveCount(0)
  await switchToRussian(page)
  await openMenu(page)
  await fitsWidth(page)
  const account = panel.getByRole('button', { name })
  const logout = panel.getByRole('button', { name: 'Выйти' })
  await expect(account).toContainText('Игрок')
  await expect(logout).toHaveCount(0)
  await account.click()
  await expect(logout).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(logout).toHaveCount(0)
  await expect(panel).toBeVisible()
  await account.click()
  await panel.getByText('Erastack e2e').click()
  await expect(logout).toHaveCount(0)
  await account.click()
  await logout.click()
  await expect(page).toHaveURL(/\/$/)
  await openMenu(page)
  await expect(panel.getByText('Гость')).toBeVisible()
  await fitsWidth(page)
  await panel.getByRole('link', { name: 'Регистрация' }).click()
  await expect(page.getByRole('heading', { name: 'Создать аккаунт' })).toBeVisible()
  await openMenu(page)
  await panel.getByRole('link', { name: 'Войти' }).click()
  await expect(page.getByRole('heading', { name: 'Войти' })).toBeVisible()
})

test('the menu button stays next to the sidebar on a big screen', async ({ page, isMobile }) => {
  test.skip(isMobile, 'A phone has no sidebar')
  await page.setViewportSize({ width: 2560, height: 1300 })
  for (const path of ['/', '/editor']) {
    await page.goto(path)
    const button = (await page.getByRole('banner').getByRole('button', { name: 'Menu' }).boundingBox())!
    const sidebar = (await page.locator('#menu').boundingBox())!
    expect(sidebar.x - button.x - button.width, path).toBeLessThanOrEqual(40)
  }
})
