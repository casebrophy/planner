export interface StepResult {
  status: 'completed' | 'failed' | 'skipped'
  detail?: Record<string, unknown>
}

export interface PipelineResult {
  sanitize?: StepResult
  extraction?: StepResult
  contextMatch?: StepResult
  tasks?: StepResult
  events?: StepResult
  notes?: StepResult
}

export interface RawInput {
  id: string
  sourceType: string
  status: string
  rawContent: string
  processedAt?: string
  error?: string
  retryCount: number
  nextRetryAt?: string
  maxRetries: number
  result?: PipelineResult
  createdAt: string
  recording?: Recording
  // Absent when the suggestion feature is off.
  suggestion?: Suggestion
}

export interface Suggestion {
  status: 'pending' | 'done' | 'failed'
  items: SuggestedItem[]
}

// One task or note the server read out of an inbox item. Tasks use title,
// description and dueDate (YYYY-MM-DD, local date). Notes use content.
export interface SuggestedItem {
  kind: 'task' | 'note'
  title?: string
  description?: string
  dueDate?: string
  content?: string
  duplicateOf?: { id: string; title: string }
}

export interface Recording {
  id: string
  status: 'pending' | 'done' | 'failed'
  error?: string
  durationMs?: number
}

// What an inbox item becomes. Title, description and dueDate are for tasks,
// content is for notes. With keep, the item also stays in the inbox.
export interface FileRequest {
  kind: 'task' | 'note'
  title?: string
  description?: string
  dueDate?: string
  content?: string
  keep?: boolean
}

// What one suggested row becomes when accepted. Same as FileRequest, without keep.
export type AcceptItem = Omit<FileRequest, 'keep'>

export interface AcceptResult {
  items: { kind: 'task' | 'note'; id: string }[]
  rawInput: RawInput
}

export interface FileResult {
  kind: 'task' | 'note'
  id: string
  rawInput: RawInput
}
