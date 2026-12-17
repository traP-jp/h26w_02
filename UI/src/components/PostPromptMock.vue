<script setup lang="ts">
import { ref } from 'vue'
import PostPrompt from '../lib/PostPrompt.vue'
const showPostPrompt = ref(false)
</script>

<template>
    <NButton type="primary" @click="showPostPrompt = true">
        お題を投稿
    </NButton>

    <PostPrompt v-model:show="showPostPrompt" />
</template>