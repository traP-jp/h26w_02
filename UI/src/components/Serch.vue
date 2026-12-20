<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'

import {
  BasiqTabsContent,
  BasiqTabsList,
  BasiqTabsRoot,
  BasiqTabsTrigger
} from 'basiq-ui'
import { NButton, NCard, NInput, NInputGroup } from 'naive-ui'

import { useSearch } from '../composables/useSearch'
import JokeGrid from '../lib/JokeGrid.vue'
import OdaiCard from '../lib/OdaiCard.vue'
import type {
  SearchJokesSort,
  SearchOrder,
  SearchPromptsSort
} from '../types/statistics'

const tabs = [
  { label: 'お題', value: 'prompts' },
  { label: 'ボケ', value: 'jokes' }
]
const uuidPattern = '[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}'
const uuid = new RegExp(`^${uuidPattern}$`)
const authorPattern = String.raw`(?:${uuidPattern}|@?(?:[a-zA-Z0-9_\-]{1,32}|Webhook#[a-zA-Z0-9_\-]{22}))`
const tab = ref('prompts')
const keyword = ref('')
const author = ref('')
const from = ref('')
const to = ref('')
const promptId = ref('')
const minW = ref<number | ''>('')
const minTotal = ref<number | ''>('')
const promptSort = ref<SearchPromptsSort>('createdAt')
const jokeSort = ref<SearchJokesSort>('newest')
const order = ref<SearchOrder>('desc')
const orderLabel = computed(() =>
  order.value === 'asc' ? '昇順（降順に切り替え）' : '降順（昇順に切り替え）'
)
const form = ref<HTMLFormElement>()
const filtersOpen = ref(false)
const {
  submitted,
  results,
  nextCursor,
  loading,
  error,
  startSearch,
  loadPage
} = useSearch()

const jokes = computed(() =>
  results.value.flatMap(item => (item.type === 'joke' ? [item.joke] : []))
)
const prompts = computed(() =>
  results.value.flatMap(item => (item.type === 'prompt' ? [item.prompt] : []))
)

const hasFilters = computed(
  () =>
    !!author.value ||
    !!from.value ||
    !!to.value ||
    (tab.value === 'jokes' &&
      (!!promptId.value || minW.value !== '' || minTotal.value !== ''))
)

function resetFilters() {
  author.value = ''
  from.value = ''
  to.value = ''
  promptId.value = ''
  minW.value = ''
  minTotal.value = ''
}

function handleSearch() {
  const authorId = uuid.test(author.value) ? author.value : undefined
  const authorName = authorId ? undefined : author.value.replace(/^@/, '')
  const params = {
    q: keyword.value.trim(),
    authorId,
    order: order.value,
    from: from.value ? new Date(from.value).toISOString() : undefined,
    to: to.value
      ? new Date(new Date(to.value).getTime() + 60_000).toISOString()
      : undefined
  }
  if (tab.value === 'prompts') {
    startSearch({
      target: 'prompts',
      params: { ...params, sort: promptSort.value },
      authorName
    })
  } else {
    startSearch({
      target: 'jokes',
      authorName,
      params: {
        ...params,
        promptId: promptId.value,
        minWStampCount: minW.value === '' ? undefined : minW.value,
        minTotalStampCount: minTotal.value === '' ? undefined : minTotal.value,
        sort: jokeSort.value
      }
    })
  }
}

function applySort() {
  const query = submitted.value
  if (!query || query.target !== tab.value) return
  if (query.target === 'prompts') {
    startSearch({
      ...query,
      params: { ...query.params, sort: promptSort.value, order: order.value }
    })
  } else {
    startSearch({
      ...query,
      params: { ...query.params, sort: jokeSort.value, order: order.value }
    })
  }
}

function toggleOrder() {
  order.value = order.value === 'asc' ? 'desc' : 'asc'
  applySort()
}

watch(
  tab,
  () => {
    if (
      (keyword.value.trim() || hasFilters.value) &&
      form.value?.reportValidity()
    ) {
      handleSearch()
    } else {
      startSearch()
    }
  },
  { flush: 'post' }
)

function revealInvalidField(event: Event) {
  if (filtersOpen.value) return
  event.preventDefault()
  filtersOpen.value = true
  // 折りたたんだ入力欄を表示してからブラウザのエラーを出す。
  nextTick(() => form.value?.reportValidity())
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
        <NButton attr-type="submit" color="#50555b"> 検索 </NButton>
      </NInputGroup>
      <BasiqTabsRoot v-model="tab" class="search-tabs">
        <div class="search-toolbar">
          <BasiqTabsList aria-label="検索対象">
            <BasiqTabsTrigger
              v-for="item in tabs"
              :key="item.value"
              :value="item.value"
              >{{ item.label }}</BasiqTabsTrigger
            >
          </BasiqTabsList>
          <button
            type="button"
            class="filter-toggle"
            aria-controls="search-filters"
            :aria-expanded="filtersOpen"
            @click="filtersOpen = !filtersOpen"
          >
            <span
              v-if="hasFilters"
              class="filter-indicator"
              role="img"
              aria-label="条件を指定中"
            ></span>
            詳細条件
          </button>
        </div>
        <div class="sort-controls" role="group" aria-label="並び順">
          <span class="sort-picker">
            <select
              v-if="tab === 'prompts'"
              v-model="promptSort"
              aria-label="並び替えの基準"
              @change="applySort"
            >
              <option value="createdAt">投稿順</option>
              <option value="jokeCount">ボケ数</option>
            </select>
            <select
              v-else
              v-model="jokeSort"
              aria-label="並び替えの基準"
              @change="applySort"
            >
              <option value="newest">投稿順</option>
              <option value="totalStampCount">スタンプ数</option>
              <option value="wStampCount">:w: の数</option>
            </select>
          </span>
          <button
            type="button"
            :aria-label="orderLabel"
            :title="orderLabel"
            @click="toggleOrder"
          >
            {{ order === 'asc' ? '↑' : '↓' }}
          </button>
        </div>
        <BasiqTabsContent
          v-for="panel in tabs"
          :key="panel.value"
          :value="panel.value"
        >
          <div v-show="filtersOpen" id="search-filters" class="filters">
            <div class="filter-fields">
              <template v-if="tab === 'jokes'">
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
                  v-model.trim="author"
                  :pattern="authorPattern"
                  title="traQ ユーザー名（@ 付きでも可）または UUID を入力してください"
                  placeholder="traQ ユーザー名または UUID"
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
              <fieldset class="date-filter">
                <legend>投稿日時</legend>
                <div class="date-range">
                  <div>
                    <input
                      v-model="from"
                      type="datetime-local"
                      aria-label="開始日時"
                    />
                    <NButton
                      v-if="from"
                      text
                      attr-type="button"
                      aria-label="開始日時をクリア"
                      @click="from = ''"
                      >クリア</NButton
                    >
                  </div>
                  <span aria-hidden="true">〜</span>
                  <div>
                    <input
                      v-model="to"
                      type="datetime-local"
                      aria-label="終了日時"
                      :min="from || undefined"
                    />
                    <NButton
                      v-if="to"
                      text
                      attr-type="button"
                      aria-label="終了日時をクリア"
                      @click="to = ''"
                      >クリア</NButton
                    >
                  </div>
                </div>
              </fieldset>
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
          </div>
          <div
            class="search-results"
            :class="{ 'joke-results': tab === 'jokes' }"
          >
            <JokeGrid v-if="jokes.length" :jokes="jokes" />
            <OdaiCard
              v-for="prompt in prompts"
              :key="prompt.id"
              :prompt="prompt"
            >
              <template #action>
                <RouterLink
                  :to="{
                    name: 'prompt-jokes',
                    params: { promptId: prompt.id }
                  }"
                >
                  このお題のボケを見る →
                </RouterLink>
              </template>
            </OdaiCard>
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
            <p v-else-if="!submitted" class="hint">条件を指定してください</p>
          </div>
        </BasiqTabsContent>
      </BasiqTabsRoot>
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
  --basiq-color-tabs-trigger-content-unselected-rest: light-dark(#606060, #ccc);
  --basiq-color-tabs-trigger-content-selected-rest: var(
    --basiq-color-content-default
  );
  --basiq-color-tabs-trigger-content-selected-hover: var(
    --basiq-color-content-default
  );
  --basiq-color-tabs-trigger-content-selected-pressed: var(
    --basiq-color-content-default
  );
  --basiq-color-tabs-trigger-background-selected-rest: light-dark(
    #dcdcdc,
    #555
  );
  --basiq-color-tabs-trigger-background-selected-hover: light-dark(
    #d0d0d0,
    #606060
  );
  --basiq-color-tabs-trigger-background-selected-pressed: light-dark(
    #c4c4c4,
    #707070
  );
  --basiq-color-tabs-trigger-background-unselected-hover: light-dark(
    #e8e8e8,
    #404040
  );
  --basiq-color-tabs-trigger-background-unselected-pressed: light-dark(
    #ddd,
    #505050
  );
}

.sort-controls {
  display: flex;
  align-self: flex-end;
  gap: 4px;
  margin-block: 8px;
}

.search-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
}

.search-tabs :deep([role='tab'][data-state='active']) {
  font-weight: 600;
}

.search-tabs :deep([role='tabpanel']) {
  padding: 0;
}

.filters {
  font-size: 0.85rem;
  margin-bottom: 12px;
  background: var(--basiq-color-surface-base);
  border: 1px solid var(--basiq-color-border-separator);
  border-radius: 8px;
}

.filter-toggle,
.sort-controls :is(select, button) {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-height: 40px;
  padding: 0 10px;
  border: 0;
  border-radius: var(--basiq-radius-sm);
  background: transparent;
  color: var(--basiq-color-content-subtle);
  font: inherit;
  font-size: 0.85rem;
  white-space: nowrap;
  cursor: pointer;
}

.filter-toggle:hover,
.filter-toggle[aria-expanded='true'],
.sort-controls :is(select, button):hover {
  color: var(--basiq-color-content-default);
  background: var(--basiq-color-surface-muted);
}

.sort-picker {
  position: relative;
  color: var(--basiq-color-content-subtle);
}

.sort-picker select {
  appearance: none;
  padding-inline: 12px 30px;
}

.filter-toggle::after,
.sort-picker::after {
  content: '';
  width: 6px;
  height: 6px;
  border: solid currentColor;
  border-width: 0 1.5px 1.5px 0;
  transform: translateY(-2px) rotate(45deg);
}

.sort-picker::after {
  position: absolute;
  inset-inline-end: 12px;
  top: calc(50% - 3px);
  pointer-events: none;
}

.filter-toggle[aria-expanded='true']::after {
  transform: translateY(2px) rotate(225deg);
}

.filter-indicator {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
}

.hint {
  color: var(--basiq-color-content-subtle);
  font-size: 0.8rem;
  font-weight: 400;
}

.filter-fields {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 12px;
  padding: 14px;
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

.date-filter {
  grid-column: 1 / -1;
  container-type: inline-size;
  min-width: 0;
  margin: 0;
  padding: 0;
  border: 0;
}

.date-filter legend {
  margin-bottom: 4px;
  padding: 0;
}

.date-range {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
  align-items: start;
  gap: 8px;
  max-width: 480px;
}

.date-range input {
  box-sizing: border-box;
  width: 100%;
}

.date-range span {
  padding-block: 6px;
}

@container (width < 360px) {
  .date-range {
    grid-template-columns: minmax(0, 1fr);
    gap: 4px;
  }

  .date-range span {
    justify-self: center;
    padding: 0;
  }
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
}

.joke-results {
  max-width: calc(var(--posts-layout-max-width) - 48px);
  margin-inline: auto;
}

@media (max-width: 399px) {
  .search-toolbar :deep([role='tab']),
  .filter-toggle {
    padding-inline: 6px;
  }
}

@media (max-width: 699px) {
  label,
  .id-field {
    grid-column: 1 / -1;
  }
}
</style>
