import { test, expect } from '@playwright/test'
import { capture, createNote, createTask, setReply, taskCard, uniqueWord } from './helpers'

test('finds a word in the Inbox, tasks and notes', async ({ page, request }) => {
  const word = uniqueWord()
  await capture(page, `Captured ${word}`)
  await createTask(request, `Planned ${word}`)
  await createNote(request, `Written down ${word}`)

  await page.goto('/search')
  await page.getByPlaceholder('Search everything...').fill(word)

  await expect(page.getByRole('main').getByRole('link', { name: `Captured ${word}` })).toBeVisible()
  await expect(taskCard(page, `Planned ${word}`)).toBeVisible()
  await expect(page.getByText(`Written down ${word}`)).toBeVisible()
})

test('answers a question and opens its source', async ({ page, request }) => {
  const word = uniqueWord()
  const question = `What is the wifi password at ${word}?`
  await createNote(request, `The wifi password at ${word} is tulips`)
  // The answer is written here, in place of the model.
  await setReply(request, question, { answer: 'It is tulips.', found: true, used: [1] })

  await page.goto('/search')
  await page.getByPlaceholder('Search everything...').fill(question)
  await page.getByRole('button', { name: 'Ask' }).click()

  const answer = page.getByTestId('answer')
  await expect(answer).toContainText('It is tulips.')
  await answer.getByRole('button', { name: word }).click()
  await expect(page.getByRole('heading', { name: 'Note Detail' })).toBeVisible()
})

test('says so when a question cannot be answered', async ({ page, request }) => {
  const word = uniqueWord()
  await createNote(request, `The boiler code is in the ${word} folder`)

  await page.goto('/search')
  await page.getByPlaceholder('Search everything...').fill(word)
  await page.getByRole('button', { name: 'Ask' }).click()

  await expect(page.getByRole('alert')).toContainText("Answering isn't available right now")
  await expect(page.getByText(`The boiler code is in the ${word} folder`)).toBeVisible()
})
