import { expect, type APIRequestContext, type Locator, type Page } from '@playwright/test'
import { STAND_INS_URL } from './ports'

// The planner looks for new recordings and captures every 3 seconds, and the Inbox
// refreshes as often.
export const JOB_TIMEOUT_MS = 20_000

// All tests share a database, so each one marks its items with a word of its own.
// Letters only, because digits could be hidden from the model as a phone number.
export function uniqueWord(): string {
  return Array.from({ length: 10 }, () => String.fromCharCode(97 + Math.floor(Math.random() * 26))).join('')
}

export function inboxItem(page: Page, text: string): Locator {
  return page.getByTestId('inbox-item').filter({ hasText: text })
}

export function taskCard(page: Page, title: string): Locator {
  return page.getByTestId('task-card').filter({ hasText: title })
}

export async function capture(page: Page, text: string): Promise<Locator> {
  await page.goto('/inbox')
  await page.getByLabel('Add to the Inbox').fill(text)
  await page.getByRole('button', { name: 'Add', exact: true }).click()
  const item = inboxItem(page, text)
  await expect(item).toBeVisible()
  return item
}

export async function createTask(request: APIRequestContext, title: string, description = '') {
  const response = await request.post('/api/v1/tasks', {
    data: { title, description, priority: 'medium', energy: 'medium' },
  })
  expect(response.ok()).toBe(true)
}

export async function createNote(request: APIRequestContext, content: string) {
  const response = await request.post('/api/v1/notes', { data: { content, source: 'manual' } })
  expect(response.ok()).toBe(true)
}

// Sets what the next recordings say. Nothing listens to the audio itself.
export async function setTranscript(request: APIRequestContext, text: string) {
  const response = await request.post(`${STAND_INS_URL}/transcript`, { data: { text } })
  expect(response.ok()).toBe(true)
}

// Sets what the model answers to a prompt that contains the text.
export async function setReply(request: APIRequestContext, match: string, reply: unknown) {
  const response = await request.post(`${STAND_INS_URL}/replies`, { data: { match, reply } })
  expect(response.ok()).toBe(true)
}

// A WAV file with a tone, as a phone's voice memo would be uploaded.
export function makeWav(seconds: number): Buffer {
  const rate = 16_000
  const samples = rate * seconds
  const wav = Buffer.alloc(44 + samples * 2)
  wav.write('RIFF', 0)
  wav.writeUInt32LE(36 + samples * 2, 4)
  wav.write('WAVEfmt ', 8)
  wav.writeUInt32LE(16, 16)
  wav.writeUInt16LE(1, 20)
  wav.writeUInt16LE(1, 22)
  wav.writeUInt32LE(rate, 24)
  wav.writeUInt32LE(rate * 2, 28)
  wav.writeUInt16LE(2, 32)
  wav.writeUInt16LE(16, 34)
  wav.write('data', 36)
  wav.writeUInt32LE(samples * 2, 40)
  for (let i = 0; i < samples; i++) {
    wav.writeInt16LE(Math.round(8000 * Math.sin((2 * Math.PI * 440 * i) / rate)), 44 + i * 2)
  }
  return wav
}

// Plays the recording and checks that sound really comes through.
export async function expectPlays(player: Locator) {
  await expect(player).toBeVisible()
  await player.evaluate((audio: HTMLAudioElement) => {
    audio.muted = true
    return audio.play()
  })
  await expect.poll(() => player.evaluate((audio: HTMLAudioElement) => audio.currentTime)).toBeGreaterThan(0)
}
