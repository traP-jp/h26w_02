import { ref } from 'vue'

import { getAllJokes } from '../api/joke'
import { getDemoJokePage } from '../data/demoJokes'
import type { components } from '../types/openapi'

type Joke = components['schemas']['Joke']

export function useJokes(useDemo = false) {
  const items = ref<Joke[]>([])
  // undefined は初回、null は最後のページまで読み込み済み。
  const nextCursor = ref<string | null>()
  const loading = ref(false)
  const error = ref<string | null>(null)

  async function loadNextPage() {
    const cursor = nextCursor.value
    if (loading.value || cursor === null) return

    loading.value = true
    error.value = null

    try {
      const page = useDemo
        ? getDemoJokePage(cursor)
        : await getAllJokes({ cursor })
      items.value.push(...page.items)
      nextCursor.value = page.nextCursor
    } catch {
      error.value = '投稿を読み込めませんでした。'
    } finally {
      loading.value = false
    }
  }

  return { items, nextCursor, loading, error, loadNextPage }
}
