import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import InboxSuggestion from '@/components/inbox/InboxSuggestion.vue'
import type { Suggestion, SuggestedItem } from '@/types/rawinput'

function done(items: SuggestedItem[]): Suggestion {
  return { status: 'done', items }
}

function mountSuggestion(suggestion: Suggestion, busy = false) {
  return mount(InboxSuggestion, { props: { suggestion, busy } })
}

function button(wrapper: ReturnType<typeof mountSuggestion>, text: string) {
  return wrapper.findAll('button').find((b) => b.text() === text)!
}

const task: SuggestedItem = { kind: 'task', title: 'Call the plumber', description: 'Leak under sink', dueDate: '2027-01-05' }
const note: SuggestedItem = { kind: 'note', content: 'Wifi password is on the fridge' }

describe('InboxSuggestion', () => {
  it('shows every suggested item with its kind, title and due date', () => {
    const wrapper = mountSuggestion(done([task, note]))

    expect(wrapper.text()).toContain('Suggested')
    expect(wrapper.text()).toContain('Task')
    expect(wrapper.text()).toContain('Call the plumber')
    expect(wrapper.text()).toContain('Jan 5, 2027')
    expect(wrapper.text()).toContain('Leak under sink')
    expect(wrapper.text()).toContain('Note')
    expect(wrapper.text()).toContain('Wifi password is on the fridge')
    expect(wrapper.findAll('input[type="checkbox"]')).toHaveLength(2)
    wrapper.unmount()
  })

  it('ticks every item by default and says Accept all', () => {
    const wrapper = mountSuggestion(done([task, note]))

    const boxes = wrapper.findAll('input[type="checkbox"]')
    expect(boxes.every((b) => (b.element as HTMLInputElement).checked)).toBe(true)
    expect(button(wrapper, 'Accept all').exists()).toBe(true)
    wrapper.unmount()
  })

  it('accepts the ticked items as requests, with the due date at the end of the day', async () => {
    const wrapper = mountSuggestion(done([task, note]))

    await button(wrapper, 'Accept all').trigger('click')

    const [items] = wrapper.emitted('accept')![0] as [unknown[]]
    expect(items).toEqual([
      {
        kind: 'task',
        title: 'Call the plumber',
        description: 'Leak under sink',
        dueDate: new Date('2027-01-05T23:59').toISOString(),
      },
      { kind: 'note', content: 'Wifi password is on the fridge' },
    ])
    wrapper.unmount()
  })

  it('unticking an item changes the label and what is accepted', async () => {
    const wrapper = mountSuggestion(done([task, note]))

    await wrapper.findAll('input[type="checkbox"]')[0]!.setValue(false)

    expect(button(wrapper, 'Accept 1 of 2').exists()).toBe(true)
    await button(wrapper, 'Accept 1 of 2').trigger('click')
    const [items] = wrapper.emitted('accept')![0] as [{ kind: string }[]]
    expect(items.map((i) => i.kind)).toEqual(['note'])
    wrapper.unmount()
  })

  it('says how many are accepted when some are ticked', async () => {
    const wrapper = mountSuggestion(done([task, note, { kind: 'note', content: 'third' }]))

    await wrapper.findAll('input[type="checkbox"]')[1]!.setValue(false)

    expect(button(wrapper, 'Accept 2 of 3').exists()).toBe(true)
    wrapper.unmount()
  })

  it('disables Accept when nothing is ticked', async () => {
    const wrapper = mountSuggestion(done([task]))

    await wrapper.findAll('input[type="checkbox"]')[0]!.setValue(false)

    expect(button(wrapper, 'Accept 0 of 1').attributes('disabled')).toBeDefined()
    wrapper.unmount()
  })

  it('disables Accept when a ticked task has no title', async () => {
    const wrapper = mountSuggestion(done([{ kind: 'task', title: '' }]))

    expect(button(wrapper, 'Accept').attributes('disabled')).toBeDefined()
    wrapper.unmount()
  })

  it('disables Accept when a ticked note has no text', async () => {
    const wrapper = mountSuggestion(done([{ kind: 'note', content: '   ' }]))

    expect(button(wrapper, 'Accept').attributes('disabled')).toBeDefined()
    wrapper.unmount()
  })

  it('disables Accept while busy', () => {
    const wrapper = mountSuggestion(done([task]), true)

    expect(button(wrapper, 'Accept').attributes('disabled')).toBeDefined()
    wrapper.unmount()
  })

  it('starts a duplicate unticked and says so in amber', () => {
    const wrapper = mountSuggestion(
      done([{ ...task, duplicateOf: { id: 'task-9', title: 'Call plumber' } }, note]),
    )

    const boxes = wrapper.findAll('input[type="checkbox"]')
    expect((boxes[0]!.element as HTMLInputElement).checked).toBe(false)
    expect((boxes[1]!.element as HTMLInputElement).checked).toBe(true)
    expect(wrapper.text()).toContain('You may already have this: Call plumber')
    expect(wrapper.find('.text-amber-400').text()).toContain('You may already have this')
    expect(button(wrapper, 'Accept 1 of 2').exists()).toBe(true)
    wrapper.unmount()
  })

  it('edits a task inline and sends the edited values', async () => {
    const wrapper = mountSuggestion(done([task]))

    await button(wrapper, 'Edit').trigger('click')
    await wrapper.find('#' + wrapper.find('input[type="text"]').attributes('id')).setValue('Call the plumber today')
    await button(wrapper, 'Accept').trigger('click')

    const [items] = wrapper.emitted('accept')![0] as [{ title: string }[]]
    expect(items[0]!.title).toBe('Call the plumber today')
    wrapper.unmount()
  })

  it('labels every checkbox and input', async () => {
    const wrapper = mountSuggestion(done([task]))
    await button(wrapper, 'Edit').trigger('click')

    expect(wrapper.find('input[type="checkbox"]').attributes('aria-label')).toBeTruthy()
    for (const input of wrapper.findAll('input:not([type="checkbox"]), textarea')) {
      const id = input.attributes('id')
      expect(id).toBeTruthy()
      expect(wrapper.find(`label[for="${id}"]`).exists()).toBe(true)
    }
    wrapper.unmount()
  })

  it('switching a task to a note joins title and details with a newline', async () => {
    const wrapper = mountSuggestion(done([task]))

    await button(wrapper, 'Edit').trigger('click')
    await button(wrapper, 'Note').trigger('click')

    const area = wrapper.find('textarea')
    expect((area.element as HTMLTextAreaElement).value).toBe('Call the plumber\nLeak under sink')
    expect(wrapper.find('[aria-pressed="true"]').text()).toBe('Note')
    wrapper.unmount()
  })

  it('switching a short note to a task puts it in the title', async () => {
    const wrapper = mountSuggestion(done([note]))

    await button(wrapper, 'Edit').trigger('click')
    await button(wrapper, 'Task').trigger('click')

    const title = wrapper.find('input[type="text"]')
    expect((title.element as HTMLInputElement).value).toBe('Wifi password is on the fridge')
    expect(wrapper.text()).not.toContain('Wifi password is on the fridge\n')
    wrapper.unmount()
  })

  it('switching a long note to a task puts it in the details with an empty title', async () => {
    const long = 'x'.repeat(101)
    const wrapper = mountSuggestion(done([{ kind: 'note', content: long }]))

    await button(wrapper, 'Edit').trigger('click')
    await button(wrapper, 'Task').trigger('click')

    const [title, details] = wrapper.findAll('input[type="text"], textarea')
    expect((title!.element as HTMLInputElement).value).toBe('')
    expect((details!.element as HTMLTextAreaElement).value).toBe(long)
    wrapper.unmount()
  })

  it('a multi-line note goes to the details when switched to a task', async () => {
    const wrapper = mountSuggestion(done([{ kind: 'note', content: 'line one\nline two' }]))

    await button(wrapper, 'Edit').trigger('click')
    await button(wrapper, 'Task').trigger('click')

    const [title, details] = wrapper.findAll('input[type="text"], textarea')
    expect((title!.element as HTMLInputElement).value).toBe('')
    expect((details!.element as HTMLTextAreaElement).value).toBe('line one\nline two')
    wrapper.unmount()
  })

  it('shows Reading... while the suggestion is pending', () => {
    const wrapper = mountSuggestion({ status: 'pending', items: [] })

    expect(wrapper.text()).toContain('Reading...')
    expect(wrapper.text()).not.toContain('Suggested')
    wrapper.unmount()
  })

  it('offers another try when the suggestion failed', async () => {
    const wrapper = mountSuggestion({ status: 'failed', items: [] })

    expect(wrapper.text()).toContain('No suggestion for this one.')
    await button(wrapper, 'Try again').trigger('click')
    expect(wrapper.emitted('suggest')).toHaveLength(1)
    wrapper.unmount()
  })

  it('edits survive a refetch that sends the same items as new objects', async () => {
    const wrapper = mountSuggestion(done([task]))

    await button(wrapper, 'Edit').trigger('click')
    await wrapper.find('input[type="text"]').setValue('Edited locally')
    await wrapper.setProps({ suggestion: done([{ ...task }]) })

    expect((wrapper.find('input[type="text"]').element as HTMLInputElement).value).toBe('Edited locally')
    wrapper.unmount()
  })

  it('a new suggestion resets the rows and the ticks', async () => {
    const wrapper = mountSuggestion(done([task]))

    await button(wrapper, 'Edit').trigger('click')
    await wrapper.find('input[type="text"]').setValue('Edited locally')
    await wrapper.setProps({ suggestion: done([{ kind: 'note', content: 'Something new' }]) })

    expect(wrapper.text()).toContain('Something new')
    expect(wrapper.text()).not.toContain('Edited locally')
    expect((wrapper.find('input[type="checkbox"]').element as HTMLInputElement).checked).toBe(true)
    wrapper.unmount()
  })
})
