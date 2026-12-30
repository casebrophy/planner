<script setup lang="ts">
import { computed, ref } from 'vue'
import { formatDistanceToNow } from 'date-fns'
import type { RawInput, FileRequest } from '@/types/rawinput'

const props = defineProps<{
  item: RawInput
  busy?: boolean
}>()

const emit = defineEmits<{
  file: [data: FileRequest]
  discard: []
}>()

const MAX_TITLE = 100

const mode = ref<'task' | 'note' | null>(null)
const title = ref('')
const description = ref('')
const dueDate = ref('')
const content = ref('')
const keep = ref(false)

const timeLabel = computed(() =>
  formatDistanceToNow(new Date(props.item.createdAt), { addSuffix: true })
)

const isValid = computed(() =>
  mode.value === 'task' ? title.value.trim().length > 0 : content.value.trim().length > 0
)

function open(kind: 'task' | 'note') {
  const text = props.item.rawContent.trim()
  const isShort = text.length <= MAX_TITLE && !text.includes('\n')
  mode.value = kind
  title.value = isShort ? text : ''
  description.value = isShort ? '' : text
  content.value = text
  dueDate.value = ''
  keep.value = false
}

function submit() {
  if (!mode.value || !isValid.value) return
  if (mode.value === 'task') {
    emit('file', {
      kind: 'task',
      title: title.value.trim(),
      description: description.value.trim(),
      // A date without a time is due at the end of that day.
      dueDate: dueDate.value ? new Date(`${dueDate.value}T23:59`).toISOString() : undefined,
      keep: keep.value,
    })
  } else {
    emit('file', { kind: 'note', content: content.value.trim(), keep: keep.value })
  }
  if (keep.value) mode.value = null
}
</script>

<template>
  <div class="bg-gray-900 border border-gray-800 rounded-lg p-4">
    <p class="text-sm text-gray-100 whitespace-pre-wrap break-words">
      {{ item.rawContent }}
    </p>
    <p class="mt-2 text-xs text-gray-500">
      {{ item.sourceType === 'manual' ? 'typed' : item.sourceType }} · {{ timeLabel }}
    </p>

    <div
      v-if="!mode"
      class="mt-3 flex flex-wrap gap-2"
    >
      <button
        class="px-3 py-1.5 text-sm font-medium text-white bg-blue-600 hover:bg-blue-500 rounded-lg transition-colors disabled:opacity-40"
        :disabled="busy"
        @click="open('task')"
      >
        Make task
      </button>
      <button
        class="px-3 py-1.5 text-sm font-medium text-gray-300 bg-gray-800 hover:bg-gray-700 rounded-lg border border-gray-700 transition-colors disabled:opacity-40"
        :disabled="busy"
        @click="open('note')"
      >
        Keep note
      </button>
      <button
        class="ml-auto px-3 py-1.5 text-sm text-red-400 bg-gray-800 hover:bg-gray-700 rounded-lg transition-colors disabled:opacity-40"
        :disabled="busy"
        @click="emit('discard')"
      >
        Delete
      </button>
    </div>

    <form
      v-else
      class="mt-4 pt-4 border-t border-gray-800 space-y-4"
      @submit.prevent="submit"
    >
      <template v-if="mode === 'task'">
        <div>
          <label class="block text-sm font-medium text-gray-300 mb-1">Title</label>
          <input
            v-model="title"
            type="text"
            class="w-full bg-gray-800 border border-gray-700 text-gray-100 rounded-lg px-3 py-2 text-sm focus:outline-none focus:border-blue-500"
            placeholder="What needs doing?"
          >
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-300 mb-1">Details</label>
          <textarea
            v-model="description"
            rows="3"
            class="w-full bg-gray-800 border border-gray-700 text-gray-100 rounded-lg px-3 py-2 text-sm focus:outline-none focus:border-blue-500 resize-none"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-300 mb-1">Due date</label>
          <input
            v-model="dueDate"
            type="date"
            class="bg-gray-800 border border-gray-700 text-gray-300 rounded-lg px-3 py-2 text-sm focus:outline-none focus:border-blue-500"
          >
        </div>
      </template>

      <div v-else>
        <label class="block text-sm font-medium text-gray-300 mb-1">Note</label>
        <textarea
          v-model="content"
          rows="5"
          class="w-full bg-gray-800 border border-gray-700 text-gray-100 rounded-lg px-3 py-2 text-sm focus:outline-none focus:border-blue-500 resize-none"
        />
      </div>

      <label class="flex items-center gap-2 text-sm text-gray-300 cursor-pointer">
        <input
          v-model="keep"
          type="checkbox"
          class="rounded bg-gray-800 border-gray-600"
        >
        There's more in this one, leave it in the Inbox
      </label>

      <div class="flex justify-end gap-3">
        <button
          type="button"
          class="px-4 py-2 text-sm font-medium text-gray-300 bg-gray-800 hover:bg-gray-700 rounded-lg transition-colors"
          @click="mode = null"
        >
          Cancel
        </button>
        <button
          type="submit"
          class="px-4 py-2 text-sm font-medium text-white bg-blue-600 hover:bg-blue-500 rounded-lg transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
          :disabled="busy || !isValid"
        >
          {{ mode === 'task' ? 'Create Task' : 'Save Note' }}
        </button>
      </div>
    </form>
  </div>
</template>
