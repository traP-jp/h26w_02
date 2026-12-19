<script setup lang="ts">
import { onMounted, useTemplateRef, watch } from 'vue'

import { BasiqContainer } from 'basiq-ui'

import { useJokes } from '../composables/useJokes'
import { useDemo } from '../config'
import JokeCard from '../lib/JokeCard.vue'

const { items, nextCursor, loading, error, loadNextPage } = useJokes(useDemo)
const listEnd = useTemplateRef<HTMLElement>('listEnd')

onMounted(loadNextPage)

// ページ追加後も末尾が画面内にあれば、次のページも読み込む。
watch(listEnd, (element, _, onCleanup) => {
  if (!element) return
  const observer = new IntersectionObserver(
    entries => {
      if (
        entries.some(entry => entry.isIntersecting) &&
        listEnd.value === element
      ) {
        void loadNextPage()
      }
    },
    { rootMargin: '0px 0px 160px' }
  )
  observer.observe(element)
  onCleanup(() => observer.disconnect())
})
</script>

<template>
  <div class="posts-surface">
    <BasiqContainer class="posts-page">
      <section class="post-card-table" aria-label="投稿一覧">
        <h1>Posts</h1>
        <JokeCard
          v-for="post in items"
          :key="post.id"
          :post="post"
          class="aligned-card"
        />
        <p v-if="loading" role="status">読み込み中...</p>
        <p v-else-if="error" role="alert">
          {{ error }}
          <button type="button" @click="loadNextPage">再読み込み</button>
        </p>
        <div
          v-else-if="nextCursor"
          :key="nextCursor"
          ref="listEnd"
          class="list-end"
          aria-hidden="true"
        />
        <p v-else-if="items.length === 0">投稿はまだありません。</p>
      </section>
    </BasiqContainer>
  </div>
</template>

<style scoped>
.posts-surface {
  min-height: 100dvh;
  background: var(--basiq-color-surface-container);
}

.posts-page {
  box-sizing: border-box;
  max-width: var(--posts-layout-max-width);
  padding-inline: 24px;
  padding-block: 16px 32px;
}

.post-card-table {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 320px), 1fr));
  gap: 12px;
  min-width: 0;
}

.post-card-table > h1,
.post-card-table > p,
.list-end {
  grid-column: 1 / -1;
}

.list-end {
  height: 1px;
}

.post-card-table > h1 {
  margin: 0 0 2px;
  font-size: 28px;
}

.post-card-table > .aligned-card {
  grid-row: span 3;
  grid-template-rows: subgrid;
}

@media (max-width: 699px) {
  .post-card-table {
    grid-template-columns: 1fr;
  }

  .post-card-table > .aligned-card {
    grid-row: auto;
    grid-template-rows: none;
    box-sizing: border-box;
    width: min(100%, var(--post-card-max-width));
    justify-self: center;
  }
}

@media (max-width: 479px) {
  .posts-page {
    padding-inline: 16px;
  }
}
</style>
