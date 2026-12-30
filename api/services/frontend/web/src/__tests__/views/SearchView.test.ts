import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia } from 'pinia'
import SearchView from '@/views/SearchView.vue'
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

const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
}))

function mountView() {
  return mount(SearchView, {
    global: {
      plugins: [createPinia()],
      stubs: {
        PageHeader: true,
        RouterLink: { template: '<a><slot /></a>' },
        SearchBar: {
          template: '<input data-testid="search-bar" :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
          props: ['modelValue'],
          emits: ['update:modelValue'],
        },
      },
    },
  })
}

describe('SearchView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(taskService.list).mockResolvedValue(makeQueryResult([]))
    vi.mocked(noteService.list).mockResolvedValue(makeQueryResult([]))
    vi.mocked(rawinputService.list).mockResolvedValue(makeQueryResult([]))
  })

  it('shows initial state message before searching', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('Type at least 2 characters to search')
    wrapper.unmount()
  })

  it('shows results from the inbox, tasks and notes, marking archived ones', async () => {
    vi.mocked(taskService.list).mockResolvedValue(
      makeQueryResult([makeTask({ title: 'Old boiler', archivedAt: new Date().toISOString() })]),
    )
    vi.mocked(noteService.list).mockResolvedValue(makeQueryResult([makeNote({ content: 'Boiler manual' })]))
    vi.mocked(rawinputService.list).mockResolvedValue(
      makeQueryResult([makeRawInput({ rawContent: 'boiler is leaking' })]),
    )

    const wrapper = mountView()
    await wrapper.find('[data-testid="search-bar"]').setValue('boiler')
    await flushPromises()

    expect(wrapper.text()).toContain('Old boiler')
    expect(wrapper.text()).toContain('Archived')
    expect(wrapper.text()).toContain('Boiler manual')
    expect(wrapper.text()).toContain('boiler is leaking')
    wrapper.unmount()
  })

  it('shows empty state when no results match', async () => {
    const wrapper = mountView()
    await wrapper.find('[data-testid="search-bar"]').setValue('nothing')
    await flushPromises()

    expect(wrapper.text()).toContain("No results found for 'nothing'")
    wrapper.unmount()
  })
})
