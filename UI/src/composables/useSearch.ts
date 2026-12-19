import { onScopeDispose, ref, shallowRef } from 'vue'

import { search, searchJokes, searchPrompts } from '../api/statistics'
import type {
  SearchHit,
  SearchJokesParams,
  SearchParams,
  SearchPromptsParams,
  SearchResponse
} from '../types/statistics'

type SearchQuery =
  | { target: 'all'; params: SearchParams }
  | { target: 'prompts'; params: SearchPromptsParams }
  | { target: 'jokes'; params: SearchJokesParams }

async function fetchPage(
  query: SearchQuery,
  cursor: string | undefined,
  signal: AbortSignal
): Promise<SearchResponse> {
  switch (query.target) {
    case 'all':
      return search({ ...query.params, cursor }, { signal })
    case 'prompts': {
      const page = await searchPrompts({ ...query.params, cursor }, { signal })
      return {
        items: page.items.map(prompt => ({ type: 'prompt', prompt })),
        nextCursor: page.nextCursor
      }
    }
    case 'jokes': {
      const page = await searchJokes({ ...query.params, cursor }, { signal })
      return {
        items: page.items.map(joke => ({ type: 'joke', joke })),
        nextCursor: page.nextCursor
      }
    }
  }
}

export function useSearch() {
  // 入力欄を編集中でも「もっと見る」には直前に検索した条件を使う。
  const submitted = shallowRef<SearchQuery>()
  const results = ref<SearchHit[]>([])
  const nextCursor = ref<string | null>(null)
  const loading = ref(false)
  const error = ref('')
  let controller: AbortController | undefined

  onScopeDispose(() => controller?.abort())

  function startSearch(query?: SearchQuery) {
    controller?.abort()
    submitted.value = query
    results.value = []
    nextCursor.value = null
    loading.value = false
    error.value = ''
    if (query) void loadPage()
  }

  async function loadPage() {
    if (!submitted.value || loading.value) return
    controller = new AbortController()
    const { signal } = controller
    loading.value = true
    error.value = ''
    try {
      const page = await fetchPage(
        submitted.value,
        nextCursor.value ?? undefined,
        signal
      )
      if (signal.aborted) return
      results.value.push(...page.items)
      nextCursor.value = page.nextCursor
    } catch {
      if (!signal.aborted) error.value = '検索結果を読み込めませんでした。'
    } finally {
      if (!signal.aborted) loading.value = false
    }
  }

  return {
    submitted,
    results,
    nextCursor,
    loading,
    error,
    startSearch,
    loadPage
  }
}
