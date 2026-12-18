<script setup lang="ts">
import { ref, watch } from 'vue'
import type { RankingMetric } from '../types/statistics'
import { BasiqChoiceGroup, BasiqChoiceGroupItem } from 'basiq-ui'
import { NCard, NFlex, NH1 } from 'naive-ui'

import { useRanking } from '../composables/useRanking'

const scope = ref<RankingMetric>('w')
const { items, loading, error, fetchRanking } = useRanking()

watch(
  scope,
  metric => {
    fetchRanking({ limit: 5, metric })
  },
  { immediate: true }
)
</script>

<template>
  <NCard class="ranking-card" :bordered="false">
    <NFlex vertical>
      <NH1>ランキング</NH1>
      <div>検索範囲</div>
      <BasiqChoiceGroup
        v-model="scope"
        aria-label="表示内容"
        :allowEmptySelection="false"
        :disabled="false"
        loop
        orientation="horizontal"
      >
        <BasiqChoiceGroupItem
          value="w"
          aria-label="w"
        >
          :w:
        </BasiqChoiceGroupItem>
        <BasiqChoiceGroupItem
          value="total"
          aria-label="すべての反応"
        >
          All
        </BasiqChoiceGroupItem>
      </BasiqChoiceGroup>
      <div v-if="loading">読み込み中...</div>
      <div v-else-if="error">{{ error }}</div>
      <div v-else-if="items.length === 0">データがありません</div>
      <NFlex v-else class="ranking-result" vertical :size="12">
        <div v-for="(item, index) in items" :key="item.id">
          <div>第{{ index + 1 }}位</div>
          <div>お題:{{ item.prompt.message.content }}</div>
          <div>{{ item.message.content }}</div>
          <div>
            ({{
              item.message.author ? item.message.author.displayName : '匿名'
            }})
          </div>
        </div>
      </NFlex>
    </NFlex>
  </NCard>
</template>

<style scoped>
.ranking-result {
  margin: 10px;
}
</style>
