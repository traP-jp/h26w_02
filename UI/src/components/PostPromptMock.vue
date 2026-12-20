<script setup lang="ts">
import { ref } from 'vue'

import { BasiqButton } from 'basiq-ui'

import PostPrompt from '../lib/PostPrompt.vue'
const showPostPrompt = ref(false)
</script>

<template>
  <div class="hoge">
    <BasiqButton @click="showPostPrompt = true"> お題を投稿 </BasiqButton>

    <PostPrompt v-model:show="showPostPrompt" />
  </div>
</template>

<style>
.hoge {
  margin: 10px;
  --basiq-color-button-background-accent-solid-rest: var(--yellow);
  --basiq-color-button-background-accent-solid-hover: var(--yellow-shadow);
  --basiq-color-button-background-accent-solid-pressed: var(--yellow-shadow);
  --basiq-color-button-content-accent-solid: #333;
}
</style>
