import { test, expect } from '@playwright/test'
import { capture, inboxItem, taskCard, uniqueWord } from './helpers'

test('turns a capture into a task that is due today', async ({ page }) => {
  const text = `Renew the passport ${uniqueWord()}`
  const item = await capture(page, text)

  await item.getByRole('button', { name: 'Make task' }).click()
  await expect(item.getByPlaceholder('What needs doing?')).toHaveValue(text)
  const today = await page.evaluate(() => new Date().toLocaleDateString('en-CA'))
  await item.locator('input[type="date"]').fill(today)
  await item.getByRole('button', { name: 'Create Task' }).click()
  await expect(inboxItem(page, text)).toHaveCount(0)

  const nav = page.getByRole('navigation')
  await nav.getByRole('link', { name: 'Today' }).click()
  await expect(page.getByRole('heading', { name: /^Due today/ })).toBeVisible()
  await expect(taskCard(page, text)).toBeVisible()

  await nav.getByRole('link', { name: 'Tasks' }).click()
  await expect(taskCard(page, text)).toBeVisible()
})

test('keeps a capture as a note', async ({ page }) => {
  const text = `The spare key is under the blue pot ${uniqueWord()}`
  const item = await capture(page, text)

  await item.getByRole('button', { name: 'Keep note' }).click()
  await item.getByRole('button', { name: 'Save Note' }).click()
  await expect(inboxItem(page, text)).toHaveCount(0)

  await page.getByRole('navigation').getByRole('link', { name: 'Notes' }).click()
  await page.getByText(text).click()
  await expect(page.getByRole('heading', { name: 'Note Detail' })).toBeVisible()
})

test('makes several items from one capture', async ({ page }) => {
  const word = uniqueWord()
  const text = `Book the campsite and pack the tent ${word}`
  const item = await capture(page, text)

  await item.getByRole('button', { name: 'Make task' }).click()
  await item.getByPlaceholder('What needs doing?').fill(`Book the campsite ${word}`)
  await item.getByLabel("There's more in this one, leave it in the Inbox").check()
  await item.getByRole('button', { name: 'Create Task' }).click()

  await expect(item.getByRole('button', { name: 'Make task' })).toBeEnabled()
  await item.getByRole('button', { name: 'Make task' }).click()
  await item.getByPlaceholder('What needs doing?').fill(`Pack the tent ${word}`)
  await item.getByRole('button', { name: 'Create Task' }).click()
  await expect(inboxItem(page, text)).toHaveCount(0)

  await page.goto('/tasks')
  await expect(taskCard(page, word)).toHaveCount(2)
})

test('corrects the text of a capture', async ({ page }) => {
  const word = uniqueWord()
  const item = await capture(page, `Call the denteist ${word}`)

  await item.getByRole('button', { name: 'Edit' }).click()
  await item.locator('textarea').fill(`Call the dentist ${word}`)
  await item.getByRole('button', { name: 'Save Text' }).click()
  await expect(inboxItem(page, `Call the dentist ${word}`)).toBeVisible()

  await page.reload()
  await expect(inboxItem(page, `Call the dentist ${word}`)).toBeVisible()
})

test('deletes a capture and brings it back', async ({ page }) => {
  const text = `Never mind this ${uniqueWord()}`
  const item = await capture(page, text)

  await item.getByRole('button', { name: 'Delete' }).click()
  await expect(inboxItem(page, text)).toHaveCount(0)

  await page.getByRole('button', { name: 'Undo' }).click()
  await expect(inboxItem(page, text)).toBeVisible()
  await page.reload()
  await expect(inboxItem(page, text)).toBeVisible()
})
