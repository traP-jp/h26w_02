<script setup lang="ts">
import { onMounted } from 'vue'

import { BasiqContainer } from 'basiq-ui'

import { usePrompts } from '../composables/usePrompts'
import { useDemo } from '../config'
import OdaiCard from '../lib/OdaiCard.vue'

const {
  items,
  loading,
  error,
  nextCursor,
  loadingMore,
  moreError,
  fetchPrompts,
  loadMorePrompts
} = usePrompts(useDemo)

onMounted(fetchPrompts)
</script>

<template>
  <div class="prompts-surface">
    <BasiqContainer class="prompts-page">
      <section class="prompts-list" aria-label="お題一覧">
        <h1>お題一覧</h1>
        <p v-if="loading">読み込み中...</p>
        <div v-else-if="error" role="alert">
          <p>{{ error }}</p>
          <button class="more-button" type="button" @click="fetchPrompts">
            再読み込み
          </button>
        </div>
        <p v-else-if="items.length === 0">お題はまだありません。</p>
        <OdaiCard
          v-for="prompt in items"
          :key="prompt.id"
          :prompt="prompt"
          :show-author="false"
        >
          <template #action>
            <RouterLink
              class="prompt-action"
              :to="{ name: 'prompt-jokes', params: { promptId: prompt.id } }"
            >
              このお題のボケを見る →
            </RouterLink>
          </template>
        </OdaiCard>
        <p v-if="moreError" role="alert">{{ moreError }}</p>
        <button
          v-if="nextCursor"
          class="more-button"
          type="button"
          :disabled="loadingMore"
          @click="loadMorePrompts"
        >
          {{ loadingMore ? '読み込み中...' : 'もっと読む' }}
        </button>
      </section>
    </BasiqContainer>
  </div>
</template>

<style scoped>
.prompts-surface {
  min-height: 100dvh;
  background: var(--basiq-color-surface-container);
}

.prompts-page {
  box-sizing: border-box;
  max-width: none;
  padding-inline: 24px;
  padding-block: 16px 32px;
}

.prompts-list {
  display: grid;
  gap: 12px;
  min-width: 0;
}

.prompts-list > h1 {
  margin: 0 0 2px;
  font-size: 28px;
}

.prompt-action {
  display: inline-block;
  color: var(--basiq-color-content-default);
  text-decoration: underline;
  text-underline-offset: 2px;
}

.prompt-action:focus-visible {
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
  .prompts-page {
    padding-inline: 16px;
  }
}
</style>
