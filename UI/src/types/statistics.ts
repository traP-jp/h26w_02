import type { joke } from './joke'
import type { prompt } from './prompt'

export type SearchTargetType = 'all' | 'prompt' | 'joke'

export type SearchSort = 'totalStampCount' | 'wStampCount' | 'newest'

export type SearchParams = {
  q?: string
  type?: SearchTargetType
  minWStampCount?: number
  minTotalStampCount?: number
  sort?: SearchSort
}

export type SearchResponse = {
  items: Array<
    { type: 'prompt'; prompt: prompt } | { type: 'joke'; joke: joke }
  >
  nextCursor: string | null
}
