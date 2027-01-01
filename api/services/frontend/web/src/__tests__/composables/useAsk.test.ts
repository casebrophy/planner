import { describe, it, expect, vi, beforeEach } from 'vitest'
import { ref, nextTick } from 'vue'
import { flushPromises } from '@vue/test-utils'
import { useAsk } from '@/composables/useAsk'
import { searchService } from '@/services/searchService'
import { ApiError } from '@/types/errors'
import type { AskResult } from '@/types/search'

vi.mock('@/services/searchService', () => ({ searchService: { ask: vi.fn() } }))

const reply = (answer: string): AskResult => ({ answer, found: true, sources: [] })

describe('useAsk', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('does not ask below the minimum length', async () => {
    const { ask } = useAsk(ref(' a '))
    await ask()

    expect(searchService.ask).not.toHaveBeenCalled()
  })

  it('is asking until the answer arrives', async () => {
    let answer!: (v: AskResult) => void
    vi.mocked(searchService.ask).mockReturnValue(new Promise((resolve) => { answer = resolve }))

    const { ask, asking, result } = useAsk(ref('boiler?'))
    ask()
    expect(asking.value).toBe(true)
    // Pressing again while waiting does not ask twice.
    ask()
    answer(reply('Tuesday'))
    await flushPromises()

    expect(searchService.ask).toHaveBeenCalledTimes(1)
    expect(asking.value).toBe(false)
    expect(result.value?.answer).toBe('Tuesday')
  })

  it('drops the answer to a question that has been changed', async () => {
    let answer!: (v: AskResult) => void
    vi.mocked(searchService.ask).mockReturnValue(new Promise((resolve) => { answer = resolve }))

    const query = ref('boiler?')
    const { ask, asking, result } = useAsk(query)
    ask()
    query.value = 'garden?'
    await nextTick()
    expect(asking.value).toBe(false)
    answer(reply('Tuesday'))
    await flushPromises()

    expect(result.value).toBeNull()
  })

  it('tells unavailable answering apart from other failures', async () => {
    const { ask, errorMessage } = useAsk(ref('boiler?'))

    vi.mocked(searchService.ask).mockRejectedValueOnce(new ApiError('Service Unavailable', 503, 'unknown'))
    await ask()
    expect(errorMessage.value).toContain("Answering isn't available")

    vi.mocked(searchService.ask).mockRejectedValueOnce(new Error('offline'))
    await ask()
    expect(errorMessage.value).toContain("Couldn't get an answer")
  })
})
