<script setup lang="ts">
import { ref, watch } from 'vue'

import {
  BasiqChoiceGroup,
  BasiqChoiceGroupItem,
  BasiqContainer
} from 'basiq-ui'

import { useRanking } from '../composables/useRanking'
import { useDemo } from '../config'
import InfiniteScrollTrigger from '../lib/InfiniteScrollTrigger.vue'
import JokeCard from '../lib/JokeCard.vue'
import type { RankingMetric } from '../types/statistics'

const metric = ref<RankingMetric>('w')
const {
  items,
  nextCursor,
  loading,
  loadingMore,
  error,
  moreError,
  fetchRanking,
  loadMore
} = useRanking(useDemo)

watch(metric, value => fetchRanking({ metric: value, limit: 5 }), {
  immediate: true
})
</script>

<template>
  <div class="ranking-surface">
    <BasiqContainer class="ranking-page">
      <section aria-label="ボケのランキング">
        <h1>ランキング</h1>
        <p class="ranking-description">
          全期間のボケをスタンプ数で並べています。
        </p>

        <BasiqChoiceGroup
          v-model="metric"
          class="ranking-metric"
          aria-label="ランキングの基準"
          :allowEmptySelection="false"
          orientation="horizontal"
        >
          <BasiqChoiceGroupItem value="w" aria-label="草スタンプ数"
            >:w:</BasiqChoiceGroupItem
          >
          <BasiqChoiceGroupItem value="total" aria-label="全スタンプ数"
            >All</BasiqChoiceGroupItem
          >
        </BasiqChoiceGroup>

        <p v-if="loading" class="status" role="status">読み込み中...</p>
        <div v-else-if="error" class="status" role="alert">
          <p>{{ error }}</p>
          <button type="button" @click="fetchRanking({ metric, limit: 5 })">
            再読み込み
          </button>
        </div>
        <p v-else-if="items.length === 0" class="status">
          ランキングはまだありません。
        </p>
        <template v-else>
          <ol class="ranking-list">
            <li
              v-for="(item, index) in items"
              :key="item.id"
              class="ranked-joke"
            >
              <JokeCard
                :post="item"
                :rank="index + 1"
                :rank-metric="metric"
                class="rank-card"
              />
            </li>
          </ol>
          <p v-if="loadingMore" class="status" role="status">読み込み中...</p>
          <div v-else-if="moreError" class="status" role="alert">
            <p>{{ moreError }}</p>
            <button type="button" @click="loadMore">再読み込み</button>
          </div>
          <InfiniteScrollTrigger
            v-else-if="nextCursor"
            :key="`${metric}:${nextCursor}`"
            @visible="loadMore"
          />
        </template>
      </section>
    </BasiqContainer>
  </div>
</template>

<style scoped>
.ranking-surface {
  min-height: 100dvh;
}

.ranking-page {
  box-sizing: border-box;
  max-width: var(--posts-layout-max-width);
  padding-inline: 24px;
  padding-block: 16px 32px;
}

h1 {
  margin: 0 0 4px;
  font-size: 28px;
}

.ranking-description {
  margin-bottom: 16px;
  color: var(--basiq-color-content-subtle);
  font-size: 0.9rem;
}

.ranking-metric {
  --metric-text: light-dark(#222, #fff);
  --basiq-color-focus-ring: var(--metric-text);
  --basiq-color-choice-group-item-content-selected-rest: var(--metric-text);
  --basiq-color-choice-group-item-content-selected-hover: var(--metric-text);
  --basiq-color-choice-group-item-content-selected-pressed: var(--metric-text);
  --basiq-color-choice-group-item-content-unselected-rest: light-dark(
    #606060,
    #ccc
  );
  --basiq-color-choice-group-item-content-unselected-hover: var(--metric-text);
  --basiq-color-choice-group-item-content-unselected-pressed: var(
    --metric-text
  );
  --basiq-color-choice-group-item-background-selected-rest: light-dark(
    #dcdcdc,
    #555
  );
  --basiq-color-choice-group-item-background-selected-hover: light-dark(
    #d0d0d0,
    #606060
  );
  --basiq-color-choice-group-item-background-selected-pressed: light-dark(
    #c4c4c4,
    #707070
  );
  --basiq-color-choice-group-item-background-unselected-hover: light-dark(
    #e8e8e8,
    #404040
  );
  --basiq-color-choice-group-item-background-unselected-pressed: light-dark(
    #ddd,
    #505050
  );
}

.status {
  margin-top: 16px;
}

.status button {
  margin-top: 8px;
  padding: 8px 16px;
  border: 1px solid var(--basiq-color-border-control);
  border-radius: 8px;
  background: var(--basiq-color-surface-base);
  color: var(--basiq-color-content-default);
  cursor: pointer;
}

.ranking-list {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 320px), 1fr));
  gap: 16px 12px;
  margin: 16px 0;
  padding: 0;
  list-style: none;
}

.ranked-joke {
  min-width: 0;
}

@media (min-width: 700px) {
  /* 順位・お題・ボケ・フッターの4行を、同じ段のカードで共有する。 */
  .ranked-joke {
    display: grid;
    grid-row: span 4;
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: subgrid;
  }

  .rank-card {
    grid-row: 1 / -1;
    grid-template-rows: subgrid;
  }
}

@media (max-width: 699px) {
  .ranking-list {
    grid-template-columns: 1fr;
  }

  .ranked-joke {
    box-sizing: border-box;
    width: min(100%, var(--post-card-max-width));
    justify-self: center;
  }
}

@media (max-width: 479px) {
  .ranking-page {
    padding-inline: 16px;
  }
}
</style>
