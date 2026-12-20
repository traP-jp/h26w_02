<script setup lang="ts">
import type { components } from '../types/openapi'
import JokeCard from './JokeCard.vue'

withDefaults(
  defineProps<{
    jokes: components['schemas']['Joke'][]
    showPromptLink?: boolean
  }>(),
  { showPromptLink: true }
)
</script>

<template>
  <div class="joke-grid">
    <JokeCard
      v-for="joke in jokes"
      :key="joke.id"
      :post="joke"
      :show-prompt-link="showPromptLink"
      class="aligned-card"
    />
  </div>
</template>

<style scoped>
.joke-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 320px), 1fr));
  gap: 12px;
  min-width: 0;
}

@media (min-width: 700px) {
  .aligned-card {
    grid-row: span 3;
    grid-template-rows: subgrid;
  }
}

@media (max-width: 699px) {
  .joke-grid {
    grid-template-columns: minmax(0, 1fr);
    justify-items: center;
  }
}
</style>
