<script setup lang="ts">
import { ref, watch } from 'vue'
import { rawinputService } from '@/services/rawinputService'
import RecordingPlayer from './RecordingPlayer.vue'
import type { Recording } from '@/types/rawinput'

// Plays the recording a task or note was made from, if there is one.
const props = defineProps<{
  rawInputId?: string
}>()

const recording = ref<Recording | null>(null)

watch(
  () => props.rawInputId,
  async (id) => {
    recording.value = null
    if (!id) return
    try {
      const item = await rawinputService.getById(id)
      if (props.rawInputId === id) recording.value = item.recording ?? null
    } catch {
      // The task or note is still useful without its recording.
    }
  },
  { immediate: true },
)
</script>

<template>
  <div
    v-if="recording"
    class="mt-4"
  >
    <h3 class="text-sm font-medium text-gray-300 mb-2">
      Recording
    </h3>
    <RecordingPlayer
      :recording-id="recording.id"
      :duration-ms="recording.durationMs"
    />
  </div>
</template>
