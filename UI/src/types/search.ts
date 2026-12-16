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

// ※ レスポンスの形はバックエンドの openapi.yaml に合わせて調整してください
export type SearchResponse = {
  prompts: prompt[]
  jokes: joke[]
}
