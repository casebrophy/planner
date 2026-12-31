export interface Note {
  id: string
  contextId?: string
  taskId?: string
  content: string
  source: string
  rawInputId?: string
  createdAt: string
  updatedAt: string
  unconfirmed?: boolean
  archivedAt?: string
}

export interface NewNote {
  contextId?: string
  taskId?: string
  content: string
  source: string
}

export interface UpdateNote {
  contextId?: string
  taskId?: string
  content?: string
  source?: string
  archived?: boolean
}

export interface NoteFilter {
  contextId?: string
  taskId?: string
  source?: string
  search?: string
  includeArchived?: boolean
}
