<script setup lang="ts" generic="T extends PostListItem">
import { onMounted } from 'vue'

import { BasiqContainer } from 'basiq-ui'

import {
  usePostList,
  type PageLoader,
  type PostListItem
} from '../composables/usePostList'
import InfiniteScrollTrigger from './InfiniteScrollTrigger.vue'

const props = defineProps<{
  title: string
  kind: 'お題' | 'ボケ'
  history?: boolean
  loadPage: PageLoader<T>
}>()
const { viewerId, items, loading, error, nextCursor, reload, loadMore } =
  usePostList(props.loadPage, !!props.history)
onMounted(reload)
</script>

<template>
  <BasiqContainer class="list-page" :class="{ jokes: kind === 'ボケ' }">
    <div v-if="$slots.actions" class="actions">
      <slot name="actions" :reload="reload" :signed-in="!!viewerId" />
    </div>
    <section class="post-list" :aria-label="title">
      <h1>{{ title }}</h1>
      <p v-if="history && items.length" class="history-note">
        {{ viewerId ? '自分が記名で投稿した' : '匿名で投稿された'
        }}{{ kind }}を表示しています。
      </p>
      <slot v-if="items.length" :items="items" />
      <p v-if="loading" role="status">読み込み中...</p>
      <template v-else-if="error">
        <p role="alert">
          {{ history ? '過去の投稿' : kind }}を読み込めませんでした。
        </p>
        <button
          class="more-button"
          type="button"
          @click="nextCursor ? loadMore() : reload()"
        >
          再読み込み
        </button>
      </template>
      <InfiniteScrollTrigger
        v-else-if="nextCursor && !history"
        :key="nextCursor"
        @visible="loadMore"
      />
      <!-- 履歴は絞り込み後に空のページが続くことがあるので手動で進める。 -->
      <template v-else-if="nextCursor">
        <p v-if="!items.length">このページに該当する{{ kind }}はありません。</p>
        <button class="more-button" type="button" @click="loadMore">
          もっと読む
        </button>
      </template>
      <p v-else-if="!items.length">{{ kind }}はまだありません。</p>
    </section>
  </BasiqContainer>
</template>

<style scoped>
.list-page {
  box-sizing: border-box;
  min-height: 100dvh;
  max-width: none;
  padding-inline: 24px;
  padding-block: 16px 32px;
}

.jokes {
  max-width: var(--posts-layout-max-width);
}

.actions {
  margin-bottom: 24px;
}

.post-list {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 12px;
}

.post-list > h1 {
  margin: 0 0 2px;
  font-size: 28px;
}

.history-note {
  color: var(--basiq-color-content-subtle);
  font-size: 0.85rem;
}

.more-button {
  justify-self: start;
  padding: 8px 16px;
  border: 1px solid var(--basiq-color-border-control);
  border-radius: 8px;
  background: var(--basiq-color-surface-base);
  color: var(--basiq-color-content-default);
  cursor: pointer;
}

@media (max-width: 479px) {
  .list-page {
    padding-inline: 16px;
  }
}
</style>
