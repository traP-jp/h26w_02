<script setup lang="ts">
import { onMounted, ref } from 'vue'
import type { components } from '../types/openapi'
import { traQMarkdownIt } from '@traptitech/traq-markdown-it'
import type { Store } from '@traptitech/traq-markdown-it'
import '@traptitech/traq-markdown-it/index.css'
import 'katex/dist/katex.min.css'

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

type Joke = components['schemas']['Joke']
type JokePage = components['schemas']['JokePage']

type FetchPostsResult = {
  loading: boolean
  error: string | null
  value: Joke[]
}

async function fetch_posts(): Promise<FetchPostsResult> {
  const res = await fetch('/api/jokes')
  if (!res.ok) {
    return {
      loading: false,
      error: `Failed to fetch posts: ${res.status} ${res.statusText}`,
      value: []
    }
  }
  const page = (await res.json()) as JokePage
  return {
    loading: false,
    error: null,
    value: page.items
  }
}

async function fetch_posts_demo(): Promise<FetchPostsResult> {
  return {
    loading: false,
    error: null,
    value: [
      {
        id: '11111111-1111-4111-8111-111111111111',
        prompt: {
          id: '22222222-2222-4222-8222-222222222222',
          message: {
            id: '33333333-3333-4333-8333-333333333333',
            content: 'こんな図書館は嫌だ。どんな図書館？',
            imageUrl: null,
            author: null,
            createdAt: '2026-12-17T12:00:00Z'
          }
        },
        message: {
          id: '44444444-4444-4444-8444-444444444444',
          content: '本を返すと司書がため息をつく',
          imageUrl: null,
          author: {
            id: '55555555-5555-4555-8555-555555555555',
            name: 'user1',
            displayName: 'ユーザー1'
          },
          createdAt: '2026-12-17T12:05:00Z'
        },
        wStampCount: 5,
        totalStampCount: 8
      },
      {
        id: '66666666-6666-4666-8666-666666666666',
        prompt: {
          id: '77777777-7777-4777-8777-777777777777',
          message: {
            id: 'Haru_18',
            content: 'お題「traPerの誰かの弱点を教えて」',
            imageUrl: null,
            author: null,
            createdAt: '2026-12-17T13:00:00Z'
          }
        },
        message: {
          id: 'rurun',
          content: 'くあらんてぃん :q17e_real: の弱点：靴 :memo-nya: ',
          imageUrl: null,
          author: {
            id: 'rurun',
            name: 'user2',
            displayName: 'るるん（@彼女募集中）'
          },
          createdAt: '2026-12-17T13:05:00Z'
        },
        wStampCount: 2,
        totalStampCount: 3
      }
    ]
  }
}

const md = new traQMarkdownIt(store, undefined, 'https://q.trap.jp')

const useDemo = true
const data = ref<FetchPostsResult>({ loading: true, error: null, value: [] })

onMounted(async () => {
  try {
    data.value = await (useDemo ? fetch_posts_demo() : fetch_posts())
  } catch (error) {
    console.error(error)
    data.value = { loading: false, error: '投稿を読み込めませんでした。', value: [] }
  }
})
</script>

<template>
  <div class="post-card-table">
    <h1>Posts</h1>
    <div v-if="data.loading">Loading...</div>
    <div v-if="data.error">{{ data.error }}</div>
    <article v-for="post in data.value" :key="post.id" class="post-card">
      <div class="icon-container">
        <img v-if="post.message.author" :src="'https://q.trap.jp/api/v3/public/icon/'+post.message.author.id" alt="Icon" class="icon"/>
        <img v-else src="https://q.trap.jp/api/v3/public/icon/BOT_ogiri" alt="Icon" class="icon"/>
        <span v-if="post.message.author">{{ post.message.author.displayName }}</span>
        <span v-else>BOT_ogiri</span>
      </div>
      <div
        class="odai markdown-body"
        v-html="md.render(post.prompt.message.content).renderedText"
      ></div>
      <div
        class="boke markdown-body"
        v-html="md.render(post.message.content).renderedText"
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

.icon-container {
  display: flex;
  align-items: center;
}

.icon {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  margin-right: 12px;
}
</style>
