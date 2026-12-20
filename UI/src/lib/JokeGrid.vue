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
  grid-template-columns: minmax(0, 1fr);
  justify-items: center;
  container-type: inline-size;
  gap: 12px;
  min-width: 0;
}

@media (min-width: 700px) {
  .joke-grid {
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 320px), 1fr));
  }

  .aligned-card {
    grid-row: span 3;
    grid-template-rows: subgrid;
  }

  @container (652px <= width < 984px) {
    .aligned-card:nth-child(2n + 1):last-child {
      translate: calc((100cqi + 12px) / 4);
    }
  }

  @container (width >= 984px) {
    .aligned-card:nth-child(3n + 1):last-child {
      translate: calc((100cqi + 12px) / 3);
    }

    .aligned-card:nth-child(3n + 1):nth-last-child(2) {
      translate: calc((100cqi + 12px) / 12);
    }

    .aligned-card:nth-child(3n + 2):last-child {
      translate: calc((100cqi + 12px) / 4);
    }
  }
}
</style>
