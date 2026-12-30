<script setup lang="ts">
import { useRoute } from 'vue-router'
import { useInboxStore } from '@/stores/inboxStore'
import { navItems } from '@/config/navigation'

defineProps<{
  collapsed: boolean
}>()

const emit = defineEmits<{
  toggle: []
}>()

const route = useRoute()
const inboxStore = useInboxStore()

function isActive(path: string): boolean {
  return route.path.startsWith(path)
}
</script>

<template>
  <aside
    class="fixed left-0 top-0 z-40 h-full bg-gray-900 border-r border-gray-800 flex flex-col transition-all duration-200"
    :class="collapsed ? 'w-16' : 'w-60'"
  >
    <!-- Header -->
    <div class="flex items-center h-14 px-4 border-b border-gray-800">
      <button
        class="text-gray-400 hover:text-gray-100 transition-colors"
        aria-label="Toggle sidebar"
        @click="emit('toggle')"
      >
        <svg
          class="w-5 h-5"
          fill="none"
          stroke="currentColor"
          viewBox="0 0 24 24"
        >
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            stroke-width="2"
            d="M4 6h16M4 12h16M4 18h16"
          />
        </svg>
      </button>
      <span
        v-if="!collapsed"
        class="ml-3 text-lg font-semibold text-gray-100"
      >Planner</span>
    </div>

    <!-- Navigation -->
    <nav class="flex-1 py-4 space-y-1 px-2">
      <router-link
        v-for="item in navItems"
        :key="item.path"
        :to="item.path"
        class="flex items-center px-3 py-2.5 rounded-lg text-sm font-medium transition-colors"
        :class="[
          isActive(item.path)
            ? 'bg-gray-800 text-gray-100'
            : 'text-gray-400 hover:text-gray-100 hover:bg-gray-800/50'
        ]"
      >
        <svg
          class="w-5 h-5 shrink-0"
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
        <span
          v-if="!collapsed"
          class="ml-3"
        >{{ item.name }}</span>
        <span
          v-if="!collapsed && item.path === '/inbox' && inboxStore.total > 0"
          class="ml-auto bg-blue-600 text-white text-xs font-bold px-1.5 py-0.5 rounded-full"
        >
          {{ inboxStore.total }}
        </span>
      </router-link>
    </nav>
  </aside>
</template>
