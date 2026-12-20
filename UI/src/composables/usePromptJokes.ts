import { ref } from 'vue'

import { ApiError } from '../api/client'
import { getJoke } from '../api/joke'
import { getPrompt } from '../api/prompt'
import { demoData } from '../config'
import type { components } from '../types/openapi'

type Prompt = components['schemas']['Prompt']
type Joke = components['schemas']['Joke']

export function usePromptJokes() {
  const prompt = ref<Prompt | null>(null)
  const jokes = ref<Joke[]>([])
  const loading = ref(true)
  const error = ref<string | null>(null)
  const nextCursor = ref<string | null>(null)
  const loadingMore = ref(false)
  const moreError = ref<string | null>(null)
  let requestVersion = 0
  let activePromptId = ''

  async function fetchPromptJokes(promptId: string) {
    const version = ++requestVersion
    activePromptId = promptId
    prompt.value = null
    jokes.value = []
    loading.value = true
    error.value = null
    nextCursor.value = null
    loadingMore.value = false
    moreError.value = null

    try {
      if (demoData) {
        const { demoJokes, demoPrompts } = await demoData
        if (version !== requestVersion) return
        const found = demoPrompts.find(item => item.id === promptId)
        if (!found) throw new ApiError(404, 'お題が見つかりません。')
        prompt.value = found
        jokes.value = demoJokes.filter(joke => joke.prompt.id === promptId)
      } else {
        const [found, page] = await Promise.all([
          getPrompt(promptId),
          getJoke(promptId)
        ])
        if (version !== requestVersion) return
        prompt.value = found
        jokes.value = page.items
        nextCursor.value = page.nextCursor
      }
    } catch (e) {
      if (version !== requestVersion) return
      error.value =
        e instanceof ApiError && e.status === 404
          ? 'お題が見つかりません。'
          : 'お題とボケを読み込めませんでした。'
    } finally {
      if (version === requestVersion) loading.value = false
    }
  }

  async function loadMoreJokes() {
    if (!nextCursor.value || loading.value || loadingMore.value) return
    const version = requestVersion
    const cursor = nextCursor.value
    loadingMore.value = true
    moreError.value = null

    try {
      const page = await getJoke(activePromptId, cursor)
      if (version !== requestVersion) return
      jokes.value = [...jokes.value, ...page.items]
      nextCursor.value = page.nextCursor
    } catch {
      if (version === requestVersion) {
        moreError.value = '続きのボケを読み込めませんでした。'
      }
    } finally {
      if (version === requestVersion) loadingMore.value = false
    }
  }

  return {
    prompt,
    jokes,
    loading,
    error,
    nextCursor,
    loadingMore,
    moreError,
    fetchPromptJokes,
    loadMoreJokes
  }
}
