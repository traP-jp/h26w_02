import type { joke, jokeResponse, createJokeRequest } from '../types/joke'
import type { PaginationParams } from '../types/statistics'
import { apiGet, apiPost } from './client'

export async function getJoke(
  promptId: string,
  cursor?: string
): Promise<jokeResponse> {
  const query = cursor ? `?cursor=${encodeURIComponent(cursor)}` : ''
  return apiGet<jokeResponse>(
    `/prompts/${encodeURIComponent(promptId)}/jokes${query}`
  )
}

export async function getAllJokes({
  limit = 10,
  cursor
}: PaginationParams = {}): Promise<jokeResponse> {
  const params = new URLSearchParams({ limit: String(limit) })
  if (cursor) params.set('cursor', cursor)
  return apiGet<jokeResponse>(`/jokes?${params}`)
}

export async function postJoke(
  promptId: string,
  request: createJokeRequest
): Promise<joke> {
  return apiPost<joke, createJokeRequest>(
    `/prompts/${encodeURIComponent(promptId)}/jokes`,
    request
  )
}
