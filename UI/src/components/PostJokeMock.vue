<script setup lang="ts">
import { ref } from 'vue'
import PostJoke from '../lib/PostJoke.vue'
const showPostJoke = ref(false)
</script>

<template>
    <NButton type="primary" @click="showPostJoke = true">
        ボケを投稿
    </NButton>

    <PostJoke v-model:show="showPostJoke" />
</template>