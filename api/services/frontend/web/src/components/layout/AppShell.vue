<script setup lang="ts">
import AppSidebar from './AppSidebar.vue'
import MobileTabBar from './MobileTabBar.vue'
import DrawerPanel from '@/components/shared/DrawerPanel.vue'
import TaskDetailPanel from '@/components/tasks/TaskDetailPanel.vue'
import { useTaskDrawer } from '@/composables/useTaskDrawer'
import { ref, onMounted } from 'vue'
import { useMediaQuery } from '@/composables/useMediaQuery'
import { usePolling } from '@/composables/usePolling'
import { useInboxStore } from '@/stores/inboxStore'
import { useRecordingStore } from '@/stores/recordingStore'

const collapsed = ref(false)
const isMobile = useMediaQuery('(max-width: 767px)')
const { isOpen: drawerOpen, taskId: drawerTaskId, close: closeDrawer } = useTaskDrawer()
const inboxStore = useInboxStore()
const recordingStore = useRecordingStore()

onMounted(() => {
  const saved = localStorage.getItem('sidebar-collapsed')
  if (saved !== null) collapsed.value = saved === 'true'
  inboxStore.fetchList()
  recordingStore.load()
})

// Keeps the inbox and its count fresh on every screen, and sends recordings that
// could not be uploaded before.
usePolling(() => {
  inboxStore.fetchList()
  recordingStore.flush()
})

function toggleSidebar() {
  collapsed.value = !collapsed.value
  localStorage.setItem('sidebar-collapsed', String(collapsed.value))
}
</script>

<template>
  <div class="flex flex-col h-dvh bg-gray-950">
    <AppSidebar
      v-if="!isMobile"
      :collapsed="collapsed"
      @toggle="toggleSidebar"
    />

    <main
      class="flex-1 overflow-auto transition-[margin] duration-200"
      :class="isMobile ? '' : (collapsed ? 'ml-16' : 'ml-60')"
    >
      <router-view :key="($route.params.id as string | undefined) ?? $route.path" />
    </main>

    <MobileTabBar v-if="isMobile" />

    <!-- Global task detail drawer -->
    <DrawerPanel
      :open="drawerOpen"
      title="Task Detail"
      @close="closeDrawer"
    >
      <TaskDetailPanel
        v-if="drawerTaskId"
        :key="drawerTaskId"
        :task-id="drawerTaskId"
        @close="closeDrawer"
      />
    </DrawerPanel>
  </div>
</template>
