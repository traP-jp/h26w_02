import type { jokeResponse } from '../types/joke'
import type { promptResponse } from '../types/prompt'
import type {
  PaginationParams,
  PostSearchParams,
  RankingParams,
  SearchJokesParams,
  SearchParams,
  SearchPromptsParams,
  SearchResponse
} from '../types/statistics'
import { apiGet } from './client'

function setPaginationParams(params: URLSearchParams, query: PaginationParams) {
  if (query.limit !== undefined) {
    params.set('limit', String(query.limit))
  }
  if (query.cursor !== undefined && query.cursor !== '') {
    params.set('cursor', query.cursor)
  }
}

function postSearchParams(query: PostSearchParams) {
  const params = new URLSearchParams()
  for (const key of ['q', 'authorId', 'from', 'to'] as const) {
    const value = query[key]
    if (value) params.set(key, value)
  }
  return params
}

function withQuery(path: string, params: URLSearchParams): string {
  const queryString = params.toString()
  return queryString ? `${path}?${queryString}` : path
}

export async function search(
  query: SearchParams,
  options?: { signal?: AbortSignal }
): Promise<SearchResponse> {
  const params = new URLSearchParams()
  params.set('q', query.q)
  setPaginationParams(params, query)

  return apiGet<SearchResponse>(withQuery('/search', params), options)
}

export async function searchPrompts(
  query: SearchPromptsParams = {},
  options?: { signal?: AbortSignal }
): Promise<promptResponse> {
  const params = postSearchParams(query)
  if (query.anonymous !== undefined) {
    params.set('anonymous', String(query.anonymous))
  }
  setPaginationParams(params, query)

  return apiGet<promptResponse>(withQuery('/search/prompts', params), options)
}

export async function searchJokes(
  query: SearchJokesParams = {},
  options?: { signal?: AbortSignal }
): Promise<jokeResponse> {
  const params = postSearchParams(query)
  if (query.promptId !== undefined && query.promptId !== '') {
    params.set('promptId', query.promptId)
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
  setPaginationParams(params, query)

  return apiGet<jokeResponse>(withQuery('/search/jokes', params), options)
}

export async function getRanking(
  query: RankingParams = {},
  options?: { signal?: AbortSignal }
): Promise<jokeResponse> {
  const params = new URLSearchParams()

  if (query.metric !== undefined) {
    params.set('metric', query.metric)
  }
  setPaginationParams(params, query)

  return apiGet<jokeResponse>(withQuery('/rankings', params), options)
}
