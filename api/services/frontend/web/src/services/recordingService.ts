import { request } from './client'
import type { Recording } from '@/types/rawinput'

const BASE_URL = import.meta.env.VITE_API_BASE_URL || ''

export const recordingService = {
  // The id is chosen here, so repeating an upload never makes a second item.
  async upload(id: string, audio: Blob): Promise<Recording> {
    return request<Recording>('/api/v1/recordings', { method: 'POST', params: { id }, body: audio })
  },

  async transcribe(id: string): Promise<Recording> {
    return request<Recording>(`/api/v1/recordings/${id}/transcribe`, { method: 'POST' })
  },

  audioUrl(id: string): string {
    return `${BASE_URL}/api/v1/recordings/${id}/audio`
  },
}
