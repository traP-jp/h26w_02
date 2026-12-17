import type { SearchParams, SearchResponse } from '../types/statistics'
import type { jokeResponse } from '../types/joke'
import { apiGet } from './client'

export async function search(
    query: SearchParams,
    options?: { signal?: AbortSignal }
  ): Promise<SearchResponse> {
  const params = new URLSearchParams()

  if (query.q !== undefined && query.q !== '') {
    params.set('q', query.q)
  }
  if (query.type !== undefined) {
    params.set('type', query.type)
  }
  if (query.minWStampCount !== undefined) {
    params.set('minWStampCount', String(query.minWStampCount))
  }
  if (query.minTotalStampCount !== undefined) {
    params.set('minTotalStampCount', String(query.minTotalStampCount))
  }
  if (query.sort !== undefined) {
    params.set('sort', query.sort)
  }

  const queryString = params.toString()
  const path = queryString ? `/search?${queryString}` : '/search'

  return apiGet<SearchResponse>(path, options)
}

export async function getRanking(): Promise<jokeResponse> {
  return apiGet<jokeResponse>(`/rankings`)
}