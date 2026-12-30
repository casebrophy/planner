import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { nextTick } from 'vue'
import { createPinia } from 'pinia'
import { createRouter, createMemoryHistory } from 'vue-router'
import TodayView from '@/views/TodayView.vue'
import { makeTask, makeQueryResult } from '../helpers/testFactories'
import { TaskStatus } from '@/types'
import type { Task, CalendarEvent, QueryResult } from '@/types'

vi.mock('@/stores/toastStore', () => ({
  useToastStore: () => ({ success: vi.fn(), error: vi.fn() }),
}))

vi.mock('@/services/fetchAllPages', () => ({
  fetchAllPages: vi.fn(),
}))

import { fetchAllPages } from '@/services/fetchAllPages'
import { calendarEventService } from '@/services/calendarEventService'
import { useInboxStore } from '@/stores/inboxStore'

function yesterday(): string {
  const d = new Date()
  d.setDate(d.getDate() - 1)
  return d.toISOString()
}

function todayDate(): string {
  const d = new Date()
  d.setHours(12, 0, 0, 0)
  return d.toISOString()
}

async function mountView(
  taskData: QueryResult<Task> = makeQueryResult<Task>([]),
  events: CalendarEvent[] = [],
) {
  vi.mocked(fetchAllPages).mockImplementation((async (service: unknown) => {
    const items = service === calendarEventService ? events : taskData.items
    return { items, total: items.length }
  }) as unknown as typeof fetchAllPages)

  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'today', component: TodayView },
      { path: '/inbox', name: 'inbox', component: { template: '<div />' } },
      { path: '/tasks/:id', name: 'task-detail', component: { template: '<div />' } },
    ],
  })
  await router.push('/')
  await router.isReady()

  const wrapper = mount(TodayView, {
    global: {
      plugins: [createPinia(), router],
    },
  })

  return { wrapper, router }
}

describe('TodayView', () => {
  it('shows loading spinner initially', async () => {
    vi.mocked(fetchAllPages).mockReturnValue(new Promise(() => {}))

    const router = createRouter({
      history: createMemoryHistory(),
      routes: [
        { path: '/', name: 'today', component: TodayView },
        { path: '/inbox', name: 'inbox', component: { template: '<div />' } },
        { path: '/tasks/:id', name: 'task-detail', component: { template: '<div />' } },
      ],
    })
    await router.push('/')
    await router.isReady()

    const wrapper = mount(TodayView, {
      global: { plugins: [createPinia(), router] },
    })

    await nextTick()

    // LoadingSpinner renders an svg with animate-spin class
    expect(wrapper.find('.animate-spin').exists()).toBe(true)
    wrapper.unmount()
  })

  it('shows empty state when no tasks', async () => {
    const { wrapper } = await mountView()
    await flushPromises()

    expect(wrapper.findComponent({ name: 'EmptyState' }).exists()).toBe(true)
    expect(wrapper.text()).toContain('All clear!')
    wrapper.unmount()
  })

  it('renders overdue section when overdue tasks exist', async () => {
    const overdueTask = makeTask({ status: TaskStatus.Open, dueDate: yesterday(), title: 'Overdue Task' })
    const { wrapper } = await mountView(makeQueryResult([overdueTask]))
    await flushPromises()

    expect(wrapper.text()).toContain('Overdue')
    expect(wrapper.text()).toContain('Overdue Task')
    wrapper.unmount()
  })

  it('renders due today section', async () => {
    const todayTask = makeTask({ status: TaskStatus.Open, dueDate: todayDate(), title: 'Today Task' })
    const { wrapper } = await mountView(makeQueryResult([todayTask]))
    await flushPromises()

    expect(wrapper.text()).toContain('Due today')
    expect(wrapper.text()).toContain('Today Task')
    wrapper.unmount()
  })

  it('renders open tasks with no date', async () => {
    const task = makeTask({ status: TaskStatus.Blocked, title: 'Someday Task', dueDate: undefined })
    const { wrapper } = await mountView(makeQueryResult([task]))
    await flushPromises()

    expect(wrapper.text()).toContain('No date yet')
    expect(wrapper.text()).toContain('Someday Task')
    wrapper.unmount()
  })

  it('renders events with an all-day event on its own date', async () => {
    const now = new Date()
    const day = [now.getFullYear(), now.getMonth() + 1, now.getDate()].map((n) => String(n).padStart(2, '0')).join('-')
    const event: CalendarEvent = {
      id: 'event-1',
      title: 'Holiday',
      description: '',
      startsAt: `${day}T00:00:00Z`,
      endsAt: `${day}T23:59:59Z`,
      allDay: true,
      createdAt: now.toISOString(),
      updatedAt: now.toISOString(),
    }
    const { wrapper } = await mountView(makeQueryResult<Task>([]), [event])
    await flushPromises()

    expect(wrapper.text()).toContain('Holiday')
    expect(wrapper.text()).toContain('All day')
    wrapper.unmount()
  })

  it('points to the inbox when something is waiting', async () => {
    const { wrapper } = await mountView()
    useInboxStore().total = 3
    await flushPromises()

    expect(wrapper.text()).toContain('3 items waiting in the Inbox')
    wrapper.unmount()
  })

  it('shows an error rather than all clear when loading fails', async () => {
    const { wrapper } = await mountView()
    vi.mocked(fetchAllPages).mockRejectedValue(new Error('offline'))
    await wrapper.find('button').trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('offline')
    expect(wrapper.text()).not.toContain('All clear!')
    wrapper.unmount()
  })
})
