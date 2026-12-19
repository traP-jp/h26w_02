<script setup lang="ts">
import { computed, ref, watch } from 'vue'

import { BasiqTabs } from 'basiq-ui'
import { NButton, NCard, NInput, NInputGroup } from 'naive-ui'

import { useSearch } from '../composables/useSearch'
import JokeCard from '../lib/JokeCard.vue'
import OdaiCard from '../lib/OdaiCard.vue'
import type { SearchJokesSort } from '../types/statistics'

const tabs = [
  { label: 'すべて', value: 'all' },
  { label: 'お題', value: 'prompts' },
  { label: 'ボケ', value: 'jokes' }
]
const uuidPattern = '[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}'
const tab = ref('all')
const keyword = ref('')
const authorId = ref('')
const promptId = ref('')
const minW = ref<number | ''>('')
const minTotal = ref<number | ''>('')
const sort = ref<SearchJokesSort>('newest')
const form = ref<HTMLFormElement>()
const details = ref<HTMLDetailsElement>()
const {
  submitted,
  results,
  nextCursor,
  loading,
  error,
  startSearch,
  loadPage
} = useSearch()

const hasFilters = computed(
  () =>
    !!authorId.value ||
    (tab.value === 'jokes' &&
      (!!promptId.value ||
        minW.value !== '' ||
        minTotal.value !== '' ||
        sort.value !== 'newest'))
)

function resetFilters() {
  authorId.value = ''
  promptId.value = ''
  minW.value = ''
  minTotal.value = ''
  sort.value = 'newest'
}

function handleSearch() {
  const q = keyword.value.trim()
  if (tab.value === 'all') {
    if (q) startSearch({ target: 'all', params: { q } })
    return
  }
  const params = { q, authorId: authorId.value }
  if (tab.value === 'prompts') {
    startSearch({ target: 'prompts', params })
  } else {
    startSearch({
      target: 'jokes',
      params: {
        ...params,
        promptId: promptId.value,
        minWStampCount: minW.value === '' ? undefined : minW.value,
        minTotalStampCount: minTotal.value === '' ? undefined : minTotal.value,
        sort: sort.value
      }
    })
  }
}

watch(
  tab,
  () => {
    if (!keyword.value.trim() && (tab.value === 'all' || !hasFilters.value)) {
      startSearch()
    } else if (form.value?.reportValidity()) {
      handleSearch()
    } else {
      startSearch()
    }
  },
  { flush: 'post' }
)

function revealInvalidField() {
  if (details.value) details.value.open = true
}
</script>

<template>
  <NCard class="search-card" :bordered="false">
    <form
      ref="form"
      role="search"
      @submit.prevent="handleSearch"
      @invalid.capture="revealInvalidField"
    >
      <NInputGroup class="search-bar">
        <NInput
          v-model:value="keyword"
          placeholder="キーワード..."
          :input-props="{ 'aria-label': 'キーワード' }"
          clearable
        />
        <NButton
          attr-type="submit"
          color="#50555b"
          :disabled="tab === 'all' && !keyword.trim()"
        >
          検索
        </NButton>
      </NInputGroup>
      <BasiqTabs
        v-model="tab"
        class="search-tabs"
        :items="tabs"
        aria-label="検索対象"
      >
        <template #content>
          <details v-if="tab !== 'all'" ref="details" class="filters">
            <summary>
              詳細条件<span v-if="hasFilters">条件を指定中</span>
            </summary>
            <div class="filter-fields">
              <template v-if="tab === 'jokes'">
                <label
                  >並び順
                  <select v-model="sort">
                    <option value="newest">新着順</option>
                    <option value="wStampCount">:w: が多い順</option>
                    <option value="totalStampCount">スタンプ数が多い順</option>
                  </select>
                </label>
                <label
                  >:w: の数（個以上）
                  <input
                    v-model="minW"
                    type="number"
                    min="0"
                    step="1"
                    placeholder="指定なし"
                  />
                </label>
                <label
                  >スタンプ数（個以上）
                  <input
                    v-model="minTotal"
                    type="number"
                    min="0"
                    step="1"
                    placeholder="指定なし"
                  />
                </label>
              </template>
              <label class="id-field"
                >投稿者
                <input
                  v-model.trim="authorId"
                  :pattern="uuidPattern"
                  title="traQ ユーザーの UUID を入力してください"
                  placeholder="traQ ユーザーの UUID"
                />
              </label>
              <label v-if="tab === 'jokes'" class="id-field"
                >お題
                <input
                  v-model.trim="promptId"
                  :pattern="uuidPattern"
                  title="お題の UUID を入力してください"
                  placeholder="お題の UUID"
                />
              </label>
            </div>
            <div class="filter-actions">
              <NButton
                attr-type="button"
                :disabled="!hasFilters"
                @click="resetFilters"
                >条件をリセット</NButton
              >
              <NButton attr-type="submit" color="#50555b"
                >この条件で検索</NButton
              >
            </div>
          </details>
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
                  >
                    このお題のボケを見る →
                  </RouterLink>
                </template>
              </OdaiCard>
            </template>
            <p v-if="loading" role="status">検索中...</p>
            <div v-else-if="error" role="alert">
              <p>{{ error }}</p>
              <NButton @click="loadPage">再読み込み</NButton>
            </div>
            <NButton v-else-if="nextCursor" @click="loadPage"
              >もっと見る</NButton
            >
            <p v-else-if="submitted && !results.length" role="status">
              {{
                submitted.params.q
                  ? `「${submitted.params.q}」`
                  : '指定した条件'
              }}に一致する投稿はありません。
            </p>
            <p v-else-if="!submitted" class="hint">
              {{
                tab === 'all'
                  ? '「お題」か「ボケ」を選ぶと、詳細条件を指定できます。'
                  : 'キーワードを入力せずに詳細条件だけでも検索できます。'
              }}
            </p>
          </div>
        </template>
      </BasiqTabs>
    </form>
  </NCard>
</template>

<style scoped>
.search-card {
  background: transparent;
}

.search-bar {
  margin-block: 10px 12px;
}

.search-tabs {
  --basiq-color-tabs-content-background: transparent;
  --basiq-color-focus-ring: var(--basiq-color-content-default);
}

.search-tabs :deep([role='tab'][data-state='active']) {
  background: var(--basiq-color-surface-muted);
  color: var(--basiq-color-content-default);
  font-weight: 600;
}

.search-tabs :deep([role='tab']:hover) {
  background: var(--basiq-color-border-separator);
  color: var(--basiq-color-content-default);
}

.search-tabs :deep([role='tabpanel']) {
  padding: 0;
}

.filters {
  font-size: 0.85rem;
  background: var(--basiq-color-surface-base);
  border: 1px solid var(--basiq-color-border-separator);
  border-radius: 8px;
}

summary {
  cursor: pointer;
  padding: 8px 14px;
  font-weight: 600;
}

summary span,
.hint {
  color: var(--basiq-color-content-subtle);
  font-size: 0.8rem;
  font-weight: 400;
}

summary span {
  margin-left: 12px;
}

.filter-fields {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 12px;
  padding: 4px 14px 14px;
}

label {
  display: grid;
  grid-column: span 2;
  gap: 4px;
}

.id-field {
  grid-column: span 3;
}

input,
select {
  min-width: 0;
  padding: 6px 8px;
  font: inherit;
  color: inherit;
  background: var(--basiq-color-surface-base);
  border: 1px solid var(--basiq-color-border-control);
  border-radius: 5px;
}

.filter-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 8px;
  padding: 0 14px 14px;
}

.search-results {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-top: 12px;
}

@media (max-width: 699px) {
  label,
  .id-field {
    grid-column: 1 / -1;
  }
}
</style>
