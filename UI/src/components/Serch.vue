<script setup lang="ts">
import { ref } from 'vue'

import { NButton, NCard, NFlex, NInput, NInputGroup, NText } from 'naive-ui'

import { search } from '../api/statistics'
import JokeCard from '../lib/JokeCard.vue'
import OdaiCard from '../lib/OdaiCard.vue'
import type { SearchHit } from '../types/statistics'

const keyword = ref('')
const query = ref('')
const results = ref<SearchHit[]>([])
const nextCursor = ref<string | null>(null)
const loading = ref(false)
const error = ref('')

function handleSearchEnter(e: KeyboardEvent) {
  if (e.isComposing) return
  handleSearch()
}

function handleSearch() {
  if (loading.value || !keyword.value.trim()) return
  query.value = keyword.value.trim()
  results.value = []
  nextCursor.value = null
  void loadPage()
}

async function loadPage() {
  if (loading.value) return
  loading.value = true
  error.value = ''
  try {
    const page = await search({
      q: query.value,
      cursor: nextCursor.value ?? undefined
    })
    results.value.push(...page.items)
    nextCursor.value = page.nextCursor
  } catch {
    error.value = '検索結果を読み込めませんでした。'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <NCard class="serch-card" :bordered="false">
    <NFlex vertical>
      <NInputGroup class="serch-bar">
        <NInput
          v-model:value="keyword"
          placeholder="キーワード..."
          clearable
          @keydown.enter="handleSearchEnter"
        />
        <NButton
          type="primary"
          :disabled="loading || !keyword.trim()"
          @click="handleSearch"
        >
          検索
        </NButton>
      </NInputGroup>
      <NText>お題とボケの本文を検索できます</NText>
    </NFlex>
    <div class="search-results">
      <template
        v-for="item in results"
        :key="
          item.type === 'prompt'
            ? `prompt-${item.prompt.id}`
            : `joke-${item.joke.id}`
        "
      >
        <JokeCard v-if="item.type === 'joke'" :post="item.joke" />
        <OdaiCard v-else :prompt="item.prompt">
          <template #action>
            <RouterLink
              :to="{
                name: 'prompt-jokes',
                params: { promptId: item.prompt.id }
              }"
              >このお題のボケを見る →</RouterLink
            >
          </template>
        </OdaiCard>
      </template>
      <p v-if="loading" role="status">検索中...</p>
      <div v-else-if="error" role="alert">
        <p>{{ error }}</p>
        <NButton @click="loadPage">再読み込み</NButton>
      </div>
      <NButton v-else-if="nextCursor" @click="loadPage">もっと見る</NButton>
      <p v-else-if="query && !results.length">
        「{{ query }}」に一致する投稿はありません。
      </p>
    </div>
  </NCard>
</template>

<style scoped>
.serch-card {
  background: transparent;
}

.serch-bar {
  margin-top: 10px;
  margin-bottom: 10px;
}

.search-results {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-top: 12px;
}
</style>
