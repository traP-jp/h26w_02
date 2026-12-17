<script setup lang="ts">
import { ref } from 'vue'
import { traQMarkdownIt } from '@traptitech/traq-markdown-it'
import type { Store } from '@traptitech/traq-markdown-it'
import '@traptitech/traq-markdown-it/index.css'
import 'katex/dist/katex.min.css'

type post = {
  id: number
  odai: string
  boke: string
}

const store: Store = {
  getUser: () => undefined,
  getChannel: () => undefined,
  getUserGroup: () => undefined,
  getMe: () => undefined,
  getStampByName: () => undefined,
  getUserByName: () => undefined,
  generateUserHref: id => `https://q.trap.jp/user/${id}`,
  generateUserGroupHref: id => `https://q.trap.jp/group/${id}`,
  generateChannelHref: id => `https://q.trap.jp/channel/${id}`,
}

const md = new traQMarkdownIt(store, undefined, 'https://q.trap.jp')

const data = ref({
  posts: [
    {
      id: 0,
      odai: 'お題',
      boke: 'ボケの本文'
    },
    {
      id: 1,
      odai: 'ABCに出たら嫌な問題',
      boke: 'OOPの課題でやった迷路のシミュレーションあああああああああああああああああああああああああああああああああああああああああああああああああああああ'
    },
    { id: 2, odai: 'hoge', boke: 'huga' },
    { id: 3, odai: '**1+2**', boke: '$\\sum_{i=1}^n i$' },
    { id: 4, odai: '$\\int_{-\\infty}^{\\infty} e^{-x^2} dx$', boke: '$= \\sqrt{\\pi}$' }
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
      <div
        class="odai markdown-body"
        v-html="md.render(post.odai).renderedText"
      ></div>
      <div
        class="boke markdown-body"
        v-html="md.render(post.boke).renderedText"
      ></div>
    </article>
  </div>
</template>

<style scoped>
.post-card-table {
  display: grid;
  grid-template-columns: 1fr;
  gap: 16px;
}

.post-card {
  display: grid;
  grid-template-rows: auto 1fr;
  min-height: 120px;
  padding: 20px;
  border: 1px solid var(--border);
  border-radius: 5px;
}

.odai {
  margin: 0;
  justify-self: start;
}

.boke {
  align-self: start;
  justify-self: stretch;
  margin-top: 12px;
  padding: 8px 12px;
  text-align: left;
}
</style>
