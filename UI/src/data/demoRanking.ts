import type { jokeResponse } from '../types/joke'
import type { RankingParams } from '../types/statistics'
import { demoJokes } from './demoJokes'

export function getDemoRanking({
  metric = 'w',
  limit = 5,
  cursor
}: RankingParams = {}): jokeResponse {
  const count = (joke: (typeof demoJokes)[number]) =>
    metric === 'w' ? joke.wStampCount : joke.totalStampCount
  const ranked = [...demoJokes].sort(
    (a, b) =>
      count(b) - count(a) ||
      b.message.createdAt.localeCompare(a.message.createdAt) ||
      b.id.localeCompare(a.id)
  )
  const start = cursor ? Number(cursor) : 0
  const end = start + limit

  return {
    items: ranked.slice(start, end),
    nextCursor: end < ranked.length ? String(end) : null
  }
}
