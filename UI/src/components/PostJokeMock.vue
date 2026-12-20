<script setup lang="ts">
import { ref } from 'vue'

import { BasiqButton } from 'basiq-ui'

import PostJoke from '../lib/PostJoke.vue'

const showPostJoke = ref(false)
</script>

<template>
  <BasiqButton class="post-button" @click="showPostJoke = true">
    ボケを投稿
  </BasiqButton>

  <PostJoke v-model:show="showPostJoke" />
</template>

<style scoped>
.post-button {
  margin: 10px;
  --basiq-color-button-background-accent-solid-rest: var(--yellow);
  --basiq-color-button-background-accent-solid-hover: var(--yellow-shadow);
  --basiq-color-button-background-accent-solid-pressed: var(--yellow-shadow);
  --basiq-color-button-content-accent-solid: #333;
}
</style>
