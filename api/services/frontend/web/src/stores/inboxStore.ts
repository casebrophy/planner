import { defineStore } from 'pinia'
import { ref } from 'vue'
import { useToastStore } from './toastStore'
import { rawinputService } from '@/services/rawinputService'
import { recordingService } from '@/services/recordingService'
import type { RawInput, FileRequest, AcceptItem } from '@/types/rawinput'

export const useInboxStore = defineStore('inbox', () => {
  const items = ref<RawInput[]>([])
  const total = ref(0)
  const page = ref(1)
  const rowsPerPage = ref(50)
  const loading = ref(false)
  const lastDiscarded = ref<RawInput | null>(null)

  const toast = useToastStore()

  function fail(e: unknown, fallback: string) {
    toast.error(e instanceof Error ? e.message : fallback)
  }

  async function fetchList() {
    loading.value = true
    try {
      const result = await rawinputService.list({
        page: page.value,
        rows: rowsPerPage.value,
        status: 'inbox',
        orderBy: 'created_at,DESC',
      })
      items.value = result.items
      total.value = result.total
      // The last page can empty out as items are filed.
      if (result.items.length === 0 && result.total > 0 && page.value > 1) {
        await setPage(page.value - 1)
      }
    } catch (e) {
      fail(e, 'Failed to fetch the inbox')
    } finally {
      loading.value = false
    }
  }

  async function setPage(p: number) {
    page.value = p
    await fetchList()
  }

  function removeLocal(id: string) {
    const idx = items.value.findIndex((i) => i.id === id)
    if (idx === -1) return
    items.value.splice(idx, 1)
    total.value--
  }

  async function capture(content: string) {
    try {
      const item = await rawinputService.capture(content)
      items.value.unshift(item)
      total.value++
      return item
    } catch (e) {
      fail(e, 'Failed to save to the inbox')
      throw e
    }
  }

  function replaceLocal(item: RawInput) {
    const idx = items.value.findIndex((i) => i.id === item.id)
    if (idx !== -1) items.value[idx] = item
  }

  async function updateContent(id: string, content: string) {
    try {
      replaceLocal(await rawinputService.update(id, content))
    } catch (e) {
      fail(e, 'Failed to save the text')
      throw e
    }
  }

  async function transcribeAgain(item: RawInput) {
    if (!item.recording) return
    try {
      const { status, error } = await recordingService.transcribe(item.recording.id)
      replaceLocal({ ...item, recording: { ...item.recording, status, error } })
    } catch (e) {
      fail(e, 'Failed to start transcribing')
      throw e
    }
  }

  async function file(id: string, data: FileRequest) {
    try {
      const result = await rawinputService.file(id, data)
      if (!data.keep) removeLocal(id)
      toast.success(data.kind === 'task' ? 'Task created' : 'Note saved')
      return result
    } catch (e) {
      fail(e, 'Failed to file this item')
      throw e
    }
  }

  async function accept(id: string, items: AcceptItem[]) {
    try {
      const result = await rawinputService.accept(id, items)
      removeLocal(id)
      if (items.length === 1) {
        toast.success(items[0]!.kind === 'task' ? 'Task created' : 'Note saved')
      } else {
        toast.success(`${items.length} items saved`)
      }
      return result
    } catch (e) {
      fail(e, 'Failed to save these items')
      throw e
    }
  }

  async function suggestAgain(id: string) {
    try {
      replaceLocal(await rawinputService.suggest(id))
    } catch (e) {
      fail(e, 'Failed to try again')
      throw e
    }
  }

  async function discard(id: string) {
    try {
      lastDiscarded.value = await rawinputService.discard(id)
      removeLocal(id)
    } catch (e) {
      fail(e, 'Failed to delete this item')
      throw e
    }
  }

  async function undoDiscard() {
    if (!lastDiscarded.value) return
    try {
      await rawinputService.restore(lastDiscarded.value.id)
      lastDiscarded.value = null
      await fetchList()
    } catch (e) {
      fail(e, 'Failed to restore this item')
      throw e
    }
  }

  return {
    items,
    total,
    page,
    rowsPerPage,
    loading,
    lastDiscarded,
    fetchList,
    setPage,
    capture,
    updateContent,
    transcribeAgain,
    file,
    accept,
    suggestAgain,
    discard,
    undoDiscard,
  }
})
