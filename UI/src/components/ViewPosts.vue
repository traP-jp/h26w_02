<script setup lang="ts">
import { ref } from 'vue'

type post = {
  id: number
  odai: string
  boke: string
}

const data = ref({
  posts: [
    {
      id: 1,
      odai: 'ABCに出たら嫌な問題',
      boke: 'OOPの課題でやった迷路のシミュレーション'
    },
    { id: 2, odai: 'hoge', boke: 'huga' }
  ] as post[],
  loading: false,
  error: null
})
</script>

<template>
  <div class="post-card-table">
    <h1>Posts</h1>
    <div v-if="data.loading">Loading...</div>
    <div v-if="data.error">{{ data.error }}</div>
    <article v-for="post in data.posts" :key="post.id" class="post-card">
      <h2>{{ post.odai }}</h2>
      <h1>{{ post.boke }}</h1>
    </article>
  </div>
</template>

<style scoped>
.post-card {
  border: 1px solid #ccc; /* 枠線 */
  border-radius: 30px; /* 角を丸くする */
  padding: 16px; /* 枠と中身の間の余白 */
  background: white; /* カードの背景色 */
}

.post-card-table {
  display: grid;
  grid-template-columns: 1fr;
  gap: 16px;
}
</style>
