<script setup lang="ts">
import { onMounted, onUnmounted, ref, shallowRef } from 'vue'

import { getCurrentPrompt } from '../api/prompt'
import type { prompt } from '../types/prompt'
import OdaiCard from './OdaiCard.vue'
import PostButton from './PostButton.vue'
import PostJoke from './PostJoke.vue'

defineProps<{ signedIn: boolean }>()
const emit = defineEmits<{ posted: [] }>()

const current = shallowRef<prompt>()
const loading = ref(false)
const error = ref(false)
const writing = ref(false)

async function refresh() {
  // 入力中に traQ から戻っても、投稿先のお題を差し替えない。
  if (loading.value || writing.value || document.hidden) return
  loading.value = true
  error.value = false
  try {
    current.value = await getCurrentPrompt()
  } catch {
    current.value = undefined
    error.value = true
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  refresh()
  document.addEventListener('visibilitychange', refresh)
})
onUnmounted(() => document.removeEventListener('visibilitychange', refresh))
</script>

<template>
  <section aria-labelledby="current-heading" class="current">
    <header>
      <h1 id="current-heading">最近のお題</h1>
      <span v-if="!error" class="source">#gps/ogiri</span>
      <button
        class="refresh"
        type="button"
        :disabled="loading"
        @click="refresh"
      >
        {{ loading ? '更新中…' : '更新' }}
      </button>
    </header>
    <OdaiCard v-if="current" :prompt="current" />
    <p v-else-if="error" role="alert">最近のお題を取得できませんでした。</p>
    <p v-else-if="loading" role="status">お題を読み込み中です。</p>
    <p v-else>最近のお題はありません。</p>
    <PostButton
      v-if="current"
      class="answer"
      :disabled="loading"
      @click="writing = true"
    >
      このお題にボケる
    </PostButton>
    <PostJoke
      v-if="current"
      :key="current.id"
      v-model:show="writing"
      :prompt="current"
      :signed-in="signedIn"
      @posted="emit('posted')"
    />
  </section>
</template>

<style scoped>
.current {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 12px;
}

header {
  display: grid;
  grid-template-columns: auto 1fr auto;
  align-items: center;
  column-gap: 16px;
}

.answer {
  justify-self: end;
}

h1 {
  margin: 0;
  font-size: 28px;
}

.source {
  font-size: 0.8rem;
  color: var(--basiq-color-content-subtle);
}

.refresh {
  grid-column: 3;
  background: transparent;
  color: var(--basiq-color-content-default);
  cursor: pointer;
  font-size: 0.8rem;
  padding: 6px 12px;
  border: 1px solid var(--basiq-color-border-control);
  border-radius: 6px;
}

.refresh:hover {
  background: var(--basiq-color-surface-base);
}

@media (max-width: 399px) {
  .source {
    grid-area: 2 / 1 / 3 / 3;
  }

  .refresh {
    grid-row: 1 / 3;
  }
}
</style>
