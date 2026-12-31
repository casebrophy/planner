import { ref, watch, type Ref } from 'vue'
import { searchService } from '@/services/searchService'
import { ApiError } from '@/types/errors'
import type { AskResult } from '@/types/search'

const MIN_LENGTH = 2

// Asks the server to answer the query from the user's tasks and notes. The answer
// belongs to the question asked and is dropped once the query changes.
export function useAsk(query: Ref<string>) {
  const asking = ref(false)
  const result = ref<AskResult | null>(null)
  const errorMessage = ref('')

  let latest = 0
  let asked = ''

  function reset() {
    latest++
    asked = ''
    asking.value = false
    result.value = null
    errorMessage.value = ''
  }

  async function ask() {
    const question = query.value.trim()
    if (question.length < MIN_LENGTH || (asking.value && question === asked)) return

    reset()
    const current = latest
    asked = question
    asking.value = true
    try {
      const answer = await searchService.ask(question)
      if (current === latest) result.value = answer
    } catch (e) {
      if (current !== latest) return
      errorMessage.value =
        e instanceof ApiError && e.status === 503
          ? "Answering isn't available right now. Matching items are still listed below."
          : "Couldn't get an answer. Please try again."
    } finally {
      if (current === latest) asking.value = false
    }
  }

  watch(query, (value) => {
    if (value.trim() !== asked) reset()
  })

  return {
    asking,
    result,
    errorMessage,
    ask,
  }
}
