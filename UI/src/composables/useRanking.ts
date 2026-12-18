import { ref } from 'vue'

import { ApiError } from '../api/client'
import { getRanking } from '../api/statistics'
import type { joke } from '../types/joke'
import type { RankingParams } from '../types/statistics'

export function useRanking() {
  const items = ref<joke[]>([])
  const nextCursor = ref<string | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  async function fetchRanking(params: RankingParams) {
    loading.value = true
    error.value = null

    try {
      const response = await getRanking(params)
      items.value = response.items
      nextCursor.value = response.nextCursor
    } catch (e) {
      if (e instanceof ApiError) {
        error.value = e.message
      } else {
        error.value = 'ランキングの読み込みに失敗しました'
      }
    } finally {
      loading.value = false
    }
  }

  return { items, loading, error, fetchRanking }
}
