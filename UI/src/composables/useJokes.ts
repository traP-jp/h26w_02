import { ref } from 'vue'

import { getAllJokes } from '../api/joke'
import { demoJokes } from '../data/demoJokes'
import type { components } from '../types/openapi'

type Joke = components['schemas']['Joke']

export function useJokes(useDemo = false) {
  const items = ref<Joke[]>([])
  const loading = ref(true)
  const error = ref<string | null>(null)

  async function fetchJokes() {
    loading.value = true
    error.value = null

    try {
      items.value = useDemo ? demoJokes : (await getAllJokes()).items
    } catch {
      error.value = '投稿を読み込めませんでした。'
    } finally {
      loading.value = false
    }
  }

  return { items, loading, error, fetchJokes }
}
