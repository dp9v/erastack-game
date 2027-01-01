import { expect, test } from '@playwright/test'
import { createRoom, fitsWidth, joinRoom, newPage, playTurn } from './helpers'

test('two players finish a game from an uploaded ZIP, with a reconnect', async ({ page: ann, browser, contextOptions, baseURL }) => {
  const room = await createRoom(ann, { name: 'Ann', cards: 2 })
  const bob = await newPage(browser, { ...contextOptions, baseURL })
  await expect(ann.getByRole('button', { name: 'Start the game' })).toBeDisabled()
  await joinRoom(bob, room, 'Bob')
  const viewer = await newPage(browser, { ...contextOptions, baseURL })
  await viewer.goto(room)
  await expect(ann.getByText('1 viewer')).toBeVisible()
  await ann.getByRole('button', { name: 'Start the game' }).click()

  const wrong = await playTurn([ann, bob], false)
  await expect(viewer.getByText(/It belonged/)).toBeVisible()
  await expect(wrong.locator('.hand .card')).toHaveCount(2)
  await expect(ann.locator('.stop.fresh')).toHaveCount(0)
  await playTurn([ann, bob])
  for (const p of [ann, bob, viewer]) await expect(p.locator('.stop.fresh .burst')).toHaveCount(1)
  await expect(ann.locator('.rail .card img').first()).toHaveJSProperty('complete', true)
  expect(await ann.locator('.rail .card img').first().evaluate((i: HTMLImageElement) => i.naturalWidth)).toBeGreaterThan(0)
  await fitsWidth(ann)

  // Bob drops out, is seen as gone, and gets the same hand back.
  const hand = await bob.locator('.hand .card').allInnerTexts()
  await bob.goto('about:blank')
  await expect(ann.locator('.players .off')).toContainText('Bob')
  await bob.goto(room)
  await expect(bob.locator('.hand .card')).toHaveText(hand)
  await expect(ann.locator('.players .off')).toHaveCount(0)

  for (let i = 0; i < 12 && !(await ann.getByText('The game is over').isVisible()); i++) await playTurn([ann, bob])
  for (const p of [ann, bob, viewer]) await expect(p.getByRole('heading', { name: /wins|Shared win/ })).toBeVisible()
  await expect(viewer.locator('.hand')).toHaveCount(0)

  await ann.getByRole('button', { name: 'Play again' }).click()
  await expect(bob.getByRole('button', { name: "I'm ready" })).toBeVisible()
})

test('the host pauses, skips and removes players', async ({ page: ann, browser, contextOptions, baseURL }) => {
  const room = await createRoom(ann, { name: 'Ann', cards: 3 })
  const bob = await newPage(browser, { ...contextOptions, baseURL })
  await joinRoom(bob, room, 'Bob')
  await ann.getByRole('button', { name: 'Start the game' }).click()
  await ann.getByText('Manage the game').click()
  await ann.getByRole('button', { name: 'Pause' }).click()
  await expect(bob.getByText('The game is paused')).toBeVisible()
  await ann.getByRole('button', { name: 'Resume' }).click()
  // Both pages must be up to date before looking at whose turn it is.
  for (const p of [ann, bob]) await expect(p.getByText('The game is paused')).toBeHidden()

  if (await ann.getByText('Your turn.').isVisible()) await playTurn([ann, bob])
  await bob.goto('about:blank')
  await ann.getByRole('button', { name: 'Skip turn' }).click()
  await expect(ann.getByText('Your turn.')).toBeVisible()
  await bob.goto(room)
  ann.on('dialog', (d) => d.accept())
  await ann.getByRole('button', { name: 'Remove' }).click()
  await expect(bob.getByText('You are watching this game.')).toBeVisible()
})

test('a removed player cannot join the room again', async ({ page: ann, browser, contextOptions, baseURL }) => {
  const room = await createRoom(ann, { name: 'Ann', cards: 1 })
  const bob = await newPage(browser, { ...contextOptions, baseURL })
  await joinRoom(bob, room, 'Bob')
  ann.on('dialog', (d) => d.accept())
  await ann.getByRole('button', { name: 'Remove' }).click()
  await bob.getByLabel('Your name').fill('Robert')
  await bob.getByRole('button', { name: 'Join the game' }).click()
  await expect(bob.getByText('The host removed you from this room.')).toBeVisible()
})

test('the host hands the room over to another player', async ({ page: ann, browser, contextOptions, baseURL }) => {
  const room = await createRoom(ann, { name: 'Ann', cards: 1 })
  const bob = await newPage(browser, { ...contextOptions, baseURL })
  await joinRoom(bob, room, 'Bob')
  for (const p of [ann, bob]) p.on('dialog', (d) => d.accept())
  await ann.getByRole('button', { name: 'Make host' }).click()
  await expect(bob.getByRole('button', { name: 'Start the game' })).toBeVisible()
  await expect(ann.getByRole('button', { name: 'Start the game' })).toHaveCount(0)
  await fitsWidth(bob)

  // The creator is now an ordinary player, also after a reload.
  await ann.reload()
  await ann.getByRole('button', { name: "I'm ready" }).click()
  await bob.getByRole('button', { name: 'Start the game' }).click()
  await bob.getByText('Manage the game').click()
  await bob.getByRole('button', { name: 'Make host' }).click()
  await expect(ann.getByText('Manage the game')).toBeVisible()
  await expect(bob.getByText('Manage the game')).toHaveCount(0)
})

test('strangers find a public room on the home page', async ({ page: ann, browser, contextOptions, baseURL }) => {
  const room = await createRoom(ann, { name: 'Ann', cards: 1, open: true })
  const bob = await newPage(browser, { ...contextOptions, baseURL })
  await bob.goto('/')
  await bob.locator(`a[href="${room}"]`).click()
  await expect(bob.getByLabel('Your name')).toBeVisible()
  await fitsWidth(bob)
})

test('players see the same cards in different languages', async ({ page: ann, browser, contextOptions, baseURL }) => {
  const room = await createRoom(ann, { name: 'Ann', cards: 2, russian: 'Набор' })
  const bob = await newPage(browser, { ...contextOptions, baseURL })
  await joinRoom(bob, room, 'Bob')
  await ann.getByRole('button', { name: 'Start the game' }).click()
  await expect(ann.locator('.rail .card')).toHaveText(/Event/)
  const years = (texts: string[]) => texts.map((x) => x.match(/\d+/)![0])
  const hand = years(await bob.locator('.hand .card').allInnerTexts())

  await bob.getByLabel('Card language').selectOption('Русский')
  await expect(bob.locator('.rail .card')).toHaveText(/Событие/)
  await expect(bob.locator('.room-bar')).toContainText('Набор')
  expect(years(await bob.locator('.hand .card').allInnerTexts())).toEqual(hand)
  await expect(bob.getByText('Past moves')).toBeVisible() // the interface stays in English
  await expect(ann.locator('.rail .card')).toHaveText(/Event/)
  await fitsWidth(bob)

  // The choice is kept, and the interface language is only the first guess.
  await bob.reload()
  await expect(bob.locator('.rail .card')).toHaveText(/Событие/)
  await ann.getByLabel('Interface language').selectOption('ru')
  await expect(ann.locator('.rail .card')).toHaveText(/Событие/)
})

test('a card is opened large without making a move', async ({ page: ann, browser, contextOptions, baseURL }) => {
  const room = await createRoom(ann, { name: 'Ann', cards: 2 })
  const bob = await newPage(browser, { ...contextOptions, baseURL })
  await joinRoom(bob, room, 'Bob')
  await ann.getByRole('button', { name: 'Start the game' }).click()
  const dialog = bob.getByRole('dialog')

  // A card in the hand: the whole text and picture, and no date.
  const card = bob.locator('.hand .card').first()
  const text = await card.innerText()
  await bob.locator('.hand').getByRole('button', { name: /^Open the card/ }).first().click()
  await expect(dialog.locator('p')).toHaveText(text)
  await expect(dialog.locator('img')).toBeVisible()
  await expect(dialog.locator('.card-date')).toHaveCount(0)
  await fitsWidth(bob)
  await bob.keyboard.press('Escape')
  await expect(dialog).toHaveCount(0)
  await expect(card).toHaveAttribute('aria-pressed', 'false')

  // A card on the timeline shows its date, and closes with the button.
  await bob.locator('.rail').getByRole('button', { name: /^Open the card/ }).click()
  await expect(dialog.locator('.card-date')).toHaveText(/\d{4}/)
  await dialog.getByRole('button', { name: 'Close' }).click()
  await expect(dialog).toHaveCount(0)
})

test('unknown rooms and other languages', async ({ page }) => {
  await page.goto('/room/ZZZZZZ')
  await expect(page.getByRole('heading', { name: 'This room is closed' })).toBeVisible()
  await page.getByLabel('Interface language').selectOption('ru')
  await expect(page.getByRole('heading', { name: 'Комната закрыта' })).toBeVisible()
  for (const path of ['/', '/create', '/editor', '/login']) {
    await page.goto(path)
    await expect(page.locator('h1')).toHaveText(/[а-яё]/i)
    await fitsWidth(page)
  }
})

test('the footer shows the version of the build', async ({ page }) => {
  await page.goto('/')
  await expect(page.locator('footer')).toContainText('Erastack e2e')
  await expect(page.getByRole('link', { name: 'Developed by dp9v' })).toHaveAttribute('href', 'https://dp9v.github.io')
  await fitsWidth(page)
})
