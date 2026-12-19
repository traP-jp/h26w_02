<script setup lang="ts">
import { ref } from 'vue'

import { NButton, NCard } from 'naive-ui'

import { getHealth } from '../api/health'

const health = ref<string | null>(null)
const isLoading = ref(false)
const error = ref<string | null>(null)

const fetchHealth = async () => {
  isLoading.value = true
  error.value = null
  try {
    const fetched = await getHealth()
    health.value = fetched.status
  } catch (e) {
    error.value = e instanceof Error ? e.message : '取得に失敗しました'
  } finally {
    isLoading.value = false
  }
}
</script>

<template>
  <NCard class="health-card">
    <div v-if="isLoading">読み込み中...</div>
    <div v-else-if="error">{{ error }}</div>
    <div v-else-if="health">ステータス: {{ health }}</div>
    <NButton type="primary" @click="fetchHealth">ヘルスチェック</NButton>
  </NCard>
</template>

<style scoped>
.health-card {
  background: transparent;
}
</style>
