import { test, expect } from '@playwright/test'
import { expectPlays, inboxItem, JOB_TIMEOUT_MS, makeWav, setTranscript, taskCard, uniqueWord } from './helpers'

// These use the real upload, storage, ffmpeg and playback. Only the words come from a
// stand-in for Whisper.

test('uploads audio, shows its text and keeps it with the task', async ({ page, request }) => {
  const text = `Order new filters for the furnace ${uniqueWord()}`
  await setTranscript(request, text)

  await page.goto('/inbox')
  await page.getByLabel('Audio files').setInputFiles({
    name: 'memo.wav',
    mimeType: 'audio/wav',
    buffer: makeWav(2),
  })

  const item = inboxItem(page, text)
  await expect(item).toBeVisible({ timeout: JOB_TIMEOUT_MS })
  await expectPlays(item.getByLabel('Recording'))

  await item.getByRole('button', { name: 'Make task' }).click()
  await item.getByRole('button', { name: 'Create Task' }).click()
  await expect(item).toHaveCount(0)

  await page.goto('/tasks')
  await taskCard(page, text).click()
  await expectPlays(page.getByLabel('Recording'))
})

test('records from the microphone', async ({ page, request }) => {
  const text = `Ask Sam about the ladder ${uniqueWord()}`
  await setTranscript(request, text)

  await page.goto('/inbox')
  await page.getByRole('button', { name: 'Record', exact: true }).click()
  await expect(page.getByRole('timer')).toHaveText(/^Recording 0:0[2-9]$/)
  await page.getByRole('button', { name: 'Save', exact: true }).click()

  const item = inboxItem(page, text)
  await expect(item).toBeVisible({ timeout: JOB_TIMEOUT_MS })
  await expectPlays(item.getByLabel('Recording'))
})

test('keeps a recording that could not be uploaded and sends it later', async ({ page, request }) => {
  const text = `Return the library books ${uniqueWord()}`
  await setTranscript(request, text)

  await page.goto('/inbox')
  await page.route('**/api/v1/recordings?*', (route) => route.abort())
  await page.getByLabel('Audio files').setInputFiles({
    name: 'memo.wav',
    mimeType: 'audio/wav',
    buffer: makeWav(1),
  })
  await expect(page.getByText("It's saved on this device.")).toBeVisible()

  // Opening the page again sends what is waiting.
  await page.unroute('**/api/v1/recordings?*')
  await page.reload()
  await expect(inboxItem(page, text)).toBeVisible({ timeout: JOB_TIMEOUT_MS })
  await expect(page.getByText("It's saved on this device.")).toHaveCount(0)
})
