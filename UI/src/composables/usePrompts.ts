import { ref } from 'vue'

import { getPrompts } from '../api/prompt'
import { getDemoPromptPage } from '../data/demoPrompts'
import type { prompt, promptResponse } from '../types/prompt'

const PAGE_SIZE = 10

export function usePrompts(useDemo = false) {
  const items = ref<prompt[]>([])
  const loading = ref(true)
  const error = ref<string | null>(null)
  const nextCursor = ref<string | null>(null)
  const loadingMore = ref(false)
  const moreError = ref<string | null>(null)
  let requestVersion = 0

  async function getPage(cursor?: string): Promise<promptResponse> {
    const query = { limit: PAGE_SIZE, cursor }
    return useDemo ? getDemoPromptPage(query) : getPrompts(query)
  }

  async function fetchPrompts() {
    const version = ++requestVersion
    items.value = []
    nextCursor.value = null
    loading.value = true
    loadingMore.value = false
    error.value = null
    moreError.value = null

    try {
      const page = await getPage()
      if (version !== requestVersion) return
      items.value = page.items
      nextCursor.value = page.nextCursor
    } catch {
      if (version === requestVersion)
        error.value = 'お題を読み込めませんでした。'
    } finally {
      if (version === requestVersion) loading.value = false
    }
  }

  async function loadMorePrompts() {
    if (!nextCursor.value || loading.value || loadingMore.value) return
    const version = requestVersion
    const cursor = nextCursor.value
    loadingMore.value = true
    moreError.value = null

    try {
      const page = await getPage(cursor)
      if (version !== requestVersion) return
      items.value = [...items.value, ...page.items]
      nextCursor.value = page.nextCursor
    } catch {
      if (version === requestVersion) {
        moreError.value = '続きのお題を読み込めませんでした。'
      }
    } finally {
      if (version === requestVersion) loadingMore.value = false
    }
  }

  return {
    items,
    loading,
    error,
    nextCursor,
    loadingMore,
    moreError,
    fetchPrompts,
    loadMorePrompts
  }
}
