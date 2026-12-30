<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useSearch } from '@/composables/useSearch'
import { useTaskDrawer } from '@/composables/useTaskDrawer'
import PageHeader from '@/components/layout/PageHeader.vue'
import SearchBar from '@/components/shared/SearchBar.vue'
import LoadingSpinner from '@/components/shared/LoadingSpinner.vue'
import EmptyState from '@/components/shared/EmptyState.vue'
import TaskCard from '@/components/tasks/TaskCard.vue'
import NoteCard from '@/components/notes/NoteCard.vue'

const { query, loading, hasSearched, tasks, notes, inboxItems, totals, totalResults, search } = useSearch()
const router = useRouter()
const { open: openTask } = useTaskDrawer()

function openNote(id: string) {
  router.push({ name: 'note-detail', params: { id } })
}
</script>

<template>
  <div>
    <PageHeader
      title="Search"
      subtitle="Tasks, notes and the Inbox, including archived items"
    />

    <div class="p-6 space-y-6">
      <SearchBar
        v-model="query"
        placeholder="Search everything..."
      />

      <LoadingSpinner v-if="loading && !hasSearched" />

      <div
        v-else-if="!hasSearched"
        class="text-center py-12"
      >
        <p class="text-gray-500 text-sm">
          Type at least 2 characters to search
        </p>
      </div>

      <EmptyState
        v-else-if="totalResults === 0"
        title="No results found"
        :message="`No results found for '${query}'`"
      />

      <div
        v-else
        class="space-y-6"
      >
        <!-- Inbox section -->
        <div v-if="inboxItems.length > 0">
          <h2 class="text-lg font-semibold text-gray-100 mb-3">
            Inbox
            <span class="text-sm text-gray-500 font-normal ml-2">{{ totals.inbox }}</span>
          </h2>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
            <router-link
              v-for="item in inboxItems"
              :key="item.id"
              to="/inbox"
              class="block bg-gray-900 border border-gray-800 rounded-lg p-4 hover:border-gray-700 transition-colors"
            >
              <p class="text-sm text-gray-100 line-clamp-3">
                {{ item.rawContent }}
              </p>
            </router-link>
          </div>
        </div>

        <!-- Tasks section -->
        <div v-if="tasks.length > 0">
          <h2 class="text-lg font-semibold text-gray-100 mb-3">
            Tasks
            <span class="text-sm text-gray-500 font-normal ml-2">{{ totals.tasks }}</span>
          </h2>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
            <TaskCard
              v-for="task in tasks"
              :key="task.id"
              :task="task"
              @click="openTask"
              @status-change="search"
            />
          </div>
        </div>

        <!-- Notes section -->
        <div v-if="notes.length > 0">
          <h2 class="text-lg font-semibold text-gray-100 mb-3">
            Notes
            <span class="text-sm text-gray-500 font-normal ml-2">{{ totals.notes }}</span>
          </h2>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
            <NoteCard
              v-for="note in notes"
              :key="note.id"
              :note="note"
              @click="openNote"
            />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
