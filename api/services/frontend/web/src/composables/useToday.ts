import { onMounted, computed, ref, watch } from 'vue'
import { addDays, format } from 'date-fns'
import { usePolling } from './usePolling'
import { useTaskDrawer } from './useTaskDrawer'
import { TaskStatus } from '@/types'
import { fetchAllPages } from '@/services/fetchAllPages'
import { taskService } from '@/services/taskService'
import { calendarEventService } from '@/services/calendarEventService'
import type { Task, CalendarEvent } from '@/types'

const UPCOMING_DAYS = 7
// How far back to look for events that started earlier and are still going.
const LOOKBACK_DAYS = 30

// All-day events carry a date, not a moment, so read the date as written.
function eventDay(event: CalendarEvent, iso: string): string {
  return event.allDay ? iso.slice(0, 10) : format(new Date(iso), 'yyyy-MM-dd')
}

export function useToday() {
  const tasks = ref<Task[]>([])
  const events = ref<CalendarEvent[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)
  const { isOpen: drawerOpen } = useTaskDrawer()

  function startOfToday(): Date {
    const d = new Date()
    d.setHours(0, 0, 0, 0)
    return d
  }

  function endOfToday(): Date {
    const d = new Date()
    d.setHours(23, 59, 59, 999)
    return d
  }

  const openTasks = computed(() =>
    tasks.value.filter((t) => t.status !== TaskStatus.Done && t.status !== TaskStatus.Dismissed),
  )

  const overdueTasks = computed(() =>
    openTasks.value.filter((t) => t.dueDate && new Date(t.dueDate) < startOfToday()),
  )

  const dueTodayTasks = computed(() => {
    const start = startOfToday()
    const end = endOfToday()
    return openTasks.value.filter((t) => {
      if (!t.dueDate) return false
      const due = new Date(t.dueDate)
      return due >= start && due <= end
    })
  })

  const dueSoonTasks = computed(() => {
    const end = endOfToday()
    const last = addDays(end, UPCOMING_DAYS)
    return openTasks.value.filter((t) => {
      if (!t.dueDate) return false
      const due = new Date(t.dueDate)
      return due > end && due <= last
    })
  })

  // Open tasks with no date would never come up on their own, so they are listed too.
  const undatedTasks = computed(() => openTasks.value.filter((t) => !t.dueDate))

  const sortedEvents = computed(() =>
    [...events.value].sort((a, b) => new Date(a.startsAt).getTime() - new Date(b.startsAt).getTime()),
  )

  const todayEvents = computed(() => {
    const today = format(new Date(), 'yyyy-MM-dd')
    return sortedEvents.value.filter((e) => eventDay(e, e.startsAt) <= today && eventDay(e, e.endsAt) >= today)
  })

  const upcomingEvents = computed(() => {
    const today = format(new Date(), 'yyyy-MM-dd')
    const last = format(addDays(new Date(), UPCOMING_DAYS), 'yyyy-MM-dd')
    return sortedEvents.value.filter((e) => eventDay(e, e.startsAt) > today && eventDay(e, e.startsAt) <= last)
  })

  const isEmpty = computed(
    () =>
      overdueTasks.value.length === 0 &&
      dueTodayTasks.value.length === 0 &&
      dueSoonTasks.value.length === 0 &&
      undatedTasks.value.length === 0 &&
      todayEvents.value.length === 0 &&
      upcomingEvents.value.length === 0,
  )

  async function load() {
    loading.value = true
    try {
      const [taskResult, eventResult] = await Promise.all([
        fetchAllPages(taskService, {
          filter: { excludeStatuses: [TaskStatus.Done, TaskStatus.Dismissed] },
        }),
        fetchAllPages(calendarEventService, {
          filter: {
            dateFrom: addDays(new Date(), -LOOKBACK_DAYS).toISOString(),
            dateTo: addDays(new Date(), LOOKBACK_DAYS).toISOString(),
          },
        }),
      ])
      tasks.value = taskResult.items
      events.value = eventResult.items
      error.value = null
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to load today'
    } finally {
      loading.value = false
    }
  }

  onMounted(load)
  usePolling(load)

  // Edits happen in the task drawer, so pick them up when it closes.
  watch(drawerOpen, (open) => {
    if (!open) load()
  })

  return {
    loading,
    error,
    overdueTasks,
    dueTodayTasks,
    dueSoonTasks,
    undatedTasks,
    todayEvents,
    upcomingEvents,
    isEmpty,
    refresh: load,
  }
}
