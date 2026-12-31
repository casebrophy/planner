import { test, expect } from '@playwright/test'
import { capture, inboxItem, JOB_TIMEOUT_MS, setReply, taskCard, uniqueWord } from './helpers'

// The suggestions themselves are written here, in place of the model. These show what
// happens with a suggestion, not whether Claude makes good ones.

test('creates only the suggestions that are accepted', async ({ page, request }) => {
  const word = uniqueWord()
  const text = `so I need to fix the gate ${word} and the paint is called harbor grey and maybe buy a drill`
  await setReply(request, text, {
    items: [
      { kind: 'task', title: `Fix the gate ${word}`, description: '', dueDate: '2030-03-14', content: '', whole: false, duplicateOf: 0 },
      { kind: 'note', title: '', description: '', dueDate: '', content: `The paint is harbor grey ${word}`, whole: false, duplicateOf: 0 },
      { kind: 'task', title: `Buy a drill ${word}`, description: '', dueDate: '', content: '', whole: false, duplicateOf: 0 },
    ],
  })

  const item = await capture(page, text)
  await expect(item.getByText('Suggested')).toBeVisible({ timeout: JOB_TIMEOUT_MS })
  await expect(item.getByText('Due Mar 14, 2030')).toBeVisible()

  await item.getByLabel('Edit suggestion 1').click()
  await item.getByLabel('Title').fill(`Fix the garden gate ${word}`)
  await item.getByLabel('Include suggestion 3').uncheck()
  await item.getByRole('button', { name: 'Accept 2 of 3' }).click()
  await expect(inboxItem(page, text)).toHaveCount(0)

  await page.goto('/tasks')
  await expect(taskCard(page, `Fix the garden gate ${word}`)).toBeVisible()
  await expect(taskCard(page, word)).toHaveCount(1)
  await page.goto('/notes')
  await expect(page.getByText(`The paint is harbor grey ${word}`)).toBeVisible()
})
