import { request } from './client'
import type { AskResult, SearchItem } from '@/types/search'

export const searchService = {
  // Tasks and notes nearest in meaning, whether or not they share words.
  async related(q: string, limit: number): Promise<SearchItem[]> {
    const res = await request<{ items: SearchItem[] }>('/api/v1/search/related', { params: { q, limit } })
    return res.items
  },

  async ask(question: string): Promise<AskResult> {
    return request<AskResult>('/api/v1/search/ask', { method: 'POST', body: { question } })
  },
}
