<script setup lang="ts">
import { onMounted } from 'vue'

import { BasiqContainer } from 'basiq-ui'

import { useJokes } from '../composables/useJokes'
import { useDemo } from '../config'
import InfiniteScrollTrigger from '../lib/InfiniteScrollTrigger.vue'
import JokeCard from '../lib/JokeCard.vue'

const { items, nextCursor, loading, error, loadNextPage } = useJokes(useDemo)
onMounted(loadNextPage)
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
