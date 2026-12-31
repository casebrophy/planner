import { describe, it, expect, vi, beforeEach } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useInboxStore } from '@/stores/inboxStore'
import { rawinputService } from '@/services/rawinputService'
import { makeRawInput, makeQueryResult } from '../helpers/testFactories'

const mockError = vi.fn()
const mockSuccess = vi.fn()
vi.mock('@/stores/toastStore', () => ({
  useToastStore: () => ({ success: mockSuccess, error: mockError }),
}))

vi.mock('@/services/rawinputService', () => ({
  rawinputService: {
    list: vi.fn(),
    capture: vi.fn(),
    file: vi.fn(),
    discard: vi.fn(),
    restore: vi.fn(),
    accept: vi.fn(),
    suggest: vi.fn(),
  },
}))

describe('inboxStore', () => {
  const first = makeRawInput()
  const second = makeRawInput()

  beforeEach(async () => {
    vi.resetAllMocks()
    setActivePinia(createPinia())
    vi.mocked(rawinputService.list).mockResolvedValue(makeQueryResult([first, second]))
    await useInboxStore().fetchList()
  })

  it('lists only items still in the inbox', () => {
    expect(rawinputService.list).toHaveBeenCalledWith(expect.objectContaining({ status: 'inbox' }))
    expect(useInboxStore().total).toBe(2)
  })

  it('capture puts the new item on top', async () => {
    const store = useInboxStore()
    const item = makeRawInput({ rawContent: 'buy milk and call mum' })
    vi.mocked(rawinputService.capture).mockResolvedValue(item)

    await store.capture('buy milk and call mum')

    expect(store.items[0]!.id).toBe(item.id)
    expect(store.total).toBe(3)
  })

  it('file removes the item unless it is kept', async () => {
    const store = useInboxStore()
    vi.mocked(rawinputService.file).mockResolvedValue({ kind: 'task', id: 'task-1', rawInput: first })

    await store.file(first.id, { kind: 'task', title: 'Call mum', keep: true })
    expect(store.total).toBe(2)

    await store.file(first.id, { kind: 'task', title: 'Buy milk' })
    expect(store.items.map((i) => i.id)).toEqual([second.id])
    expect(store.total).toBe(1)
  })

  it('a failed file leaves the item in place', async () => {
    const store = useInboxStore()
    vi.mocked(rawinputService.file).mockRejectedValue(new Error('offline'))

    await expect(store.file(first.id, { kind: 'note', content: 'x' })).rejects.toThrow('offline')

    expect(store.total).toBe(2)
    expect(mockError).toHaveBeenCalledWith('offline')
  })

  it('discard can be undone', async () => {
    const store = useInboxStore()
    vi.mocked(rawinputService.discard).mockResolvedValue({ ...first, status: 'discarded' })
    vi.mocked(rawinputService.restore).mockResolvedValue(first)

    await store.discard(first.id)
    expect(store.total).toBe(1)
    expect(store.lastDiscarded?.id).toBe(first.id)

    await store.undoDiscard()
    expect(rawinputService.restore).toHaveBeenCalledWith(first.id)
    expect(store.lastDiscarded).toBeNull()
    expect(store.total).toBe(2)
  })

  it('accept removes the item and says what was saved', async () => {
    const store = useInboxStore()
    vi.mocked(rawinputService.accept).mockResolvedValue({ items: [{ kind: 'task', id: 'task-1' }], rawInput: first })

    await store.accept(first.id, [{ kind: 'task', title: 'Call mum' }])

    expect(rawinputService.accept).toHaveBeenCalledWith(first.id, [{ kind: 'task', title: 'Call mum' }])
    expect(store.items.map((i) => i.id)).toEqual([second.id])
    expect(store.total).toBe(1)
  })

  it('accept says Task created or Note saved for one item, and a count for several', async () => {
    const store = useInboxStore()
    vi.mocked(rawinputService.accept).mockResolvedValue({ items: [], rawInput: first })

    await store.accept(first.id, [{ kind: 'note', content: 'Wifi password' }])
    expect(mockSuccess).toHaveBeenLastCalledWith('Note saved')

    await store.accept(second.id, [{ kind: 'task', title: 'a' }])
    expect(mockSuccess).toHaveBeenLastCalledWith('Task created')

    const third = makeRawInput()
    vi.mocked(rawinputService.list).mockResolvedValue(makeQueryResult([third]))
    await store.accept(third.id, [
      { kind: 'task', title: 'a' },
      { kind: 'note', content: 'b' },
      { kind: 'note', content: 'c' },
    ])
    expect(mockSuccess).toHaveBeenLastCalledWith('3 items saved')
  })

  it('a failed accept leaves the item in place', async () => {
    const store = useInboxStore()
    vi.mocked(rawinputService.accept).mockRejectedValue(new Error('offline'))

    await expect(store.accept(first.id, [{ kind: 'note', content: 'x' }])).rejects.toThrow('offline')

    expect(store.total).toBe(2)
    expect(mockError).toHaveBeenCalledWith('offline')
  })

  it('suggestAgain replaces the item with the pending suggestion', async () => {
    const store = useInboxStore()
    const pending = { ...first, suggestion: { status: 'pending' as const, items: [] } }
    vi.mocked(rawinputService.suggest).mockResolvedValue(pending)

    await store.suggestAgain(first.id)

    expect(rawinputService.suggest).toHaveBeenCalledWith(first.id)
    expect(store.items[0]!.suggestion?.status).toBe('pending')
    expect(store.total).toBe(2)
  })
})
