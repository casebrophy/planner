<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAsk } from '@/composables/useAsk'
import { useSearch } from '@/composables/useSearch'
import { useTaskDrawer } from '@/composables/useTaskDrawer'
import PageHeader from '@/components/layout/PageHeader.vue'
import SearchBar from '@/components/shared/SearchBar.vue'
import LoadingSpinner from '@/components/shared/LoadingSpinner.vue'
import EmptyState from '@/components/shared/EmptyState.vue'
import TaskCard from '@/components/tasks/TaskCard.vue'
import NoteCard from '@/components/notes/NoteCard.vue'
import SearchItemList from '@/components/search/SearchItemList.vue'
import type { SearchItem } from '@/types/search'

const { query, loading, hasSearched, tasks, notes, inboxItems, totals, totalResults, relatedItems, search } = useSearch()
const { asking, result, errorMessage, ask } = useAsk(query)
const router = useRouter()
const { open: openTask } = useTaskDrawer()

function openNote(id: string) {
  router.push({ name: 'note-detail', params: { id } })
}

function openItem(item: SearchItem) {
  if (item.kind === 'task') openTask(item.id)
  else openNote(item.id)
}

const searchBar = ref<InstanceType<typeof SearchBar> | null>(null)

function askNow() {
  // The query lags behind the typing, so catch it up first.
  searchBar.value?.flush?.()
  ask()
}

// "No results" would be wrong beside an answer or related items.
const nothingToShow = computed(
  () => totalResults.value === 0 && relatedItems.value.length === 0 && !asking.value && !result.value,
)
</script>

<template>
  <div>
    <PageHeader
      title="Search"
      subtitle="Tasks, notes and the Inbox, including archived items"
    />

    <div class="p-6 space-y-6">
      <div class="flex items-start gap-2">
        <SearchBar
          ref="searchBar"
          v-model="query"
          class="flex-1 min-w-0"
          placeholder="Search everything..."
          @submit="ask"
        />
        <button
          type="button"
          data-testid="ask-button"
          class="shrink-0 px-4 py-3 bg-blue-600 hover:bg-blue-500 text-white text-sm font-medium rounded-lg transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
          :disabled="asking"
          @click="askNow"
        >
          Ask
        </button>
      </div>

      <div
        v-if="asking"
        role="status"
        class="bg-gray-900 border border-gray-800 rounded-lg p-4 text-center"
      >
        <LoadingSpinner size="sm" />
        <p class="text-sm text-gray-400">
          Looking through your tasks and notes. This can take up to 30 seconds.
        </p>
      </div>

      <p
        v-else-if="errorMessage"
        role="alert"
        class="bg-gray-900 border border-amber-700/40 rounded-lg p-4 text-sm text-amber-400"
      >
        {{ errorMessage }}
      </p>

      <section
        v-else-if="result"
        data-testid="answer"
        class="space-y-3"
      >
        <div class="bg-gray-900 border border-blue-500/40 rounded-lg p-4">
          <p class="text-sm text-gray-100 whitespace-pre-line break-words">
            {{ result.answer }}
          </p>
        </div>
        <template v-if="result.sources.length > 0">
          <h2 class="text-sm font-semibold text-gray-400">
            Sources
          </h2>
          <SearchItemList
            :items="result.sources"
            @open="openItem"
          />
        </template>
      </section>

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
        v-else-if="nothingToShow"
        title="No results found"
        :message="`No results found for '${query}'`"
      />

      <div
        v-else-if="totalResults > 0"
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

      <div
        v-if="hasSearched && relatedItems.length > 0"
        data-testid="related"
      >
        <h2 class="text-lg font-semibold text-gray-100 mb-3">
          Related
          <span class="text-sm text-gray-500 font-normal ml-2">{{ relatedItems.length }}</span>
        </h2>
        <SearchItemList
          :items="relatedItems"
          @open="openItem"
        />
      </div>
    </div>
  </div>
</template>
