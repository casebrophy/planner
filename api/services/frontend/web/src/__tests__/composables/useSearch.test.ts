import { describe, it, expect, vi, beforeEach } from 'vitest'
import { createPinia } from 'pinia'
import { mount, flushPromises } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { useSearch } from '@/composables/useSearch'
import { makeTask, makeNote, makeRawInput, makeQueryResult } from '../helpers/testFactories'
import { taskService } from '@/services/taskService'
import { noteService } from '@/services/noteService'
import { rawinputService } from '@/services/rawinputService'

vi.mock('@/stores/toastStore', () => ({
  useToastStore: () => ({ success: vi.fn(), error: vi.fn() }),
}))

vi.mock('@/services/taskService', () => ({ taskService: { list: vi.fn() } }))
vi.mock('@/services/noteService', () => ({ noteService: { list: vi.fn() } }))
vi.mock('@/services/rawinputService', () => ({ rawinputService: { list: vi.fn() } }))

function withSetup<T>(composable: () => T) {
  let result!: T
  const wrapper = mount(
    defineComponent({
      setup() {
        result = composable()
        return {}
      },
      template: '<div />',
    }),
    { global: { plugins: [createPinia()] } },
  )
  return { result, wrapper }
}

describe('useSearch', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(taskService.list).mockResolvedValue(makeQueryResult([]))
    vi.mocked(noteService.list).mockResolvedValue(makeQueryResult([]))
    vi.mocked(rawinputService.list).mockResolvedValue(makeQueryResult([]))
  })

  it('does not search below the minimum length', async () => {
    const { result, wrapper } = withSetup(() => useSearch())
    result.query.value = ' a '
    await flushPromises()

    expect(taskService.list).not.toHaveBeenCalled()
    expect(result.hasSearched.value).toBe(false)
    wrapper.unmount()
  })

  it('searches tasks and notes with archived ones, and the inbox', async () => {
    const { result, wrapper } = withSetup(() => useSearch())
    result.query.value = 'login'
    await flushPromises()

    const filter = { search: 'login', includeArchived: true }
    expect(taskService.list).toHaveBeenCalledWith(expect.objectContaining({ filter }))
    expect(noteService.list).toHaveBeenCalledWith(expect.objectContaining({ filter }))
    expect(rawinputService.list).toHaveBeenCalledWith(
      expect.objectContaining({ status: 'inbox', search: 'login' }),
    )
    wrapper.unmount()
  })

  it('totalResults sums the server totals', async () => {
    vi.mocked(taskService.list).mockResolvedValue(makeQueryResult([makeTask()], 70))
    vi.mocked(noteService.list).mockResolvedValue(makeQueryResult([makeNote()]))
    vi.mocked(rawinputService.list).mockResolvedValue(makeQueryResult([makeRawInput()]))

    const { result, wrapper } = withSetup(() => useSearch())
    result.query.value = 'test'
    await flushPromises()

    expect(result.totalResults.value).toBe(72)
    wrapper.unmount()
  })

  it('ignores a slow answer to an older search', async () => {
    const older = makeTask({ title: 'older' })
    const newer = makeTask({ title: 'newer' })
    let answerOlder!: (v: ReturnType<typeof makeQueryResult<typeof older>>) => void
    vi.mocked(taskService.list)
      .mockReturnValueOnce(new Promise((resolve) => { answerOlder = resolve }))
      .mockResolvedValueOnce(makeQueryResult([newer]))

    const { result, wrapper } = withSetup(() => useSearch())
    result.query.value = 'old'
    await flushPromises()
    result.query.value = 'new'
    await flushPromises()
    answerOlder(makeQueryResult([older]))
    await flushPromises()

    expect(result.tasks.value.map((t) => t.id)).toEqual([newer.id])
    wrapper.unmount()
  })
})
