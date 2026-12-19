<script setup lang="ts">
import { BasiqCard } from 'basiq-ui'

import type { components } from '../types/openapi'
import MarkdownContent from './MarkdownContent.vue'
import TraqAuthor from './TraqAuthor.vue'

withDefaults(
  defineProps<{
    prompt: components['schemas']['Prompt']
    showAuthor?: boolean
  }>(),
  { showAuthor: false }
)
</script>

<template>
  <BasiqCard class="prompt-card">
    <MarkdownContent class="prompt-body" :content="prompt.message.content" />
    <footer v-if="showAuthor || $slots.action" class="prompt-footer">
      <div v-if="showAuthor" class="author">
        <TraqAuthor :author="prompt.message.author" />
      </div>
      <div class="actions"><slot name="action" /></div>
    </footer>
  </BasiqCard>
</template>

<style scoped>
.prompt-card {
  min-width: 0;
  border: 1px solid var(--basiq-color-border-separator);
  border-radius: 8px;
  background: var(--basiq-color-surface-base);
}

.prompt-body {
  min-width: 0;
  overflow-wrap: anywhere;
  overflow-x: auto;
  font-size: 1.1rem;
  font-weight: 600;
}

.prompt-body :deep(> :last-child) {
  margin-bottom: 0;
}

.prompt-body :deep(img) {
  max-width: 100%;
  height: auto;
}

.prompt-body :deep(pre) {
  overflow-x: auto;
}

.prompt-footer {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: center;
  gap: 8px 12px;
  margin-top: 10px;
  border-top: 1px solid var(--border);
  padding-top: 8px;
  color: var(--text);
  font-size: 0.72rem;
}

.author {
  display: flex;
  align-items: center;
  justify-self: end;
  justify-content: flex-end;
  width: min(100%, 22ch);
  min-width: 0;
  text-align: right;
}

.actions {
  grid-column: 2;
  justify-self: end;
  min-width: 0;
}
</style>
