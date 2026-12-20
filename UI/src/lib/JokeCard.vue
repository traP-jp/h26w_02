<script setup lang="ts">
import type { components } from '../types/openapi'
import MarkdownContent from './MarkdownContent.vue'
import PromptContent from './PromptContent.vue'
import StampCount from './StampCount.vue'
import TraqAuthor from './TraqAuthor.vue'

withDefaults(
  defineProps<{
    post: components['schemas']['Joke']
    showPromptLink?: boolean
    rank?: number
    rankMetric?: 'w' | 'total'
  }>(),
  { showPromptLink: true, rankMetric: 'w' }
)
</script>

<template>
  <article class="post-card">
    <strong v-if="rank !== undefined" class="rank-badge">第{{ rank }}位</strong>
    <section class="prompt" aria-label="お題">
      <RouterLink
        v-if="showPromptLink"
        class="prompt-link"
        :to="{ name: 'prompt-jokes', params: { promptId: post.prompt.id } }"
        :aria-label="`このお題のボケを見る: ${post.prompt.message.content || '画像のお題'}`"
        ><span aria-hidden="true">↗</span></RouterLink
      >
      <PromptContent
        class="markdown-body framed"
        :message="post.prompt.message"
      />
    </section>

    <section class="answer" aria-label="ボケ">
      <MarkdownContent
        class="markdown-body answer-text"
        :content="post.message.content"
      />
    </section>

    <footer class="post-footer">
      <StampCount :post="post" :metric="rankMetric" />
      <div class="author">
        <TraqAuthor :author="post.message.author" fallback-name="BOT_boQete" />
      </div>
      <a
        :href="`https://q.trap.jp/messages/${encodeURIComponent(post.message.id)}`"
        target="_blank"
        rel="noopener noreferrer"
        >traQで開く</a
      >
    </footer>
  </article>
</template>

<style scoped>
.post-card {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 10px;
  box-sizing: border-box;
  width: 100%;
  max-width: var(--post-card-max-width);
  min-width: 0;
  padding: var(--basiq-space-300) var(--basiq-space-400);
  border: 1px solid var(--basiq-color-border-separator);
  border-radius: 8px;
  background: var(--basiq-color-surface-base);
  color: var(--basiq-color-content-default);
  font-family: var(--basiq-font-family-sans);
  overflow: hidden;
}

.rank-badge {
  place-self: center start;
  padding: 4px 8px;
  border: 1px solid var(--basiq-color-border-separator);
  border-radius: 6px;
  background: var(--basiq-color-surface-container);
  color: var(--basiq-color-content-default);
  font-size: 0.8rem;
  line-height: 1.2;
  white-space: nowrap;
}

.prompt {
  position: relative;
  display: grid;
  align-items: center;
  min-width: 0;
  border: 1px solid var(--basiq-color-border-control);
  border-radius: 8px;
  background: var(--basiq-color-surface-base);
  color: var(--basiq-color-content-default);
  font-size: 1.1rem;
  font-weight: 600;
  transition: background-color 0.15s;
}

.prompt::before {
  position: absolute;
  inset: 7px;
  border: 1px solid var(--basiq-color-border-control);
  content: '';
  opacity: 0.65;
  pointer-events: none;
}

/* 本文と同じセルに重ねて、長文のときだけ 4:3 より高くする。 */
.prompt::after {
  content: '';
  grid-area: 1 / 1;
  width: 100%;
  aspect-ratio: 4 / 3;
  pointer-events: none;
}

.prompt:has(.prompt-link:hover, .prompt-link:focus-visible) {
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
  grid-area: 1 / 1;
  box-sizing: border-box;
  width: 100%;
  padding: 20px 24px;
  text-align: left;
}

.prompt-link + .markdown-body {
  padding-right: 36px;
}

.prompt:has(img) .markdown-body {
  padding: 14px;
}

.prompt .markdown-body :deep(a) {
  position: relative;
  z-index: 2;
  pointer-events: auto;
}

.answer {
  min-width: 0;
  padding-top: 10px;
}

.answer-text {
  color: var(--text-h);
  font-size: 1.4rem;
  font-weight: 600;
  line-height: 1.35;
  text-align: center;
  overflow-y: hidden;
}

.markdown-body {
  min-width: 0;
  overflow-wrap: anywhere;
  overflow-x: auto;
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
  justify-self: end;
  justify-content: flex-end;
  width: min(100%, 22ch);
  min-width: 0;
  text-align: right;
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
