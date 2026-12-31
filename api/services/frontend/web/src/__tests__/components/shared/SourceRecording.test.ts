import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import SourceRecording from '@/components/shared/SourceRecording.vue'
import { rawinputService } from '@/services/rawinputService'
import { makeRawInput } from '../../helpers/testFactories'

vi.mock('@/services/rawinputService', () => ({ rawinputService: { getById: vi.fn() } }))

describe('SourceRecording', () => {
  beforeEach(() => vi.resetAllMocks())

  it('plays the recording the item came from', async () => {
    vi.mocked(rawinputService.getById).mockResolvedValue(makeRawInput({ recording: { id: 'rec-1', status: 'done' } }))
    const wrapper = mount(SourceRecording, { props: { rawInputId: 'raw-1' } })
    await flushPromises()
    expect(wrapper.find('audio').attributes('src')).toBe('/api/v1/recordings/rec-1/audio')
  })

  it('shows nothing for typed items and items without a source', async () => {
    vi.mocked(rawinputService.getById).mockResolvedValue(makeRawInput())
    const typed = mount(SourceRecording, { props: { rawInputId: 'raw-1' } })
    const none = mount(SourceRecording)
    await flushPromises()
    expect(typed.find('audio').exists()).toBe(false)
    expect(none.find('audio').exists()).toBe(false)
    expect(rawinputService.getById).toHaveBeenCalledTimes(1)
  })
})
