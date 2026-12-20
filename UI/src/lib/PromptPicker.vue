<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'

import { NButton, NInput, NInputGroup } from 'naive-ui'

import { useSearch } from '../composables/useSearch'
import type { prompt } from '../types/prompt'
import PromptContent from './PromptContent.vue'

const emit = defineEmits<{ select: [prompt: prompt] }>()
const keyword = ref('')
const { results, loading, nextCursor, error, startSearch, loadPage } =
  useSearch()
const prompts = computed(() =>
  results.value.flatMap(hit => (hit.type === 'prompt' ? [hit.prompt] : []))
)

function search() {
  startSearch({
    target: 'prompts',
    params: { q: keyword.value.trim(), limit: 10 }
  })
}

function clearSearch() {
  keyword.value = ''
  search()
}

onMounted(search)
</script>

<template>
  <form role="search" @submit.prevent="search">
    <NInputGroup>
      <NInput
        v-model:value="keyword"
        placeholder="お題を検索"
        :input-props="{ 'aria-label': 'お題を検索' }"
        clearable
        @clear="clearSearch"
      />
      <NButton attr-type="submit" color="#50555b">検索</NButton>
    </NInputGroup>
  </form>
  <div class="choices" role="group" aria-label="お題の候補">
    <div v-for="item in prompts" :key="item.id" class="choice">
      <PromptContent :id="'prompt-' + item.id" :message="item.message" />
      <button
        type="button"
        :aria-describedby="'prompt-' + item.id"
        @click="emit('select', item)"
      >
        選ぶ
      </button>
    </div>
    <p v-if="loading" role="status">読み込み中...</p>
    <template v-else-if="error">
      <p role="alert">お題を読み込めませんでした。</p>
      <NButton @click="loadPage">再読み込み</NButton>
    </template>
    <NButton v-else-if="nextCursor" @click="loadPage">もっと読む</NButton>
    <p v-else-if="!prompts.length" role="status">
      お題が見つかりませんでした。
    </p>
  </div>
</template>

<style scoped>
.choices {
  display: grid;
  gap: 8px;
  max-height: 55dvh;
  overflow: auto;
  overscroll-behavior: contain;
}

.choice {
  position: relative;
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  border: 1px solid var(--border);
  border-radius: 8px;
  overflow-wrap: anywhere;
  font-size: 16px;
  font-weight: 600;
}

.choice:hover,
.choice:focus-within {
  background: #f4f5f6;
  border-color: #777;
}

.choice :deep(img) {
  max-height: 110px;
}

.choice button {
  background: transparent;
  color: #50555b;
  border: 0;
  cursor: pointer;
  font-size: 14px;
  text-decoration: underline;
  text-underline-offset: 3px;
}

.choice button::after {
  content: '';
  position: absolute;
  inset: 0;
}
</style>
