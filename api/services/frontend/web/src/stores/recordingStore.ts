import { defineStore } from 'pinia'
import { ref } from 'vue'
import { useInboxStore } from './inboxStore'
import { recordingService } from '@/services/recordingService'
import { recordingStorage } from '@/services/recordingStorage'
import type { StoredRecording } from '@/services/recordingStorage'
import { ApiError } from '@/types/errors'

export interface WaitingRecording extends StoredRecording {
  error?: string
  // The server refused it, so sending it again by itself won't help.
  refused?: boolean
}

function describe(e: unknown): { error: string; refused: boolean } {
  if (e instanceof ApiError && e.status === 413) {
    return { error: 'The server says this recording is too large', refused: true }
  }
  return {
    error: e instanceof Error ? e.message : 'Upload failed',
    refused: e instanceof ApiError && e.status === 400,
  }
}

// Holds recordings until the server has them.
export const useRecordingStore = defineStore('recording', () => {
  const waiting = ref<WaitingRecording[]>([])
  const uploadingId = ref<string | null>(null)

  const inbox = useInboxStore()

  function removeLocal(id: string) {
    waiting.value = waiting.value.filter((r) => r.id !== id)
  }

  async function upload(recording: WaitingRecording) {
    if (uploadingId.value) return
    uploadingId.value = recording.id
    try {
      await recordingService.upload(recording.id, recording.audio)
      removeLocal(recording.id)
      await recordingStorage.remove(recording.id).catch(() => {})
      await inbox.fetchList()
    } catch (e) {
      waiting.value = waiting.value.map((r) => (r.id === recording.id ? { ...r, ...describe(e) } : r))
    } finally {
      uploadingId.value = null
    }
  }

  // Sends everything the server hasn't refused, one at a time.
  async function flush() {
    for (const recording of [...waiting.value]) {
      if (!recording.refused) await upload(recording)
    }
  }

  // Picks up recordings left over from an earlier visit.
  async function load() {
    try {
      const stored = await recordingStorage.list()
      const known = new Set(waiting.value.map((r) => r.id))
      waiting.value.push(...stored.filter((r) => !known.has(r.id)))
    } catch {
      // No storage in this browser. Recordings then only last as long as the page.
    }
    await flush()
  }

  async function add(audio: Blob) {
    const recording: StoredRecording = { id: newId(), audio, createdAt: new Date().toISOString() }
    waiting.value.push(recording)
    await recordingStorage.save(recording).catch(() => {})
    await flush()
  }

  async function discard(id: string) {
    removeLocal(id)
    await recordingStorage.remove(id).catch(() => {})
  }

  return { waiting, uploadingId, load, flush, add, upload, discard }
})

// crypto.randomUUID only exists on https and localhost.
function newId(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(16))
  bytes[6] = (bytes[6]! & 0x0f) | 0x40
  bytes[8] = (bytes[8]! & 0x3f) | 0x80
  const hex = [...bytes].map((b) => b.toString(16).padStart(2, '0')).join('')
  return [hex.slice(0, 8), hex.slice(8, 12), hex.slice(12, 16), hex.slice(16, 20), hex.slice(20)].join('-')
}
