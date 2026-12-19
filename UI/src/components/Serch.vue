<script setup lang="ts">
import { ref } from 'vue'

import { NButton, NCard, NFlex, NInput, NInputGroup, NText } from 'naive-ui'

const serchBody = ref('')
const searchResults = ref<Array<{ id: number; title: string }>>([])

function handleSerchEnter(e: KeyboardEvent) {
  if (e.isComposing) return
  handleSearch()
}

function handleSearch() {
  console.log('検索:', serchBody.value)
  searchResults.value = [
    { id: 1, title: '検索結果1' },
    { id: 2, title: '検索結果2' },
    { id: 3, title: '検索結果3' }
  ]
}
</script>

<template>
  <NCard class="serch-card" :bordered="false">
    <NFlex vertical>
      <NInputGroup class="serch-bar">
        <NInput
          v-model:value="serchBody"
          placeholder="キーワード..."
          clearable
          @keydown.enter="handleSerchEnter"
        />
        <NButton
          type="primary"
          :disabled="!serchBody.trim()"
          @click="handleSearch"
        >
          検索
        </NButton>
      </NInputGroup>
      <NText>人かお題で検索できます</NText>
    </NFlex>
    <NFlex vertical>
      <!-- demo -->
      <div v-for="item in searchResults" :key="item.id">
        <div>{{ item.id }}:{{ item.title }}</div>
      </div>
    </NFlex>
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
</style>
