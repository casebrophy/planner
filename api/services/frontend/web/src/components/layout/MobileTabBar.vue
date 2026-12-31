<script setup lang="ts">
import { useRoute } from 'vue-router'
import { useInboxStore } from '@/stores/inboxStore'
import { navItems } from '@/config/navigation'

const route = useRoute()
const inboxStore = useInboxStore()

function isActive(path: string): boolean {
  return route.path.startsWith(path)
}
</script>

<template>
  <nav class="flex shrink-0 bg-gray-900 border-t border-gray-800 pb-[env(safe-area-inset-bottom)]">
    <router-link
      v-for="item in navItems"
      :key="item.path"
      :to="item.path"
      class="relative flex-1 flex flex-col items-center gap-1 py-2 text-xs font-medium transition-colors"
      :class="isActive(item.path) ? 'text-blue-400' : 'text-gray-400 hover:text-gray-100'"
    >
      <svg
        class="w-6 h-6"
        fill="none"
        stroke="currentColor"
        viewBox="0 0 24 24"
      >
        <path
          stroke-linecap="round"
          stroke-linejoin="round"
          stroke-width="2"
          :d="item.icon"
        />
      </svg>
      {{ item.name }}
      <span
        v-if="item.path === '/inbox' && inboxStore.total > 0"
        class="absolute top-1 left-1/2 ml-2 bg-blue-600 text-white text-xs font-bold px-1.5 rounded-full"
      >
        {{ inboxStore.total }}
      </span>
    </router-link>
  </nav>
</template>
