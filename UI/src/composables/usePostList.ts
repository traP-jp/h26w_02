import { onScopeDispose, ref, shallowRef } from 'vue'

import { getMe } from '../api/user'
import type { message } from '../types/message'
import type { PaginationParams } from '../types/statistics'

export type PostListItem = { id: string; message: message }

export type PageLoader<T> = (
  query: PaginationParams & { authorId?: string }
) => Promise<{ items: T[]; nextCursor: string | null }>

export function usePostList<T extends PostListItem>(
  loadPage: PageLoader<T>,
  history: boolean
) {
  const viewerId = ref<string>()
  const items = shallowRef<T[]>([])
  const nextCursor = ref<string | null>(null)
  const loading = ref(true)
  const error = ref(false)
  const seenIds = new Set<string>()
  let version = 0

  onScopeDispose(() => version++)

  async function load(more = false) {
    if (more && (loading.value || !nextCursor.value)) return
    const current = ++version
    loading.value = true
    error.value = false
    if (!more) {
      seenIds.clear()
      items.value = []
      nextCursor.value = null
      viewerId.value = undefined
    }

    try {
      if (history && !more) {
        const user = await getMe()
        if (current !== version) return
        viewerId.value = user?.id
      }
      const authorId = viewerId.value
      const page = await loadPage({
        limit: 10,
        cursor: nextCursor.value ?? undefined,
        authorId
      })
      if (current !== version) return
      // 同じカーソルが返ってきたら末尾の監視による再リクエストを止める。
      if (more && page.nextCursor === nextCursor.value) {
        error.value = true
        return
      }
      // ボケ検索と旧版のお題検索では匿名投稿だけに絞れない。
      const visible = history
        ? page.items.filter(({ message }) =>
            authorId ? message.author?.id === authorId : message.author === null
          )
        : page.items
      // オフセット式のページングでは新規投稿で前ページの末尾が再び届く。
      const added = visible.filter(item => {
        if (seenIds.has(item.id)) return false
        seenIds.add(item.id)
        return true
      })
      items.value = [...items.value, ...added]
      nextCursor.value = page.nextCursor
    } catch {
      if (current === version) error.value = true
    } finally {
      if (current === version) loading.value = false
    }
  }

  return {
    viewerId,
    items,
    nextCursor,
    loading,
    error,
    reload: () => load(),
    loadMore: () => load(true)
  }
}
