<script setup lang="ts">
import { ref } from 'vue'

import { BasiqButton } from 'basiq-ui'

import { searchJokes } from '../api/statistics'
import CurrentPrompt from '../lib/CurrentPrompt.vue'
import JokeGrid from '../lib/JokeGrid.vue'
import PostJoke from '../lib/PostJoke.vue'
import PostList from '../lib/PostList.vue'

const showPostJoke = ref(false)
</script>

<template>
  <PostList title="過去の投稿" kind="ボケ" history :load-page="searchJokes">
    <template #actions="{ reload, signedIn }">
      <BasiqButton class="choose" tone="neutral" @click="showPostJoke = true">
        お題を選ぶ
      </BasiqButton>
      <PostJoke
        v-model:show="showPostJoke"
        :signed-in="signedIn"
        @posted="reload"
      />
      <CurrentPrompt :signed-in="signedIn" @posted="reload" />
    </template>
    <template #default="{ items }">
      <JokeGrid :jokes="items" />
    </template>
  </PostList>
</template>

<style scoped>
.choose {
  margin-bottom: 24px;
  filter: grayscale(1);
}
</style>
