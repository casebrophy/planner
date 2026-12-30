import { describe, it, expect, beforeEach, vi } from 'vitest'
import { createPinia } from 'pinia'
import { mount, flushPromises } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { useToday } from '@/composables/useToday'
import { makeTask } from '../helpers/testFactories'
import { TaskStatus } from '@/types'
import type { CalendarEvent, Task } from '@/types'
import { fetchAllPages } from '@/services/fetchAllPages'
import { calendarEventService } from '@/services/calendarEventService'

vi.mock('@/stores/toastStore', () => ({
  useToastStore: () => ({ success: vi.fn(), error: vi.fn() }),
}))

vi.mock('@/services/fetchAllPages', () => ({
  fetchAllPages: vi.fn(),
}))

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

function tomorrow(): string {
  const d = new Date()
  d.setDate(d.getDate() + 1)
  return d.toISOString()
}

function at(dayOffset: number, hour = 12): string {
  const d = new Date()
  d.setDate(d.getDate() + dayOffset)
  d.setHours(hour, 0, 0, 0)
  return d.toISOString()
}

function makeEvent(overrides: Partial<CalendarEvent>): CalendarEvent {
  return {
    id: 'event-1',
    title: 'Dentist',
    description: '',
    startsAt: at(0),
    endsAt: at(0, 13),
    allDay: false,
    createdAt: at(0),
    updatedAt: at(0),
    ...overrides,
  }
}

function mockData(tasks: Task[], events: CalendarEvent[] = []) {
  vi.mocked(fetchAllPages).mockImplementation((async (service: unknown) => {
    const items = service === calendarEventService ? events : tasks
    return { items, total: items.length }
  }) as unknown as typeof fetchAllPages)
}

describe('useToday', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('overdueTasks filters correctly', async () => {
    const overdueTask = makeTask({ status: TaskStatus.Open, dueDate: yesterday() })
    const doneTask = makeTask({ status: TaskStatus.Done, dueDate: yesterday() })
    const futureTask = makeTask({ status: TaskStatus.Open, dueDate: tomorrow() })
    mockData([overdueTask, doneTask, futureTask])

    const { result, wrapper } = withSetup(() => useToday())
    await flushPromises()

    expect(result.overdueTasks.value).toHaveLength(1)
    expect(result.overdueTasks.value[0]!.id).toBe(overdueTask.id)

    wrapper.unmount()
  })

  it('dueTodayTasks filters correctly', async () => {
    const todayTask = makeTask({ status: TaskStatus.Open, dueDate: todayDate() })
    const pastTask = makeTask({ status: TaskStatus.Open, dueDate: yesterday() })
    mockData([todayTask, pastTask])

    const { result, wrapper } = withSetup(() => useToday())
    await flushPromises()

    expect(result.dueTodayTasks.value).toHaveLength(1)
    expect(result.dueTodayTasks.value[0]!.id).toBe(todayTask.id)

    wrapper.unmount()
  })

  it('lists open tasks with no date and tasks due this week', async () => {
    const undated = makeTask({ status: TaskStatus.Blocked, dueDate: undefined })
    const soon = makeTask({ status: TaskStatus.Open, dueDate: tomorrow() })
    const later = makeTask({ status: TaskStatus.Open, dueDate: at(20) })
    mockData([undated, soon, later])

    const { result, wrapper } = withSetup(() => useToday())
    await flushPromises()

    expect(result.undatedTasks.value.map((t) => t.id)).toEqual([undated.id])
    expect(result.dueSoonTasks.value.map((t) => t.id)).toEqual([soon.id])

    wrapper.unmount()
  })

  it('splits events into today and the coming week', async () => {
    const ongoing = makeEvent({ id: 'ongoing', startsAt: at(-2), endsAt: at(1) })
    const today = makeEvent({ id: 'today' })
    const soon = makeEvent({ id: 'soon', startsAt: at(3), endsAt: at(3, 13) })
    const past = makeEvent({ id: 'past', startsAt: at(-3), endsAt: at(-3, 13) })
    const far = makeEvent({ id: 'far', startsAt: at(12), endsAt: at(12, 13) })
    mockData([], [far, soon, today, past, ongoing])

    const { result, wrapper } = withSetup(() => useToday())
    await flushPromises()

    expect(result.todayEvents.value.map((e) => e.id)).toEqual(['ongoing', 'today'])
    expect(result.upcomingEvents.value.map((e) => e.id)).toEqual(['soon'])

    wrapper.unmount()
  })

  it('reports a failed load instead of looking empty', async () => {
    vi.mocked(fetchAllPages).mockRejectedValue(new Error('offline'))

    const { result, wrapper } = withSetup(() => useToday())
    await flushPromises()

    expect(result.error.value).toBe('offline')
    expect(result.loading.value).toBe(false)

    wrapper.unmount()
  })

  it('cancelled tasks are excluded from overdue', async () => {
    const cancelledTask = makeTask({ status: TaskStatus.Dismissed, dueDate: yesterday() })
    mockData([cancelledTask])

    const { result, wrapper } = withSetup(() => useToday())
    await flushPromises()

    expect(result.overdueTasks.value).toHaveLength(0)

    wrapper.unmount()
  })
})
