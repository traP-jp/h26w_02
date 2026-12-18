<script setup lang="ts">
import { ref, watch } from 'vue'

import { ApiError } from '../api/client'
import { getPrompt } from '../api/prompt'
import type { prompt } from '../types/prompt'

const props = defineProps({
  odaiId: {
    type: [Number, String],
    required: true
  }
})

const emit = defineEmits<{ boke: [] }>()

const odai = ref<prompt | null>(null)
const isLoading = ref(false)
const error = ref<string | null>(null)

const fetchOdai = async (odaiId: string | number) => {
  isLoading.value = true
  error.value = null
  try {
    const fetched = await getPrompt(String(odaiId))
    if (props.odaiId !== odaiId) return
    odai.value = fetched
  } catch (e) {
    if (props.odaiId !== odaiId) return
    if (e instanceof ApiError && e.status === 404) {
      error.value = 'お題が見つかりません'
    } else {
      error.value = e instanceof Error ? e.message : '取得に失敗しました'
    }
  } finally {
    if (props.odaiId === odaiId) isLoading.value = false
  }
}

watch(() => props.odaiId, fetchOdai, { immediate: true })

function formatDate(iso: string) {
  const d = new Date(iso)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}/${pad(d.getMonth() + 1)}/${pad(d.getDate())}`
}
</script>

<template>
  <article class="odai-card">
    <div v-if="isLoading">読み込み中...</div>
    <div v-else-if="error">{{ error }}</div>
    <div v-else-if="odai" class="odai">
      <div class="odai-header">
        <div v-if="odai.message.author" class="author">
          <img
            class="avatar"
            :src="`https://q.trap.jp/api/v3/public/icon/${odai.message.author.name}`"
            :alt="odai.message.author.displayName"
          />
          <div class="name-container">
            <span class="display-name">
              {{ odai.message.author.displayName }}
            </span>
            <span class="name">@{{ odai.message.author.name }}</span>
          </div>
        </div>
        <span v-else class="display-name">匿名</span>
        <time class="date" :datetime="odai.message.createdAt">
          {{ formatDate(odai.message.createdAt) }}
        </time>
      </div>

      <div class="odai-contents">
        <span class="odai-body">{{ odai.message.content }}</span>
        <img
          v-if="odai.message.imageUrl"
          class="odai-image"
          :src="odai.message.imageUrl"
          alt=""
        />
      </div>

      <div class="odai-footer">
        <a
          class="traq-link"
          :href="`https://q.trap.jp/messages/${odai.message.id}`"
          target="_blank"
          rel="noopener noreferrer"
        >
          traQで開く
        </a>
        <button class="boke-button" type="button" @click="emit('boke')">
          ボケる
        </button>
      </div>
    </div>
  </article>
</template>

<style scoped>
.odai-card {
  display: flex;
  flex-direction: column;
  padding: 1.5rem 2rem;
  border-radius: 1rem;
  background: #fff;
  color: #000;
  font-family: 'Noto Sans JP', system-ui, sans-serif;
  font-weight: 500;
}

.odai {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.odai-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
}

.author {
  display: flex;
  align-items: center;
  gap: 1rem;
}

.avatar {
  width: 2.5rem;
  height: 2.5rem;
  border-radius: 50%;
  object-fit: cover;
  background: #c3c3c3;
}

.name-container {
  display: flex;
  align-items: baseline;
  gap: 0.3rem;
}

.display-name {
  font-size: 1.5rem;
}

.name {
  font-size: 1.2rem;
  color: #333;
}

.date {
  font-size: 1rem;
}

.odai-contents {
  display: flex;
  flex-direction: column;
  gap: 0.7rem;
}

.odai-body {
  font-size: 2rem;
  line-height: 2.5rem;
}

.odai-image {
  max-width: 100%;
  border-radius: 0.5rem;
}

.odai-footer {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
}

.traq-link {
  font-size: 1rem;
  color: #6ea3d5;
  text-decoration: none;
}

.boke-button {
  height: 3rem;
  padding: 0 1.5rem;
  border: none;
  border-radius: 0.5rem;
  background: #f4b440;
  color: #000;
  font: inherit;
  font-size: 26px;
  cursor: pointer;
}
</style>
