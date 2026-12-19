<script setup lang="ts">
import { BasiqAvatar } from 'basiq-ui'

import type { components } from '../types/openapi'

defineProps<{ author: components['schemas']['Message']['author'] }>()
</script>

<template>
  <span class="traq-author" :title="author ? `@${author.name}` : undefined">
    <BasiqAvatar
      v-if="author"
      class="avatar"
      :src="`https://q.trap.jp/api/v3/public/icon/${encodeURIComponent(author.name)}`"
      :name="author.name"
      alt=""
      :size="20"
    />
    <span class="traq-id">{{ author ? `@${author.name}` : '匿名' }}</span>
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
