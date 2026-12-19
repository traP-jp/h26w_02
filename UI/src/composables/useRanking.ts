import { ref } from 'vue'

import { getRanking } from '../api/statistics'
import { getDemoRanking } from '../data/demoRanking'
import type { joke } from '../types/joke'
import type { RankingMetric, RankingParams } from '../types/statistics'

export function useRanking(useDemo = false) {
  const items = ref<joke[]>([])
  const nextCursor = ref<string | null>(null)
  const loading = ref(true)
  const loadingMore = ref(false)
  const error = ref<string | null>(null)
  const moreError = ref<string | null>(null)
  let metric: RankingMetric = 'w'
  let limit = 5
  let requestVersion = 0

  async function fetchRanking(params: RankingParams = {}) {
    const version = ++requestVersion
    metric = params.metric ?? 'w'
    limit = params.limit ?? 5
    items.value = []
    nextCursor.value = null
    loading.value = true
    loadingMore.value = false
    error.value = null
    moreError.value = null

    try {
      const query = { metric, limit }
      const page = useDemo ? getDemoRanking(query) : await getRanking(query)
      if (version !== requestVersion) return
      items.value = page.items
      nextCursor.value = page.nextCursor
    } catch {
      if (version === requestVersion) {
        error.value = 'ランキングを読み込めませんでした。'
      }
    } finally {
      if (version === requestVersion) loading.value = false
    }
  }

  async function loadMore() {
    if (!nextCursor.value || loading.value || loadingMore.value) return
    const version = requestVersion
    const cursor = nextCursor.value
    loadingMore.value = true
    moreError.value = null

    try {
      const query = { metric, limit, cursor }
      const page = useDemo ? getDemoRanking(query) : await getRanking(query)
      if (version !== requestVersion) return
      items.value = [...items.value, ...page.items]
      nextCursor.value = page.nextCursor
    } catch {
      if (version === requestVersion) {
        moreError.value = '続きのランキングを読み込めませんでした。'
      }
    } finally {
      if (version === requestVersion) loadingMore.value = false
    }
  }

  return {
    items,
    nextCursor,
    loading,
    loadingMore,
    error,
    moreError,
    fetchRanking,
    loadMore
  }
}
