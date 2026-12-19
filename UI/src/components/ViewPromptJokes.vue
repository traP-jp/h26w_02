<script setup lang="ts">
import { computed, watch } from 'vue'
import { useRoute } from 'vue-router'

import { BasiqContainer } from 'basiq-ui'

import { usePromptJokes } from '../composables/usePromptJokes'
import { useDemo } from '../config'
import JokeCard from '../lib/JokeCard.vue'
import OdaiCard from '../lib/OdaiCard.vue'

const route = useRoute()
const promptId = computed(() => String(route.params.promptId ?? ''))
const {
  prompt,
  jokes,
  loading,
  error,
  nextCursor,
  loadingMore,
  moreError,
  fetchPromptJokes,
  loadMoreJokes
} = usePromptJokes(useDemo)

watch(promptId, fetchPromptJokes, { immediate: true })
</script>

<template>
  <div class="detail-surface">
    <BasiqContainer class="detail-page">
      <RouterLink class="back-link" to="/odai">← お題一覧</RouterLink>
      <p v-if="loading">読み込み中...</p>
      <p v-else-if="error" role="alert">{{ error }}</p>
      <template v-else-if="prompt">
        <h1>お題</h1>
        <OdaiCard :prompt="prompt" show-author>
          <template #action>
            <a
              v-if="!prompt.message.id.startsWith('demo-')"
              class="traq-link"
              :href="`https://q.trap.jp/messages/${encodeURIComponent(prompt.message.id)}`"
              target="_blank"
              rel="noopener noreferrer"
              >traQで開く</a
            >
          </template>
        </OdaiCard>

        <section class="jokes-list" aria-label="このお題のボケ一覧">
          <h2>このお題のボケ</h2>
          <p v-if="jokes.length === 0">このお題にはまだボケがありません。</p>
          <JokeCard
            v-for="joke in jokes"
            :key="joke.id"
            :post="joke"
            :show-prompt="false"
          />
          <p v-if="moreError" role="alert">{{ moreError }}</p>
          <button
            v-if="nextCursor"
            class="more-button"
            type="button"
            :disabled="loadingMore"
            @click="loadMoreJokes"
          >
            {{ loadingMore ? '読み込み中...' : 'もっと見る' }}
          </button>
        </section>
      </template>
    </BasiqContainer>
  </div>
</template>

<style scoped>
.detail-surface {
  min-height: 100dvh;
  background: var(--basiq-color-surface-container);
}

.detail-page {
  box-sizing: border-box;
  max-width: 448px;
  padding-inline: 24px;
  padding-block: 16px 32px;
}

.back-link,
.traq-link {
  color: var(--basiq-color-content-default);
  text-decoration: underline;
  text-underline-offset: 2px;
}

.detail-page > h1 {
  margin: 12px 0;
  font-size: 28px;
}

.traq-link {
  display: inline-block;
  font-size: 0.8rem;
}

.jokes-list {
  display: grid;
  gap: 12px;
  min-width: 0;
  margin-top: 24px;
}

.jokes-list > h2 {
  margin: 0;
  font-size: 22px;
}

.back-link:focus-visible,
.traq-link:focus-visible {
  outline: 2px solid var(--basiq-color-content-default);
  outline-offset: 2px;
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

.more-button:disabled {
  cursor: wait;
}

@media (max-width: 479px) {
  .detail-page {
    padding-inline: 16px;
  }
}
</style>
