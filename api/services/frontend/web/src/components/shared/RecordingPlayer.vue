<script setup lang="ts">
import { computed } from 'vue'
import { recordingService } from '@/services/recordingService'

const props = defineProps<{
  recordingId: string
  durationMs?: number
}>()

// The server swaps in a copy that shows its length and can be skipped through. The
// duration arrives with it, so a new address makes the browser fetch that copy.
const src = computed(() => {
  const url = recordingService.audioUrl(props.recordingId)
  return props.durationMs ? `${url}?v=${props.durationMs}` : url
})
</script>

<template>
  <audio
    :src="src"
    controls
    preload="metadata"
    aria-label="Recording"
    class="w-full h-10 [color-scheme:dark]"
  />
</template>
