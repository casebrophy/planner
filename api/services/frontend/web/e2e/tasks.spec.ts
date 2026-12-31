import { test, expect } from '@playwright/test'
import { createTask, taskCard, uniqueWord } from './helpers'

test('adds a task and changes its priority', async ({ page }) => {
  const title = `Descale the kettle ${uniqueWord()}`
  await page.goto('/tasks')
  await page.getByRole('button', { name: 'New Task' }).first().click()
  await page.getByPlaceholder('Task title').fill(title)
  await page.getByRole('button', { name: 'Create Task' }).click()
  // The form has the same fields as the details, and takes a moment to slide away.
  await expect(page.getByPlaceholder('Task title')).toHaveCount(0)

  await taskCard(page, title).click()
  const priority = page.locator('select').filter({ hasText: 'Urgent' }).last()
  await expect(priority).toHaveValue('medium')
  await priority.selectOption('urgent')
  await expect(taskCard(page, title)).toContainText('Urgent')

  await page.reload()
  await expect(taskCard(page, title)).toContainText('Urgent')
})

test('takes a finished task off Today', async ({ page, request }) => {
  const title = `Water the plants ${uniqueWord()}`
  const other = `Sweep the porch ${uniqueWord()}`
  await createTask(request, title)
  await createTask(request, other)

  await page.goto('/today')
  const card = taskCard(page, title)
  await card.getByRole('button', { name: 'Open' }).click()
  await card.getByRole('button', { name: 'Done' }).click()
  await expect(card).toHaveCount(0)

  await page.reload()
  await expect(taskCard(page, other)).toBeVisible()
  await expect(card).toHaveCount(0)
})
