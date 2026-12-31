<script setup lang="ts">
import { computed, ref } from 'vue'
import { formatDistanceToNow } from 'date-fns'
import RecordingPlayer from '@/components/shared/RecordingPlayer.vue'
import InboxSuggestion from '@/components/inbox/InboxSuggestion.vue'
import { dueDateToIso } from '@/helpers/dueDate'
import type { RawInput, FileRequest, AcceptItem } from '@/types/rawinput'

const props = defineProps<{
  item: RawInput
  busy?: boolean
}>()

const emit = defineEmits<{
  file: [data: FileRequest]
  accept: [items: AcceptItem[]]
  suggest: []
  update: [content: string]
  transcribe: []
  discard: []
}>()

const MAX_TITLE = 100

const mode = ref<'task' | 'note' | 'text' | null>(null)
const title = ref('')
const description = ref('')
const dueDate = ref('')
const content = ref('')
const keep = ref(false)

// The server's reading of the text, when it has one.
const suggestion = computed(() => (props.item.rawContent ? props.item.suggestion : undefined))
const suggestionShown = computed(
  () => suggestion.value?.status === 'done' && suggestion.value.items.length > 0,
)

const timeLabel = computed(() =>
  formatDistanceToNow(new Date(props.item.createdAt), { addSuffix: true })
)

const sourceLabel = computed(() => {
  if (props.item.recording) return 'recorded'
  return props.item.sourceType === 'manual' ? 'typed' : props.item.sourceType
})

// A failed recording only has a duration if its audio could be read.
const isPlayable = computed(
  () => props.item.recording?.status !== 'failed' || props.item.recording.durationMs !== undefined
)

// Running the same audio again only helps when there is no text yet.
const canTranscribeAgain = computed(
  () => props.item.recording && props.item.recording.status !== 'pending' && !props.item.rawContent
)

const isValid = computed(() =>
  mode.value === 'task' ? title.value.trim().length > 0 : content.value.trim().length > 0
)

function open(kind: 'task' | 'note' | 'text') {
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
  if (mode.value === 'text') {
    emit('update', content.value.trim())
    mode.value = null
    return
  }
  if (mode.value === 'task') {
    emit('file', {
      kind: 'task',
      title: title.value.trim(),
      description: description.value.trim(),
      // A date without a time is due at the end of that day.
      dueDate: dueDateToIso(dueDate.value),
      keep: keep.value,
    })
  } else {
    emit('file', { kind: 'note', content: content.value.trim(), keep: keep.value })
  }
  if (keep.value) mode.value = null
}
</script>

<template>
  <div
    data-testid="inbox-item"
    class="bg-gray-900 border border-gray-800 rounded-lg p-4"
  >
    <p
      v-if="item.rawContent"
      class="text-sm text-gray-100 whitespace-pre-wrap break-words"
    >
      {{ item.rawContent }}
    </p>
    <p
      v-if="item.recording?.status === 'pending'"
      class="text-sm text-gray-400 animate-pulse"
    >
      Transcribing...
    </p>
    <p
      v-else-if="item.recording?.status === 'failed'"
      class="text-sm text-amber-400"
    >
      {{ item.recording.error }}<template v-if="isPlayable">
        The recording is saved.
      </template>
    </p>
    <p
      v-else-if="item.recording && !item.rawContent"
      class="text-sm text-gray-400"
    >
      No speech was found in this recording.
    </p>

    <RecordingPlayer
      v-if="item.recording && isPlayable"
      :recording-id="item.recording.id"
      :duration-ms="item.recording.durationMs"
      class="mt-3"
    />
    <p class="mt-2 text-xs text-gray-500">
      {{ sourceLabel }} · {{ timeLabel }}
    </p>

    <InboxSuggestion
      v-if="suggestion && (suggestion.status !== 'done' || suggestion.items.length > 0)"
      v-show="!mode || suggestion.status !== 'done'"
      :suggestion="suggestion"
      :busy="busy"
      class="mt-4"
      @accept="emit('accept', $event)"
      @suggest="emit('suggest')"
    />

    <div
      v-if="!mode"
      class="mt-3 flex flex-wrap gap-2"
    >
      <button
        class="px-3 py-1.5 text-sm font-medium rounded-lg transition-colors disabled:opacity-40"
        :class="suggestionShown ? 'text-gray-300 bg-gray-800 hover:bg-gray-700 border border-gray-700' : 'text-white bg-blue-600 hover:bg-blue-500'"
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
        class="px-3 py-1.5 text-sm font-medium text-gray-300 bg-gray-800 hover:bg-gray-700 rounded-lg border border-gray-700 transition-colors disabled:opacity-40"
        :disabled="busy"
        @click="open('text')"
      >
        {{ item.rawContent ? 'Edit' : 'Type it' }}
      </button>
      <button
        v-if="canTranscribeAgain"
        class="px-3 py-1.5 text-sm font-medium text-gray-300 bg-gray-800 hover:bg-gray-700 rounded-lg border border-gray-700 transition-colors disabled:opacity-40"
        :disabled="busy"
        @click="emit('transcribe')"
      >
        Transcribe again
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
        <label class="block text-sm font-medium text-gray-300 mb-1">{{ mode === 'text' ? 'Text' : 'Note' }}</label>
        <textarea
          v-model="content"
          rows="5"
          class="w-full bg-gray-800 border border-gray-700 text-gray-100 rounded-lg px-3 py-2 text-sm focus:outline-none focus:border-blue-500 resize-none"
        />
      </div>

      <label
        v-if="mode !== 'text'"
        class="flex items-center gap-2 text-sm text-gray-300 cursor-pointer"
      >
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
          {{ mode === 'task' ? 'Create Task' : mode === 'note' ? 'Save Note' : 'Save Text' }}
        </button>
      </div>
    </form>
  </div>
</template>
