import { onScopeDispose, ref, shallowRef } from 'vue'

import { searchJokes, searchPrompts } from '../api/statistics'
import { listUsersByName } from '../api/user'
import type {
  SearchHit,
  SearchJokesParams,
  SearchPromptsParams,
  SearchResponse
} from '../types/statistics'

type SearchQuery = { authorName?: string } & (
  | { target: 'prompts'; params: SearchPromptsParams }
  | { target: 'jokes'; params: SearchJokesParams }
)

async function fetchPage(
  query: SearchQuery,
  authorId: string | undefined,
  cursor: string | undefined,
  signal: AbortSignal
): Promise<SearchResponse> {
  switch (query.target) {
    case 'prompts': {
      const page = await searchPrompts(
        { ...query.params, authorId, cursor },
        { signal }
      )
      return {
        items: page.items.map(prompt => ({ type: 'prompt', prompt })),
        nextCursor: page.nextCursor
      }
    }
    case 'jokes': {
      const page = await searchJokes(
        { ...query.params, authorId, cursor },
        { signal }
      )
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
  let resolvedAuthorId: string | undefined

  onScopeDispose(() => controller?.abort())

  function startSearch(query?: SearchQuery) {
    controller?.abort()
    submitted.value = query
    resolvedAuthorId = query?.params.authorId
    results.value = []
    nextCursor.value = null
    loading.value = false
    error.value = ''
    if (query) void loadPage()
  }

  async function loadPage() {
    const query = submitted.value
    if (!query || loading.value) return
    controller = new AbortController()
    const { signal } = controller
    loading.value = true
    error.value = ''
    try {
      if (query.authorName && !resolvedAuthorId) {
        const [user] = await listUsersByName(query.authorName, { signal })
        if (signal.aborted || !user) return
        resolvedAuthorId = user.id
      }
      const page = await fetchPage(
        query,
        resolvedAuthorId,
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
