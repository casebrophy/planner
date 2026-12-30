<script setup lang="ts">
import { computed } from 'vue'
import { storeToRefs } from 'pinia'
import { format } from 'date-fns'
import { useToday } from '@/composables/useToday'
import { useTaskDrawer } from '@/composables/useTaskDrawer'
import { useInboxStore } from '@/stores/inboxStore'
import PageHeader from '@/components/layout/PageHeader.vue'
import LoadingSpinner from '@/components/shared/LoadingSpinner.vue'
import EmptyState from '@/components/shared/EmptyState.vue'
import TaskCard from '@/components/tasks/TaskCard.vue'
import type { CalendarEvent } from '@/types'

const { open: openTask } = useTaskDrawer()
const { total: inboxTotal } = storeToRefs(useInboxStore())

const {
  loading,
  error,
  overdueTasks,
  dueTodayTasks,
  dueSoonTasks,
  undatedTasks,
  todayEvents,
  upcomingEvents,
  isEmpty,
  refresh,
} = useToday()

const eventSections = computed(() =>
  [
    { title: 'Events', showDay: false, events: todayEvents.value },
    { title: 'Coming up this week', showDay: true, events: upcomingEvents.value },
  ].filter((s) => s.events.length > 0),
)

const taskSections = computed(() =>
  [
    { title: 'Overdue', color: 'text-red-400', tasks: overdueTasks.value },
    { title: 'Due today', color: 'text-amber-400', tasks: dueTodayTasks.value },
    { title: 'Due this week', color: 'text-gray-300', tasks: dueSoonTasks.value },
    { title: 'No date yet', color: 'text-gray-300', tasks: undatedTasks.value },
  ].filter((s) => s.tasks.length > 0),
)

function eventTime(event: CalendarEvent, showDay: boolean): string {
  // All-day events carry a date, not a moment, so don't shift them to local time.
  const start = event.allDay ? new Date(`${event.startsAt.slice(0, 10)}T00:00`) : new Date(event.startsAt)
  const time = event.allDay ? 'All day' : format(start, 'h:mm a')
  return showDay ? `${format(start, 'EEE MMM d')} · ${time}` : time
}
</script>

<template>
  <div>
    <PageHeader
      title="Today"
      :subtitle="format(new Date(), 'EEEE, MMMM d')"
    >
      <template #actions>
        <button
          class="px-3 py-1.5 text-sm font-medium text-gray-300 bg-gray-800 hover:bg-gray-700 rounded-lg border border-gray-700 transition-colors"
          @click="refresh"
        >
          Refresh
        </button>
      </template>
    </PageHeader>

    <div class="p-6 space-y-6">
      <router-link
        v-if="inboxTotal > 0"
        to="/inbox"
        class="block bg-gray-800/60 border border-gray-700 hover:border-gray-600 rounded-lg px-4 py-3 text-sm text-gray-200 transition-colors"
      >
        {{ inboxTotal === 1 ? '1 item' : `${inboxTotal} items` }} waiting in the Inbox →
      </router-link>

      <p
        v-if="error"
        class="text-sm text-red-400"
      >
        Couldn't load everything: {{ error }}
      </p>

      <LoadingSpinner v-if="loading && isEmpty" />

      <EmptyState
        v-else-if="isEmpty && !error"
        title="All clear!"
        message="Nothing is due and nothing is scheduled."
      />

      <template v-else>
        <div
          v-for="section in eventSections"
          :key="section.title"
        >
          <h2 class="text-lg font-semibold text-blue-400 mb-3">
            {{ section.title }}
            <span class="text-sm font-normal text-gray-400 ml-2">{{ section.events.length }}</span>
          </h2>
          <div class="space-y-2">
            <div
              v-for="event in section.events"
              :key="event.id"
              class="bg-gray-900 border border-gray-800 rounded-lg px-4 py-3"
            >
              <p class="text-sm font-medium text-gray-100">
                {{ event.title }}
              </p>
              <p class="mt-0.5 text-xs text-gray-400">
                {{ eventTime(event, section.showDay) }}<span v-if="event.location"> · {{ event.location }}</span>
              </p>
            </div>
          </div>
        </div>

        <div
          v-for="section in taskSections"
          :key="section.title"
        >
          <h2
            class="text-lg font-semibold mb-3"
            :class="section.color"
          >
            {{ section.title }}
            <span class="text-sm font-normal text-gray-400 ml-2">{{ section.tasks.length }}</span>
          </h2>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
            <TaskCard
              v-for="task in section.tasks"
              :key="task.id"
              :task="task"
              @click="openTask"
              @status-change="refresh"
            />
          </div>
        </div>
      </template>
    </div>
  </div>
</template>
