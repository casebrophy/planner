export interface SearchItem {
  kind: 'task' | 'note'
  id: string
  title: string
  snippet: string
  archived: boolean
  similarity: number
}

export interface AskResult {
  answer: string
  found: boolean
  sources: SearchItem[]
}
