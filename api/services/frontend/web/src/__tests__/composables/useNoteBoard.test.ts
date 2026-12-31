import { describe, it, expect, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { mount, flushPromises } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { useNoteBoard } from '@/composables/useNoteBoard'
import { useNoteStore } from '@/stores/noteStore'
import { noteService } from '@/services/noteService'
import { makeQueryResult } from '../helpers/testFactories'

vi.mock('@/stores/toastStore', () => ({
  useToastStore: () => ({ success: vi.fn(), error: vi.fn() }),
}))

vi.mock('@/services/noteService', () => ({ noteService: { list: vi.fn() } }))

describe('useNoteBoard', () => {
  it('shows every note after a task narrowed the shared store', async () => {
    vi.mocked(noteService.list).mockResolvedValue(makeQueryResult([]))
    const pinia = createPinia()
    setActivePinia(pinia)
    useNoteStore().setFilter({ taskId: 'task-1' })

    const wrapper = mount(
      defineComponent({
        setup() {
          useNoteBoard()
          return {}
        },
        template: '<div />',
      }),
      { global: { plugins: [pinia] } },
    )
    await flushPromises()

    expect(noteService.list).toHaveBeenCalledWith(expect.objectContaining({ filter: {} }))
    wrapper.unmount()
  })
})
