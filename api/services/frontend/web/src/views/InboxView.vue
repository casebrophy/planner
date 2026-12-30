<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { storeToRefs } from 'pinia'
import { useInboxStore } from '@/stores/inboxStore'
import { usePagination } from '@/composables/usePagination'
import PageHeader from '@/components/layout/PageHeader.vue'
import InboxItem from '@/components/inbox/InboxItem.vue'
import LoadingSpinner from '@/components/shared/LoadingSpinner.vue'
import EmptyState from '@/components/shared/EmptyState.vue'
import Pagination from '@/components/shared/Pagination.vue'
import type { FileRequest } from '@/types/rawinput'

const store = useInboxStore()
const { items, total, page, rowsPerPage, loading, lastDiscarded } = storeToRefs(store)
const pagination = usePagination(page, rowsPerPage, total)

const draft = ref('')
const saving = ref(false)
const busyId = ref<string | null>(null)

const subtitle = computed(() => (total.value === 1 ? '1 item to sort' : `${total.value} items to sort`))

onMounted(() => store.fetchList())

async function handleCapture() {
  const content = draft.value.trim()
  if (!content || saving.value) return
  saving.value = true
  try {
    await store.capture(content)
    draft.value = ''
  } catch {
    // The store shows the error. Keep the draft so the text isn't lost.
  } finally {
    saving.value = false
  }
}

async function withBusy(id: string, fn: () => Promise<unknown>) {
  busyId.value = id
  try {
    await fn()
  } catch {
    // The store shows the error.
  } finally {
    busyId.value = null
  }
}

function handleFile(id: string, data: FileRequest) {
  withBusy(id, () => store.file(id, data))
}

function handleDiscard(id: string) {
  withBusy(id, () => store.discard(id))
}

async function handleUndo() {
  await store.undoDiscard().catch(() => {})
}
</script>

<template>
  <div>
    <PageHeader
      title="Inbox"
      :subtitle="subtitle"
    />

    <div class="p-6 space-y-4 max-w-3xl">
      <form
        class="flex items-end gap-3"
        @submit.prevent="handleCapture"
      >
        <textarea
          v-model="draft"
          rows="2"
          aria-label="Add to the Inbox"
          placeholder="What's on your mind?"
          class="flex-1 bg-gray-900 border border-gray-800 text-gray-100 text-sm rounded-lg px-3 py-2 placeholder-gray-500 focus:outline-none focus:border-blue-500 resize-none"
          @keydown.enter.meta.prevent="handleCapture"
          @keydown.enter.ctrl.prevent="handleCapture"
        />
        <button
          type="submit"
          class="px-4 py-2 text-sm font-medium text-white bg-blue-600 hover:bg-blue-500 rounded-lg transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
          :disabled="saving || !draft.trim()"
        >
          Add
        </button>
      </form>

      <div
        v-if="lastDiscarded"
        class="flex items-center justify-between gap-3 bg-gray-800/60 border border-gray-700 rounded-lg px-4 py-2 text-sm text-gray-300"
      >
        <span class="truncate">Deleted "{{ lastDiscarded.rawContent }}"</span>
        <button
          class="shrink-0 font-medium text-blue-400 hover:text-blue-300 transition-colors"
          @click="handleUndo"
        >
          Undo
        </button>
      </div>

      <LoadingSpinner v-if="loading && items.length === 0" />

      <EmptyState
        v-else-if="items.length === 0"
        title="Inbox is empty"
        message="Everything you capture lands here first"
      />

      <InboxItem
        v-for="item in items"
        :key="item.id"
        :item="item"
        :busy="busyId === item.id"
        @file="handleFile(item.id, $event)"
        @discard="handleDiscard(item.id)"
      />

      <Pagination
        v-if="pagination.totalPages.value > 1"
        :page="page"
        :total-pages="pagination.totalPages.value"
        :has-next="pagination.hasNextPage.value"
        :has-prev="pagination.hasPrevPage.value"
        @next="store.setPage(page + 1)"
        @prev="store.setPage(page - 1)"
      />
    </div>
  </div>
</template>
