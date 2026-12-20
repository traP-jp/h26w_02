import type { joke } from './joke'
import type { components, operations } from './openapi'
import type { prompt } from './prompt'

export type PaginationParams = {
  limit?: number
  cursor?: string
}

export type SearchParams = PaginationParams & {
  q: string
}

export type SearchHit =
  | { type: 'prompt'; prompt: prompt }
  | { type: 'joke'; joke: joke }

export type SearchResponse = {
  items: SearchHit[]
  nextCursor: string | null
}

export type SearchOrder = components['parameters']['SearchOrder']
export type SearchPromptsSort = NonNullable<
  operations['searchPrompts']['parameters']['query']
>['sort']
export type SearchJokesSort = NonNullable<
  operations['searchJokes']['parameters']['query']
>['sort']

export type PostSearchParams = PaginationParams & {
  q?: string
  authorId?: string
  from?: string
  to?: string
  order?: SearchOrder
}

export type SearchPromptsParams = PostSearchParams & {
  anonymous?: boolean
  sort?: SearchPromptsSort
}

export type SearchJokesParams = PostSearchParams & {
  promptId?: string
  minWStampCount?: number
  minTotalStampCount?: number
  sort?: SearchJokesSort
}

export type RankingMetric = 'w' | 'total'

export type RankingParams = PaginationParams & {
  metric?: RankingMetric
}
