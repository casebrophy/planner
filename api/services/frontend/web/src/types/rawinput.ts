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

export interface FileResult {
  kind: 'task' | 'note'
  id: string
  rawInput: RawInput
}
