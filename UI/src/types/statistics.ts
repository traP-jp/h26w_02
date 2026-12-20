import type { joke } from './joke'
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

export type SearchPromptsParams = PaginationParams & {
  q?: string
  authorId?: string
  anonymous?: boolean
}

export type SearchJokesSort = 'newest' | 'wStampCount' | 'totalStampCount'

export type SearchJokesParams = PaginationParams & {
  q?: string
  authorId?: string
  promptId?: string
  minWStampCount?: number
  minTotalStampCount?: number
  sort?: SearchJokesSort
}

export type RankingMetric = 'w' | 'total'

export type RankingParams = PaginationParams & {
  metric?: RankingMetric
}
