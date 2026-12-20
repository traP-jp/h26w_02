<script setup lang="ts">
import { computed } from 'vue'

import { BasiqAvatar } from 'basiq-ui'

import type { components } from '../types/openapi'

const props = defineProps<{
  author: components['schemas']['Message']['author']
  fallbackName?: string
}>()

const name = computed(() => props.author?.name ?? props.fallbackName)
const label = computed(() =>
  props.author ? `@${props.author.name}` : (props.fallbackName ?? '匿名')
)
</script>

<template>
  <span class="traq-author" :title="label">
    <BasiqAvatar
      v-if="name"
      class="avatar"
      :src="`https://q.trap.jp/api/v3/public/icon/${encodeURIComponent(name)}`"
      :name="name"
      alt=""
      :size="20"
    />
    <span class="traq-id">{{ label }}</span>
  </span>
</template>

<style scoped>
.traq-author {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  width: fit-content;
  max-width: 100%;
  min-width: 0;
}

.avatar {
  flex-shrink: 0;
}

.traq-id {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
