<script setup lang="ts">
import { onMounted } from 'vue'

import { BasiqContainer } from 'basiq-ui'

import { useJokes } from '../composables/useJokes'
import InfiniteScrollTrigger from '../lib/InfiniteScrollTrigger.vue'
import JokeGrid from '../lib/JokeGrid.vue'

const { items, nextCursor, loading, error, loadNextPage } = useJokes()
onMounted(loadNextPage)
</script>

<template>
  <div class="posts-surface">
    <BasiqContainer class="posts-page">
      <section class="posts-list" aria-label="投稿一覧">
        <h1>Posts</h1>
        <JokeGrid v-if="items.length" :jokes="items" />
        <p v-if="loading" role="status">読み込み中...</p>
        <p v-else-if="error" role="alert">
          {{ error }}
          <button type="button" @click="loadNextPage">再読み込み</button>
        </p>
        <InfiniteScrollTrigger
          v-else-if="nextCursor"
          :key="nextCursor"
          @visible="loadNextPage"
        />
        <p v-else-if="items.length === 0">投稿はまだありません。</p>
      </section>
    </BasiqContainer>
  </div>
</template>

<style scoped>
.posts-surface {
  min-height: 100dvh;
}

.posts-page {
  box-sizing: border-box;
  max-width: var(--posts-layout-max-width);
  padding-inline: 24px;
  padding-block: 16px 32px;
}

.posts-list {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 12px;
}

.posts-list > h1 {
  margin: 0 0 2px;
  font-size: 28px;
}

@media (max-width: 479px) {
  .posts-page {
    padding-inline: 16px;
  }
}
</style>
