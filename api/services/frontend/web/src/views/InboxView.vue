<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { storeToRefs } from 'pinia'
import { useInboxStore } from '@/stores/inboxStore'
import { usePagination } from '@/composables/usePagination'
import PageHeader from '@/components/layout/PageHeader.vue'
import InboxCapture from '@/components/inbox/InboxCapture.vue'
import InboxItem from '@/components/inbox/InboxItem.vue'
import LoadingSpinner from '@/components/shared/LoadingSpinner.vue'
import EmptyState from '@/components/shared/EmptyState.vue'
import Pagination from '@/components/shared/Pagination.vue'
import type { AcceptItem, FileRequest, RawInput } from '@/types/rawinput'

const TRANSCRIBING_POLL_MS = 3000

const store = useInboxStore()
const { items, total, page, rowsPerPage, loading, lastDiscarded } = storeToRefs(store)
const pagination = usePagination(page, rowsPerPage, total)

const busyId = ref<string | null>(null)

// Items with text are read by the server, and the suggestion comes back later.
function isWaiting(i: RawInput) {
  return i.recording?.status === 'pending' || (!!i.rawContent && i.suggestion?.status === 'pending')
}

const subtitle = computed(() => (total.value === 1 ? '1 item to sort' : `${total.value} items to sort`))

onMounted(() => store.fetchList())

// Transcribing takes a moment, so look more often while something is on its way.
const timer = setInterval(() => {
  if (!document.hidden && items.value.some(isWaiting)) store.fetchList()
}, TRANSCRIBING_POLL_MS)
onUnmounted(() => clearInterval(timer))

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

function handleAccept(id: string, items: AcceptItem[]) {
  withBusy(id, () => store.accept(id, items))
}

function handleSuggest(id: string) {
  withBusy(id, () => store.suggestAgain(id))
}

function handleUpdate(id: string, content: string) {
  withBusy(id, () => store.updateContent(id, content))
}

function handleTranscribe(item: RawInput) {
  withBusy(item.id, () => store.transcribeAgain(item))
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
      <InboxCapture />

      <div
        v-if="lastDiscarded"
        class="flex items-center justify-between gap-3 bg-gray-800/60 border border-gray-700 rounded-lg px-4 py-2 text-sm text-gray-300"
      >
        <span class="truncate">Deleted {{ lastDiscarded.rawContent ? `"${lastDiscarded.rawContent}"` : 'a recording' }}</span>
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
        @accept="handleAccept(item.id, $event)"
        @suggest="handleSuggest(item.id)"
        @update="handleUpdate(item.id, $event)"
        @transcribe="handleTranscribe(item)"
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
