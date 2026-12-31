<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'
import { format } from 'date-fns'
import { dueDateToIso } from '@/helpers/dueDate'
import type { AcceptItem, Suggestion, SuggestedItem } from '@/types/rawinput'

const props = defineProps<{
  suggestion: Suggestion
  busy?: boolean
}>()

const emit = defineEmits<{
  accept: [items: AcceptItem[]]
  suggest: []
}>()

const MAX_TITLE = 100

// One row per suggested item. Edits live here until the items really change.
interface Row {
  kind: 'task' | 'note'
  title: string
  description: string
  dueDate: string
  content: string
  duplicateOf?: { id: string; title: string }
  checked: boolean
  editing: boolean
}

const uid = useId()
const rows = ref<Row[]>([])

function toRow(item: SuggestedItem): Row {
  return {
    kind: item.kind,
    title: item.title ?? '',
    description: item.description ?? '',
    dueDate: item.dueDate ?? '',
    content: item.content ?? '',
    duplicateOf: item.duplicateOf,
    // Something you may already have starts unticked.
    checked: !item.duplicateOf,
    editing: false,
  }
}

// Refetches send new objects with the same items. Only a real change starts the rows over.
const signature = computed(() => JSON.stringify(props.suggestion.items))
watch(
  signature,
  () => {
    rows.value = props.suggestion.items.map(toRow)
  },
  { immediate: true },
)

// Carries the text over: a note joins title and details, a task takes it back
// as a title when it is short, otherwise as details.
function setKind(row: Row, kind: 'task' | 'note') {
  if (row.kind === kind) return
  if (kind === 'note') {
    row.content = [row.title.trim(), row.description.trim()].filter(Boolean).join('\n')
  } else {
    const text = row.content.trim()
    const isShort = text.length <= MAX_TITLE && !text.includes('\n')
    row.title = isShort ? text : ''
    row.description = isShort ? '' : text
  }
  row.kind = kind
}

const ticked = computed(() => rows.value.filter((r) => r.checked))

const hasEmpty = computed(() =>
  ticked.value.some((r) => (r.kind === 'task' ? r.title.trim().length === 0 : r.content.trim().length === 0)),
)

const canAccept = computed(() => ticked.value.length > 0 && !hasEmpty.value && !props.busy)

const acceptLabel = computed(() => {
  const n = ticked.value.length
  const total = rows.value.length
  if (n === total) return total === 1 ? 'Accept' : 'Accept all'
  return `Accept ${n} of ${total}`
})

function formatDue(date: string) {
  return format(new Date(`${date}T00:00`), 'MMM d, yyyy')
}

function toRequest(row: Row): AcceptItem {
  if (row.kind === 'note') return { kind: 'note', content: row.content.trim() }
  return {
    kind: 'task',
    title: row.title.trim(),
    description: row.description.trim(),
    dueDate: dueDateToIso(row.dueDate),
  }
}

function accept() {
  if (!canAccept.value) return
  emit('accept', ticked.value.map(toRequest))
}
</script>

<template>
  <div>
    <p
      v-if="suggestion.status === 'pending'"
      class="text-sm text-gray-400 animate-pulse"
    >
      Reading...
    </p>

    <div
      v-else-if="suggestion.status === 'failed'"
      class="flex flex-wrap items-center gap-x-3 gap-y-1"
    >
      <p class="text-sm text-gray-400">
        No suggestion for this one.
      </p>
      <button
        type="button"
        class="text-xs font-medium text-blue-400 hover:text-blue-300 transition-colors disabled:opacity-40"
        :disabled="busy"
        @click="emit('suggest')"
      >
        Try again
      </button>
    </div>

    <div
      v-else
      class="space-y-3"
    >
      <h3 class="text-sm font-medium text-gray-300">
        Suggested
      </h3>

      <div
        v-for="(row, index) in rows"
        :key="index"
        class="flex items-start gap-3 pt-3 border-t border-gray-800"
      >
        <input
          :id="`${uid}-${index}-check`"
          v-model="row.checked"
          type="checkbox"
          class="mt-1 rounded bg-gray-800 border-gray-600"
          :aria-label="`Include suggestion ${index + 1}`"
        >

        <div class="min-w-0 flex-1">
          <template v-if="!row.editing">
            <div class="flex items-start gap-3">
              <div class="min-w-0 flex-1">
                <p class="text-xs text-gray-500">
                  {{ row.kind === 'task' ? 'Task' : 'Note' }}
                </p>
                <template v-if="row.kind === 'task'">
                  <p class="text-sm text-gray-100 break-words">
                    {{ row.title || 'No title' }}
                  </p>
                  <p
                    v-if="row.dueDate"
                    class="text-xs text-gray-400"
                  >
                    Due {{ formatDue(row.dueDate) }}
                  </p>
                  <p
                    v-if="row.description"
                    class="text-xs text-gray-500 whitespace-pre-wrap break-words"
                  >
                    {{ row.description }}
                  </p>
                </template>
                <p
                  v-else
                  class="text-sm text-gray-100 whitespace-pre-wrap break-words line-clamp-4"
                >
                  {{ row.content }}
                </p>
                <p
                  v-if="row.duplicateOf"
                  class="mt-1 text-xs text-amber-400"
                >
                  You may already have this: {{ row.duplicateOf.title }}
                </p>
              </div>
              <button
                type="button"
                class="shrink-0 text-xs font-medium text-blue-400 hover:text-blue-300 transition-colors disabled:opacity-40"
                :aria-label="`Edit suggestion ${index + 1}`"
                :disabled="busy"
                @click="row.editing = true"
              >
                Edit
              </button>
            </div>
          </template>

          <div
            v-else
            class="space-y-3"
          >
            <div class="flex items-center justify-between gap-3">
              <div
                role="group"
                :aria-label="`Kind for suggestion ${index + 1}`"
                class="inline-flex rounded-lg border border-gray-700 overflow-hidden"
              >
                <button
                  type="button"
                  :aria-pressed="row.kind === 'task'"
                  class="px-3 py-1 text-sm transition-colors"
                  :class="row.kind === 'task' ? 'bg-gray-700 text-gray-100' : 'bg-gray-800 text-gray-400 hover:text-gray-200'"
                  @click="setKind(row, 'task')"
                >
                  Task
                </button>
                <button
                  type="button"
                  :aria-pressed="row.kind === 'note'"
                  class="px-3 py-1 text-sm transition-colors"
                  :class="row.kind === 'note' ? 'bg-gray-700 text-gray-100' : 'bg-gray-800 text-gray-400 hover:text-gray-200'"
                  @click="setKind(row, 'note')"
                >
                  Note
                </button>
              </div>
              <button
                type="button"
                class="text-xs font-medium text-blue-400 hover:text-blue-300 transition-colors"
                @click="row.editing = false"
              >
                Done
              </button>
            </div>

            <template v-if="row.kind === 'task'">
              <div>
                <label
                  :for="`${uid}-${index}-title`"
                  class="block text-sm font-medium text-gray-300 mb-1"
                >Title</label>
                <input
                  :id="`${uid}-${index}-title`"
                  v-model="row.title"
                  type="text"
                  class="w-full bg-gray-800 border border-gray-700 text-gray-100 rounded-lg px-3 py-2 text-sm focus:outline-none focus:border-blue-500"
                  placeholder="What needs doing?"
                >
              </div>
              <div>
                <label
                  :for="`${uid}-${index}-details`"
                  class="block text-sm font-medium text-gray-300 mb-1"
                >Details</label>
                <textarea
                  :id="`${uid}-${index}-details`"
                  v-model="row.description"
                  rows="3"
                  class="w-full bg-gray-800 border border-gray-700 text-gray-100 rounded-lg px-3 py-2 text-sm focus:outline-none focus:border-blue-500 resize-none"
                />
              </div>
              <div>
                <label
                  :for="`${uid}-${index}-due`"
                  class="block text-sm font-medium text-gray-300 mb-1"
                >Due date</label>
                <input
                  :id="`${uid}-${index}-due`"
                  v-model="row.dueDate"
                  type="date"
                  class="bg-gray-800 border border-gray-700 text-gray-300 rounded-lg px-3 py-2 text-sm focus:outline-none focus:border-blue-500"
                >
              </div>
            </template>

            <div v-else>
              <label
                :for="`${uid}-${index}-note`"
                class="block text-sm font-medium text-gray-300 mb-1"
              >Note</label>
              <textarea
                :id="`${uid}-${index}-note`"
                v-model="row.content"
                rows="5"
                class="w-full bg-gray-800 border border-gray-700 text-gray-100 rounded-lg px-3 py-2 text-sm focus:outline-none focus:border-blue-500 resize-none"
              />
            </div>
          </div>
        </div>
      </div>

      <div class="flex justify-end">
        <button
          type="button"
          class="px-4 py-2 text-sm font-medium text-white bg-blue-600 hover:bg-blue-500 rounded-lg transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
          :disabled="!canAccept"
          @click="accept"
        >
          {{ acceptLabel }}
        </button>
      </div>
    </div>
  </div>
</template>
