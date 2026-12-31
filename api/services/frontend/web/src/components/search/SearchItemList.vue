<script setup lang="ts">
import type { SearchItem } from '@/types/search'

defineProps<{
  items: SearchItem[]
}>()

const emit = defineEmits<{
  open: [item: SearchItem]
}>()
</script>

<template>
  <ul class="grid grid-cols-1 md:grid-cols-2 gap-3">
    <li
      v-for="item in items"
      :key="item.id"
      class="min-w-0"
    >
      <button
        type="button"
        class="w-full h-full text-left bg-gray-900 border border-gray-800 rounded-lg p-4 hover:border-gray-700 transition-colors"
        @click="emit('open', item)"
      >
        <p class="text-sm text-gray-100 line-clamp-2 break-words">
          {{ item.kind === 'note' ? item.snippet || item.title : item.title }}
        </p>
        <p
          v-if="item.kind === 'task' && item.snippet"
          class="text-xs text-gray-400 mt-1 line-clamp-2 break-words"
        >
          {{ item.snippet }}
        </p>
        <span class="mt-2 flex items-center gap-3">
          <span class="text-xs text-gray-500">{{ item.kind === 'task' ? 'Task' : 'Note' }}</span>
          <span
            v-if="item.archived"
            class="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-gray-800 text-gray-400 border border-gray-700"
          >
            Archived
          </span>
        </span>
      </button>
    </li>
  </ul>
</template>
