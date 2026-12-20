<script setup lang="ts">
import { getPrompts } from '../api/prompt'
import { searchPrompts } from '../api/statistics'
import type { PageLoader } from '../composables/usePostList'
import type { prompt } from '../types/prompt'
import OdaiCard from './OdaiCard.vue'
import PostList from './PostList.vue'

const props = defineProps<{ title: string; history?: boolean }>()

const loadPage: PageLoader<prompt> = query => {
  if (props.history) {
    return searchPrompts(query.authorId ? query : { ...query, anonymous: true })
  }
  return getPrompts(query)
}
</script>

<template>
  <PostList :title="title" kind="お題" :history="history" :load-page="loadPage">
    <template v-if="$slots.actions" #actions="actions">
      <slot name="actions" v-bind="actions" />
    </template>
    <template #default="{ items }">
      <OdaiCard v-for="prompt in items" :key="prompt.id" :prompt="prompt">
        <template #action>
          <RouterLink
            class="prompt-action"
            :to="{ name: 'prompt-jokes', params: { promptId: prompt.id } }"
          >
            このお題のボケを見る →
          </RouterLink>
        </template>
      </OdaiCard>
    </template>
  </PostList>
</template>

<style scoped>
.prompt-action {
  display: inline-block;
  font-size: 0.85rem;
  color: var(--basiq-color-content-default);
  text-decoration: underline;
  text-underline-offset: 2px;
}

.prompt-action:focus-visible {
  outline: 2px solid var(--basiq-color-content-default);
  outline-offset: 2px;
}
</style>
