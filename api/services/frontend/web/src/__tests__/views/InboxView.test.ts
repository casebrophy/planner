import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia } from 'pinia'
import InboxView from '@/views/InboxView.vue'
import { rawinputService } from '@/services/rawinputService'
import { makeRawInput, makeQueryResult } from '../helpers/testFactories'
import type { RawInput } from '@/types/rawinput'

vi.mock('@/stores/toastStore', () => ({
  useToastStore: () => ({ success: vi.fn(), error: vi.fn() }),
}))

vi.mock('@/services/rawinputService', () => ({
  rawinputService: {
    list: vi.fn(),
    capture: vi.fn(),
    file: vi.fn(),
    discard: vi.fn(),
    restore: vi.fn(),
  },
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
})
