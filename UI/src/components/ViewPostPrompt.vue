<script setup lang="ts">
import { ref } from 'vue'

import PostButton from '../lib/PostButton.vue'
import PostPrompt from '../lib/PostPrompt.vue'
import PromptList from '../lib/PromptList.vue'

const showPostPrompt = ref(false)
</script>

<template>
  <PromptList title="過去の投稿" history>
    <template #actions="{ reload, signedIn }">
      <PostButton @click="showPostPrompt = true"> お題を投稿 </PostButton>
      <PostPrompt
        v-model:show="showPostPrompt"
        :signed-in="signedIn"
        @posted="reload"
      />
    </template>
  </PromptList>
</template>
