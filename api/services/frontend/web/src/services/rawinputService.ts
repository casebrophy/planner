import { request } from './client'
import { createCRUDService } from './createCRUDService'
import type { RawInput, FileRequest, FileResult, AcceptItem, AcceptResult } from '@/types/rawinput'
import type { QueryResult } from '@/types/query'

interface RawInputListParams {
  page?: number
  rows?: number
  status?: string
  sourceType?: string
  orderBy?: string
  search?: string
}

type NewRawInput = { sourceType: string; rawContent: string }
type UpdateRawInput = Record<string, never>
type RawInputFilter = { status?: string; sourceType?: string }

const crud = createCRUDService<RawInput, NewRawInput, UpdateRawInput, RawInputFilter>({
  basePath: '/api/v1/raw-inputs',
  mapFilter: (f) => ({
    status: f.status,
    source_type: f.sourceType,
  }),
})

export const rawinputService = {
  ...crud,

  async list(params: RawInputListParams = {}): Promise<QueryResult<RawInput>> {
    const queryParams: Record<string, string> = {}
    if (params.page) queryParams.page = String(params.page)
    if (params.rows) queryParams.rows = String(params.rows)
    if (params.status) queryParams.status = params.status
    if (params.sourceType) queryParams.source_type = params.sourceType
    if (params.orderBy) queryParams.orderBy = params.orderBy
    if (params.search) queryParams.search = params.search

    const res = await request<{ items: RawInput[]; total: number; page: number; rowsPerPage: number }>(
      '/api/v1/raw-inputs',
      { params: queryParams },
    )
    return { items: res.items, total: res.total, page: res.page, rowsPerPage: res.rowsPerPage }
  },

  async reprocess(id: string): Promise<RawInput> {
    return request<RawInput>(`/api/v1/raw-inputs/${id}/reprocess`, { method: 'POST' })
  },

  async capture(content: string): Promise<RawInput> {
    return request<RawInput>('/api/v1/raw-inputs', { method: 'POST', body: { content } })
  },

  async update(id: string, content: string): Promise<RawInput> {
    return request<RawInput>(`/api/v1/raw-inputs/${id}`, { method: 'PUT', body: { content } })
  },

  async file(id: string, data: FileRequest): Promise<FileResult> {
    return request<FileResult>(`/api/v1/raw-inputs/${id}/file`, { method: 'POST', body: data })
  },

  async accept(id: string, items: AcceptItem[]): Promise<AcceptResult> {
    return request<AcceptResult>(`/api/v1/raw-inputs/${id}/accept`, { method: 'POST', body: { items } })
  },

  async suggest(id: string): Promise<RawInput> {
    return request<RawInput>(`/api/v1/raw-inputs/${id}/suggest`, { method: 'POST' })
  },

  async discard(id: string): Promise<RawInput> {
    return request<RawInput>(`/api/v1/raw-inputs/${id}/discard`, { method: 'POST' })
  },

  async restore(id: string): Promise<RawInput> {
    return request<RawInput>(`/api/v1/raw-inputs/${id}/restore`, { method: 'POST' })
  },
}
