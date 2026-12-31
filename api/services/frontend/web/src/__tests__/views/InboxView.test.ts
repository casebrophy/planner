import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia } from 'pinia'
import InboxView from '@/views/InboxView.vue'
import { rawinputService } from '@/services/rawinputService'
import { recordingService } from '@/services/recordingService'
import { makeRawInput, makeQueryResult } from '../helpers/testFactories'
import type { RawInput } from '@/types/rawinput'

vi.mock('@/stores/toastStore', () => ({
  useToastStore: () => ({ success: vi.fn(), error: vi.fn() }),
}))

vi.mock('@/services/rawinputService', () => ({
  rawinputService: {
    list: vi.fn(),
    capture: vi.fn(),
    update: vi.fn(),
    file: vi.fn(),
    discard: vi.fn(),
    restore: vi.fn(),
    accept: vi.fn(),
    suggest: vi.fn(),
  },
}))

vi.mock('@/services/recordingService', () => ({
  recordingService: { upload: vi.fn(), transcribe: vi.fn(), audioUrl: (id: string) => `/audio/${id}` },
}))

async function mountView(items: RawInput[] = []) {
  vi.mocked(rawinputService.list).mockImplementation(async () => makeQueryResult([...items]))
  const wrapper = mount(InboxView, { global: { plugins: [createPinia()] } })
  await flushPromises()
  return wrapper
}

function button(wrapper: Awaited<ReturnType<typeof mountView>>, text: string) {
  return wrapper.findAll('button').find((b) => b.text() === text)!
}

describe('InboxView', () => {
  beforeEach(() => {
    vi.resetAllMocks()
  })

  it('shows an empty inbox', async () => {
    const wrapper = await mountView()
    expect(wrapper.text()).toContain('Inbox is empty')
    wrapper.unmount()
  })

  it('captures what was typed as one item and clears the box', async () => {
    const wrapper = await mountView()
    const text = 'call the plumber, also the wifi password is on the fridge'
    vi.mocked(rawinputService.capture).mockResolvedValue(makeRawInput({ rawContent: text }))

    await wrapper.find('textarea').setValue(text)
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(rawinputService.capture).toHaveBeenCalledTimes(1)
    expect(rawinputService.capture).toHaveBeenCalledWith(text)
    expect(wrapper.find('textarea').element.value).toBe('')
    expect(wrapper.text()).toContain(text)
    wrapper.unmount()
  })

  it('keeps the text when saving fails', async () => {
    const wrapper = await mountView()
    vi.mocked(rawinputService.capture).mockRejectedValue(new Error('offline'))

    await wrapper.find('textarea').setValue('do not lose me')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(wrapper.find('textarea').element.value).toBe('do not lose me')
    wrapper.unmount()
  })

  it('makes a task, starting from the captured text', async () => {
    const item = makeRawInput({ rawContent: 'Renew passport' })
    const wrapper = await mountView([item])
    vi.mocked(rawinputService.file).mockResolvedValue({ kind: 'task', id: 'task-1', rawInput: item })

    await button(wrapper, 'Make task').trigger('click')
    await wrapper.findAll('form')[1]!.trigger('submit')
    await flushPromises()

    expect(rawinputService.file).toHaveBeenCalledWith(
      item.id,
      expect.objectContaining({ kind: 'task', title: 'Renew passport', keep: false }),
    )
    expect(wrapper.text()).toContain('Inbox is empty')
    wrapper.unmount()
  })

  it('asks for a title when the capture is long, and keeps the text as details', async () => {
    const wrapper = await mountView([makeRawInput({ rawContent: 'a long thought '.repeat(20) })])

    await button(wrapper, 'Make task').trigger('click')

    expect(button(wrapper, 'Create Task').attributes('disabled')).toBeDefined()
    expect(wrapper.findAll('textarea')[1]!.element.value).toContain('a long thought')
    wrapper.unmount()
  })

  it('keeps an item as a note', async () => {
    const item = makeRawInput({ rawContent: 'Paint colour is Sage 3' })
    const wrapper = await mountView([item])
    vi.mocked(rawinputService.file).mockResolvedValue({ kind: 'note', id: 'note-1', rawInput: item })

    await button(wrapper, 'Keep note').trigger('click')
    await wrapper.findAll('form')[1]!.trigger('submit')
    await flushPromises()

    expect(rawinputService.file).toHaveBeenCalledWith(item.id, {
      kind: 'note',
      content: 'Paint colour is Sage 3',
      keep: false,
    })
    wrapper.unmount()
  })

  it('deletes an item and brings it back with undo', async () => {
    const item = makeRawInput({ rawContent: 'never mind' })
    const wrapper = await mountView([item])
    vi.mocked(rawinputService.discard).mockResolvedValue({ ...item, status: 'discarded' })
    vi.mocked(rawinputService.restore).mockResolvedValue(item)

    await button(wrapper, 'Delete').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('Inbox is empty')

    await button(wrapper, 'Undo').trigger('click')
    await flushPromises()
    expect(rawinputService.restore).toHaveBeenCalledWith(item.id)
    expect(button(wrapper, 'Make task')).toBeDefined()
    wrapper.unmount()
  })

  it('shows a recording as soon as it is saved, and its text when that is ready', async () => {
    vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] })
    const item = makeRawInput({ sourceType: 'voice', rawContent: '', recording: { id: 'rec-1', status: 'pending' } })
    const wrapper = await mountView([item])
    expect(wrapper.text()).toContain('Transcribing')
    expect(wrapper.find('audio').attributes('src')).toBe('/audio/rec-1')

    vi.mocked(rawinputService.list).mockResolvedValue(
      makeQueryResult([{ ...item, rawContent: 'Call the vet', recording: { id: 'rec-1', status: 'done' as const, durationMs: 2000 } }]),
    )
    vi.advanceTimersByTime(3000)
    await flushPromises()
    expect(wrapper.text()).toContain('Call the vet')
    expect(wrapper.text()).not.toContain('Transcribing')
    expect(wrapper.find('audio').attributes('src')).toBe('/audio/rec-1?v=2000')
    expect(button(wrapper, 'Transcribe again')).toBeUndefined()

    wrapper.unmount()
    vi.useRealTimers()
  })

  it('fixes the text of an item', async () => {
    const item = makeRawInput({ rawContent: 'Call the bet' })
    const wrapper = await mountView([item])
    vi.mocked(rawinputService.update).mockResolvedValue({ ...item, rawContent: 'Call the vet' })

    await button(wrapper, 'Edit').trigger('click')
    await wrapper.findAll('textarea')[1]!.setValue('Call the vet')
    await wrapper.findAll('form')[1]!.trigger('submit')
    await flushPromises()

    expect(rawinputService.update).toHaveBeenCalledWith(item.id, 'Call the vet')
    expect(wrapper.text()).toContain('Call the vet')
    wrapper.unmount()
  })

  it('offers another try when transcribing failed', async () => {
    const item = makeRawInput({
      rawContent: '',
      recording: { id: 'rec-1', status: 'failed', durationMs: 2000, error: "Transcribing didn't work after several tries." },
    })
    const wrapper = await mountView([item])
    vi.mocked(recordingService.transcribe).mockResolvedValue({ id: 'rec-1', status: 'pending' })
    expect(wrapper.text()).toContain('The recording is saved.')

    await button(wrapper, 'Transcribe again').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('Transcribing...')
    wrapper.unmount()
  })

  it('shows a suggestion and files it all at once with Accept', async () => {
    const item = makeRawInput({
      rawContent: 'Call the plumber. Wifi password is on the fridge.',
      suggestion: {
        status: 'done',
        items: [
          { kind: 'task', title: 'Call the plumber' },
          { kind: 'note', content: 'Wifi password is on the fridge' },
        ],
      },
    })
    const wrapper = await mountView([item])
    vi.mocked(rawinputService.accept).mockResolvedValue({ items: [], rawInput: item })

    expect(wrapper.text()).toContain('Suggested')
    await button(wrapper, 'Accept all').trigger('click')
    await flushPromises()

    expect(rawinputService.accept).toHaveBeenCalledWith(item.id, [
      { kind: 'task', title: 'Call the plumber', description: '', dueDate: undefined },
      { kind: 'note', content: 'Wifi password is on the fridge' },
    ])
    expect(wrapper.text()).toContain('Inbox is empty')
    wrapper.unmount()
  })

  it('makes Accept the only primary button when a suggestion is shown', async () => {
    const item = makeRawInput({
      suggestion: { status: 'done', items: [{ kind: 'note', content: 'Paint is Sage 3' }] },
    })
    const wrapper = await mountView([item])

    expect(button(wrapper, 'Make task').classes()).not.toContain('bg-blue-600')
    expect(button(wrapper, 'Accept').classes()).toContain('bg-blue-600')
    wrapper.unmount()
  })

  it('keeps Make task blue when there is no suggestion', async () => {
    const wrapper = await mountView([makeRawInput({ rawContent: 'Renew passport' })])

    expect(button(wrapper, 'Make task').classes()).toContain('bg-blue-600')
    wrapper.unmount()
  })

  it('asks for another suggestion when the last one failed', async () => {
    const item = makeRawInput({ suggestion: { status: 'failed', items: [] } })
    const wrapper = await mountView([item])
    vi.mocked(rawinputService.suggest).mockResolvedValue({
      ...item,
      suggestion: { status: 'pending', items: [] },
    })

    await button(wrapper, 'Try again').trigger('click')
    await flushPromises()

    expect(rawinputService.suggest).toHaveBeenCalledWith(item.id)
    expect(wrapper.text()).toContain('Reading...')
    wrapper.unmount()
  })

  it('keeps refreshing while a suggestion is being read, then shows it', async () => {
    vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] })
    const item = makeRawInput({ rawContent: 'Call the vet', suggestion: { status: 'pending', items: [] } })
    const wrapper = await mountView([item])
    expect(wrapper.text()).toContain('Reading...')

    vi.mocked(rawinputService.list).mockResolvedValue(
      makeQueryResult([
        { ...item, suggestion: { status: 'done', items: [{ kind: 'task', title: 'Call the vet' }] } },
      ]),
    )
    vi.advanceTimersByTime(3000)
    await flushPromises()

    expect(rawinputService.list).toHaveBeenCalledTimes(2)
    expect(wrapper.text()).toContain('Suggested')
    expect(wrapper.text()).not.toContain('Reading...')

    wrapper.unmount()
    vi.useRealTimers()
  })
})
