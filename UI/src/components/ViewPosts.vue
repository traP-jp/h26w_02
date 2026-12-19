<script setup lang="ts">
import { onMounted } from 'vue'

import { BasiqContainer } from 'basiq-ui'

import { useJokes } from '../composables/useJokes'
import JokeCard from '../lib/JokeCard.vue'

const useDemo = true
const { items, loading, error, fetchJokes } = useJokes(useDemo)

onMounted(fetchJokes)
</script>

<template>
  <div class="posts-surface">
    <BasiqContainer class="posts-page">
      <section class="post-card-table" aria-label="投稿一覧">
        <h1>Posts</h1>
        <p v-if="loading">読み込み中...</p>
        <p v-else-if="error" role="alert">{{ error }}</p>
        <p v-else-if="items.length === 0">投稿はまだありません。</p>
        <JokeCard v-for="post in items" :key="post.id" :post="post" />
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
  padding-block: 16px 32px;
}

.post-card-table {
  display: grid;
  grid-template-columns: 1fr;
  gap: 12px;
  min-width: 0;
}

.post-card-table > h1 {
  margin: 0 0 2px;
  font-size: 28px;
}
</style>
