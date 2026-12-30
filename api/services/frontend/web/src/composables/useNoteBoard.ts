import { onMounted, computed, toRef } from 'vue'
import { useNoteStore } from '@/stores/noteStore'
import { storeToRefs } from 'pinia'
import { usePagination } from './usePagination'
import { usePolling } from './usePolling'
import type { NoteFilter, NewNote } from '@/types'

export function useNoteBoard() {
  const store = useNoteStore()
  const { items, total, page, rowsPerPage, loading, error, orderBy, hasActiveFilter } =
    storeToRefs(store)

  const pagination = usePagination(page, rowsPerPage, total)

  function setFilter(f: NoteFilter) {
    store.setFilter(f)
    store.fetchList(true)
  }

  function setOrder(o: string) {
    store.setOrder(o)
    store.fetchList(true)
  }

  function setPage(p: number) {
    store.setPage(p)
    store.fetchList(true)
  }

  async function create(data: NewNote) {
    const note = await store.create(data)
    store.fetchList(true)
    return note
  }

  function refresh() {
    store.fetchList(true)
  }

  onMounted(() => {
    // The task drawer narrows this shared store to one task's notes. Undo that here.
    if (store.filter.taskId) store.setFilter({})
    store.fetchList()
  })

  usePolling(() => store.fetchList(true))

  const isEmpty = computed(() => !loading.value && items.value.length === 0)

  return {
    notes: items,
    total,
    page,
    rowsPerPage,
    loading,
    error,
    filter: toRef(store, 'filter'),
    orderBy,
    hasActiveFilter,
    pagination,
    isEmpty,
    create,
    setFilter,
    setOrder,
    setPage,
    refresh,
  }
}
