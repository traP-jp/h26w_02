import type { promptResponse } from '../types/prompt'
import type { PaginationParams } from '../types/statistics'
import { demoPrompts } from './demoJokes'

export function getDemoPromptPage({
  limit = 10,
  cursor
}: PaginationParams = {}): promptResponse {
  const sorted = [...demoPrompts].sort(
    (a, b) =>
      b.message.createdAt.localeCompare(a.message.createdAt) ||
      b.id.localeCompare(a.id)
  )
  const start = cursor ? Number(cursor) : 0
  const end = start + limit

  return {
    items: sorted.slice(start, end),
    nextCursor: end < sorted.length ? String(end) : null
  }
}
