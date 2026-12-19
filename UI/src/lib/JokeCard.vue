<script setup lang="ts">
import { BasiqAvatar, BasiqCard } from 'basiq-ui'

import wImage from '../assets/w.png'
import type { components } from '../types/openapi'
import { renderMarkdown } from './markdown'
import 'katex/dist/katex.min.css'

defineProps<{ post: components['schemas']['Joke'] }>()

function formatPostDate(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return new Intl.DateTimeFormat('ja-JP', {
    dateStyle: 'short',
    timeStyle: 'short'
  }).format(date)
}
</script>

<template>
  <BasiqCard class="post-card">
    <div class="post-content">
      <section
        class="prompt"
        :class="{ 'prompt-text-only': !post.prompt.message.imageUrl }"
        aria-label="お題"
      >
        <a
          class="prompt-link"
          :href="`https://q.trap.jp/messages/${encodeURIComponent(post.prompt.message.id)}`"
          :aria-label="`traQでお題を見る: ${post.prompt.message.content}`"
          target="_blank"
          rel="noopener noreferrer"
          ><span aria-hidden="true">↗</span></a
        >
        <div
          class="markdown-body"
          v-html="renderMarkdown(post.prompt.message.content)"
        ></div>
      </section>

      <section class="answer" aria-label="ボケ">
        <div
          class="markdown-body answer-text"
          v-html="renderMarkdown(post.message.content)"
        ></div>
      </section>

      <footer class="post-footer">
        <span class="w-count" :aria-label="`草スタンプ ${post.wStampCount} 件`">
          <img :src="wImage" alt="" />
          <strong>{{ post.wStampCount }}</strong>
        </span>
        <div class="author">
          <BasiqAvatar
            :src="`https://q.trap.jp/api/v3/public/icon/${encodeURIComponent(post.message.author?.name ?? 'BOT_ogiri')}`"
            :name="post.message.author?.displayName ?? 'BOT_ogiri'"
            alt=""
            :size="20"
          />
          <span class="author-name">
            {{ post.message.author?.displayName ?? 'BOT_ogiri'
            }}<span v-if="post.message.author" class="author-handle">
              (@{{ post.message.author.name }})</span
            >
          </span>
          <time class="post-date" :datetime="post.message.createdAt">
            {{ formatPostDate(post.message.createdAt) }}
          </time>
        </div>
        <a
          :href="`https://q.trap.jp/messages/${encodeURIComponent(post.message.id)}`"
          target="_blank"
          rel="noopener noreferrer"
          >traQで開く</a
        >
      </footer>
    </div>
  </BasiqCard>
</template>

<style scoped>
.post-card {
  min-width: 0;
  border: 1px solid var(--basiq-color-border-separator);
  border-radius: 8px;
  background: var(--basiq-color-surface-base);
}

.post-content {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 0;
}

.prompt {
  position: relative;
  min-width: 0;
  border: 1px solid var(--basiq-color-border-separator);
  border-radius: 8px;
  background: var(--basiq-color-surface-base);
  color: var(--basiq-color-content-default);
  font-size: 1.1rem;
  font-weight: 600;
  transition:
    border-color 0.15s,
    background-color 0.15s;
}

.prompt-text-only {
  border-color: var(--basiq-color-border-control);
}

.prompt-text-only::before {
  position: absolute;
  inset: 7px;
  border: 1px solid var(--basiq-color-border-control);
  content: '';
  opacity: 0.65;
  pointer-events: none;
}

.prompt:hover,
.prompt:focus-within {
  border-color: var(--basiq-color-border-control);
  background: var(--basiq-color-button-background-neutral-outline-hover);
}

.prompt-link {
  position: absolute;
  inset: 0;
  z-index: 1;
  border-radius: inherit;
  color: var(--basiq-color-content-subtle);
  cursor: pointer;
}

.prompt-link span {
  position: absolute;
  top: 8px;
  right: 10px;
  font-size: 0.9rem;
  line-height: 1;
}

.prompt-link:focus-visible {
  outline: 2px solid var(--basiq-color-content-default);
  outline-offset: 2px;
}

.prompt .markdown-body {
  padding: 10px 36px 10px 12px;
  pointer-events: none;
}

.prompt-text-only .markdown-body {
  box-sizing: border-box;
  width: 100%;
  padding: 20px 36px 20px 24px;
  text-align: left;
}

.prompt .markdown-body :deep(a) {
  position: relative;
  z-index: 2;
  pointer-events: auto;
}

.w-count {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
  color: var(--text-h);
  font-size: 0.9rem;
  line-height: 1;
}

.w-count img {
  display: block;
  width: 20px;
  height: 20px;
  object-fit: contain;
}

.answer {
  border-top: 1px solid var(--border);
  padding-top: 10px;
}

.answer-text {
  color: var(--text-h);
  font-size: 1.4rem;
  font-weight: 600;
  line-height: 1.35;
}

.markdown-body {
  min-width: 0;
  overflow-wrap: anywhere;
}

.markdown-body :deep(> :last-child) {
  margin-bottom: 0;
}

.markdown-body :deep(img) {
  max-width: 100%;
  height: auto;
}

.markdown-body :deep(pre) {
  overflow-x: auto;
}

.post-footer {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  align-items: center;
  gap: 8px 12px;
  border-top: 1px solid var(--border);
  padding-top: 8px;
  color: var(--text);
  font-size: 0.72rem;
}

.author {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 4px 8px;
  justify-self: end;
  justify-content: flex-end;
  min-width: 0;
  text-align: right;
}

.author-name {
  color: var(--text-h);
  overflow-wrap: anywhere;
}

.post-date {
  white-space: nowrap;
}

.post-footer a {
  color: var(--basiq-color-content-default);
  text-decoration: underline;
  text-underline-offset: 2px;
  white-space: nowrap;
}

.post-footer a:hover {
  text-decoration-thickness: 2px;
}

.post-footer a:focus-visible {
  outline: 2px solid var(--basiq-color-content-default);
  outline-offset: 2px;
}
</style>
