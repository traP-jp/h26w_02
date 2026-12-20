import type { prompt, promptResponse, createPostRequest } from '../types/prompt'
import type { PaginationParams } from '../types/statistics'
import { apiGet, apiPost } from './client'

export function getCurrentPrompt() {
  return apiGet<prompt | undefined>('/prompts/current')
}

export async function getPrompt(promptId: string): Promise<prompt> {
  return apiGet<prompt>(`/prompts/${promptId}`)
}
export async function getPrompts({
  limit,
  cursor
}: PaginationParams = {}): Promise<promptResponse> {
  const params = new URLSearchParams()
  if (limit !== undefined) params.set('limit', String(limit))
  if (cursor) params.set('cursor', cursor)
  const query = params.size ? `?${params}` : ''
  return apiGet<promptResponse>(`/prompts${query}`)
}

export async function postPrompts(request: createPostRequest): Promise<prompt> {
  const formData = new FormData()
  if (request.body !== undefined) {
    formData.append('body', request.body)
  }
  if (request.image !== undefined) {
    formData.append('image', request.image)
  }
  if (request.anonymous !== undefined) {
    formData.append('anonymous', String(request.anonymous))
  }

  return apiPost<prompt, FormData>('/prompts', formData)
}
