<script setup lang="ts">
import { computed, ref } from 'vue'
import { useInboxStore } from '@/stores/inboxStore'
import { useRecordingStore } from '@/stores/recordingStore'
import { useRecorder } from '@/composables/useRecorder'

const inboxStore = useInboxStore()
const recordingStore = useRecordingStore()
const { recording, starting, seconds, error, start, stop, cancel } = useRecorder((audio) =>
  recordingStore.add(audio),
)

const draft = ref('')
const saving = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)

const elapsed = computed(
  () => `${Math.floor(seconds.value / 60)}:${String(seconds.value % 60).padStart(2, '0')}`,
)

async function handleCapture() {
  const content = draft.value.trim()
  if (!content || saving.value) return
  saving.value = true
  try {
    await inboxStore.capture(content)
    draft.value = ''
  } catch {
    // The store shows the error. Keep the draft so the text isn't lost.
  } finally {
    saving.value = false
  }
}

function handleFiles(e: Event) {
  const input = e.target as HTMLInputElement
  for (const file of input.files ?? []) recordingStore.add(file)
  input.value = ''
}
</script>

<template>
  <div class="space-y-3">
    <div
      v-if="recording"
      class="flex items-center gap-3 bg-gray-900 border border-red-900 rounded-lg px-4 py-3"
    >
      <span class="shrink-0 w-3 h-3 rounded-full bg-red-500 animate-pulse" />
      <span
        class="text-sm text-gray-100 tabular-nums whitespace-nowrap"
        role="timer"
      >Recording {{ elapsed }}</span>
      <button
        class="ml-auto px-3 py-1.5 text-sm text-gray-300 bg-gray-800 hover:bg-gray-700 rounded-lg border border-gray-700 transition-colors"
        @click="cancel"
      >
        Discard
      </button>
      <button
        class="px-4 py-1.5 text-sm font-medium text-white bg-red-600 hover:bg-red-500 rounded-lg transition-colors"
        @click="stop"
      >
        Save
      </button>
    </div>

    <form
      v-else
      class="space-y-3"
      @submit.prevent="handleCapture"
    >
      <textarea
        v-model="draft"
        rows="2"
        aria-label="Add to the Inbox"
        placeholder="What's on your mind?"
        class="w-full bg-gray-900 border border-gray-800 text-gray-100 text-sm rounded-lg px-3 py-2 placeholder-gray-500 focus:outline-none focus:border-blue-500 resize-none"
        @keydown.enter.meta.prevent="handleCapture"
        @keydown.enter.ctrl.prevent="handleCapture"
      />
      <div class="flex gap-2">
        <button
          type="button"
          class="px-4 py-2 text-sm font-medium text-white bg-red-600 hover:bg-red-500 rounded-lg transition-colors disabled:opacity-40"
          :disabled="starting"
          @click="start"
        >
          Record
        </button>
        <button
          type="button"
          class="px-3 py-2 text-sm font-medium text-gray-300 bg-gray-800 hover:bg-gray-700 rounded-lg border border-gray-700 transition-colors"
          @click="fileInput?.click()"
        >
          Upload audio
        </button>
        <input
          ref="fileInput"
          type="file"
          accept="audio/*"
          multiple
          class="hidden"
          aria-label="Audio files"
          @change="handleFiles"
        >
        <button
          type="submit"
          class="ml-auto px-4 py-2 text-sm font-medium text-white bg-blue-600 hover:bg-blue-500 rounded-lg transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
          :disabled="saving || !draft.trim()"
        >
          Add
        </button>
      </div>
    </form>

    <p
      v-if="error"
      class="text-sm text-red-400"
    >
      {{ error }}
    </p>

    <div
      v-for="item in recordingStore.waiting"
      :key="item.id"
      class="flex items-center gap-3 bg-gray-800/60 border border-gray-700 rounded-lg px-4 py-2 text-sm text-gray-300"
    >
      <span class="flex-1">
        <template v-if="recordingStore.uploadingId === item.id">Uploading recording...</template>
        <template v-else-if="item.error">Recording not uploaded yet: {{ item.error }}. It's saved on this device.</template>
        <template v-else>Recording waiting to upload</template>
      </span>
      <template v-if="recordingStore.uploadingId !== item.id && item.error">
        <button
          class="shrink-0 font-medium text-blue-400 hover:text-blue-300 transition-colors"
          @click="recordingStore.upload(item)"
        >
          Try again
        </button>
        <button
          class="shrink-0 text-red-400 hover:text-red-300 transition-colors"
          @click="recordingStore.discard(item.id)"
        >
          Delete
        </button>
      </template>
    </div>
  </div>
</template>
