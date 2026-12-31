import { describe, it, expect, vi, beforeEach } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useRecordingStore } from '@/stores/recordingStore'
import { recordingService } from '@/services/recordingService'
import { recordingStorage } from '@/services/recordingStorage'
import { rawinputService } from '@/services/rawinputService'
import { ApiError, ApiNetworkError } from '@/types/errors'
import { makeQueryResult } from '../helpers/testFactories'

vi.mock('@/stores/toastStore', () => ({
  useToastStore: () => ({ success: vi.fn(), error: vi.fn() }),
}))

vi.mock('@/services/recordingService', () => ({ recordingService: { upload: vi.fn(), transcribe: vi.fn() } }))
vi.mock('@/services/recordingStorage', () => ({
  recordingStorage: { list: vi.fn(), save: vi.fn(), remove: vi.fn() },
}))
vi.mock('@/services/rawinputService', () => ({ rawinputService: { list: vi.fn() } }))

const audio = new Blob(['audio'], { type: 'audio/webm' })

describe('recordingStore', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    setActivePinia(createPinia())
    vi.mocked(rawinputService.list).mockResolvedValue(makeQueryResult([]))
    vi.mocked(recordingStorage.list).mockResolvedValue([])
    vi.mocked(recordingStorage.save).mockResolvedValue()
    vi.mocked(recordingStorage.remove).mockResolvedValue()
    vi.mocked(recordingService.upload).mockResolvedValue({ id: 'x', status: 'pending' })
  })

  it('saves on the device before uploading, and forgets it after', async () => {
    const store = useRecordingStore()
    await store.add(audio)

    const saved = vi.mocked(recordingStorage.save)
    const uploaded = vi.mocked(recordingService.upload)
    expect(saved.mock.invocationCallOrder[0]!).toBeLessThan(uploaded.mock.invocationCallOrder[0]!)
    const id = saved.mock.calls[0]![0].id
    expect(id).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/)
    expect(uploaded).toHaveBeenCalledWith(id, audio)
    expect(recordingStorage.remove).toHaveBeenCalledWith(id)
    expect(store.waiting).toEqual([])
    expect(rawinputService.list).toHaveBeenCalled()
  })

  it('keeps a recording when offline and sends it later under the same id', async () => {
    const store = useRecordingStore()
    vi.mocked(recordingService.upload).mockRejectedValueOnce(new ApiNetworkError('Failed to connect to API'))
    await store.add(audio)

    expect(store.waiting[0]!.error).toBe('Failed to connect to API')
    expect(recordingStorage.remove).not.toHaveBeenCalled()

    await store.flush()
    const ids = vi.mocked(recordingService.upload).mock.calls.map((c) => c[0])
    expect(ids).toHaveLength(2)
    expect(ids[0]).toBe(ids[1])
    expect(store.waiting).toEqual([])
  })

  it('does not keep resending a recording the server refuses', async () => {
    const store = useRecordingStore()
    vi.mocked(recordingService.upload).mockRejectedValue(new ApiError('Request Entity Too Large', 413, 'unknown'))
    await store.add(audio)
    await store.flush()

    expect(recordingService.upload).toHaveBeenCalledTimes(1)
    expect(store.waiting[0]!.error).toContain('too large')
  })

  it('picks up recordings from an earlier visit', async () => {
    vi.mocked(recordingStorage.list).mockResolvedValue([{ id: 'left-over', audio, createdAt: '2026-01-01T00:00:00Z' }])
    await useRecordingStore().load()
    expect(recordingService.upload).toHaveBeenCalledWith('left-over', audio)
  })

  it('still uploads when the browser has no storage', async () => {
    vi.mocked(recordingStorage.save).mockRejectedValue(new Error('no storage'))
    vi.mocked(recordingStorage.remove).mockRejectedValue(new Error('no storage'))
    const store = useRecordingStore()
    await store.add(audio)
    expect(store.waiting).toEqual([])
  })
})
