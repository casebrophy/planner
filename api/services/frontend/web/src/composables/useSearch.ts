import { ref, computed, watch } from 'vue'
import { useTaskDrawer } from './useTaskDrawer'
import { useToastStore } from '@/stores/toastStore'
import { taskService } from '@/services/taskService'
import { noteService } from '@/services/noteService'
import { rawinputService } from '@/services/rawinputService'
import { searchService } from '@/services/searchService'
import type { Task, Note } from '@/types'
import type { RawInput } from '@/types/rawinput'
import type { SearchItem } from '@/types/search'

const MIN_LENGTH = 2
const MAX_RESULTS = 50
const MAX_RELATED = 10

// Searches on the server so that archived items and anything beyond the first
// page of a list are found too.
export function useSearch() {
  const query = ref('')
  const loading = ref(false)
  const hasSearched = ref(false)

  const tasks = ref<Task[]>([])
  const notes = ref<Note[]>([])
  const inboxItems = ref<RawInput[]>([])
  const totals = ref({ tasks: 0, notes: 0, inbox: 0 })
  const related = ref<SearchItem[]>([])

  const toast = useToastStore()
  const { isOpen: drawerOpen } = useTaskDrawer()

  const totalResults = computed(() => totals.value.tasks + totals.value.notes + totals.value.inbox)

  // Items found by meaning that the text results don't already show.
  const relatedItems = computed(() => {
    const shown = new Set([...tasks.value, ...notes.value].map((item) => item.id))
    return related.value.filter((item) => !shown.has(item.id))
  })

  let latest = 0
  let relatedTerm = ''

  // Kept apart from the text search, which must not wait for it or fail with it.
  async function searchRelated(term: string, current: number) {
    let items: SearchItem[] = []
    try {
      items = await searchService.related(term, MAX_RELATED)
    } catch {
      // Related items are an extra. The text results stand on their own.
    }
    if (current === latest) related.value = items
  }

  async function search() {
    const term = query.value.trim()
    const current = ++latest
    if (term !== relatedTerm) related.value = []
    relatedTerm = term
    if (term.length < MIN_LENGTH) {
      hasSearched.value = false
      loading.value = false
      return
    }

    loading.value = true
    searchRelated(term, current)
    try {
      const filter = { search: term, includeArchived: true }
      const [taskResult, noteResult, inboxResult] = await Promise.all([
        taskService.list({ page: 1, rows: MAX_RESULTS, filter }),
        noteService.list({ page: 1, rows: MAX_RESULTS, filter }),
        rawinputService.list({ page: 1, rows: MAX_RESULTS, status: 'inbox', search: term }),
      ])
      // A slower, older search must not overwrite a newer one.
      if (current !== latest) return
      tasks.value = taskResult.items
      notes.value = noteResult.items
      inboxItems.value = inboxResult.items
      totals.value = { tasks: taskResult.total, notes: noteResult.total, inbox: inboxResult.total }
      hasSearched.value = true
    } catch (e) {
      if (current === latest) toast.error(e instanceof Error ? e.message : 'Search failed')
    } finally {
      if (current === latest) loading.value = false
    }
  }

  // SearchBar already waits for a pause in typing.
  watch(query, search)

  // Edits happen in the task drawer, so pick them up when it closes.
  watch(drawerOpen, (open) => {
    if (!open) search()
  })

  return {
    query,
    loading,
    hasSearched,
    tasks,
    notes,
    inboxItems,
    totals,
    totalResults,
    relatedItems,
    search,
  }
}
