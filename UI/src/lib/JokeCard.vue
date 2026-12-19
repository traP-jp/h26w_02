<script setup lang="ts">
import wImage from '../assets/w.png'
import type { components } from '../types/openapi'
import MarkdownContent from './MarkdownContent.vue'
import PromptContent from './PromptContent.vue'
import TraqAuthor from './TraqAuthor.vue'

withDefaults(
  defineProps<{
    post: components['schemas']['Joke']
    showPrompt?: boolean
    rank?: number
    rankMetric?: 'w' | 'total'
  }>(),
  { showPrompt: true, rankMetric: 'w' }
)
</script>

<template>
  <article class="post-card">
    <div v-if="rank !== undefined" class="ranking-header">
      <strong class="rank-badge">第{{ rank }}位</strong>
      <span
        class="rank-score"
        :aria-label="`${rankMetric === 'w' ? '草スタンプ' : '全スタンプ'} ${rankMetric === 'w' ? post.wStampCount : post.totalStampCount} 件`"
      >
        <img v-if="rankMetric === 'w'" :src="wImage" alt="" />
        <span v-else class="rank-metric-label">スタンプ数</span>
        <strong>{{
          rankMetric === 'w' ? post.wStampCount : post.totalStampCount
        }}</strong>
      </span>
    </div>
    <section v-if="showPrompt" class="prompt" aria-label="お題">
      <RouterLink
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
      <span class="w-count" :aria-label="`草スタンプ ${post.wStampCount} 件`">
        <img :src="wImage" alt="" />
        <strong>{{ post.wStampCount }}</strong>
      </span>
      <div class="author">
        <TraqAuthor :author="post.message.author" />
      </div>
      <a
        v-if="!post.message.id.startsWith('demo-')"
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

.ranking-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.rank-badge {
  display: inline-flex;
  align-items: center;
  padding: 4px 8px;
  border: 1px solid var(--basiq-color-border-separator);
  border-radius: 6px;
  background: var(--basiq-color-surface-container);
  color: var(--basiq-color-content-default);
  font-size: 0.8rem;
  line-height: 1.2;
  white-space: nowrap;
}

.rank-score {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--basiq-color-content-subtle);
  font-size: 0.85rem;
}

.rank-score img {
  width: 18px;
  height: 18px;
  object-fit: contain;
}

.rank-score strong {
  color: var(--basiq-color-content-default);
  font-size: 1rem;
}

.rank-metric-label {
  font-weight: 600;
}

.prompt {
  position: relative;
  display: grid;
  align-items: center;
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

/* 本文と同じセルに重ねて、長文のときだけ 4:3 より高くする。 */
.prompt::after {
  content: '';
  grid-area: 1 / 1;
  width: 100%;
  aspect-ratio: 4 / 3;
  pointer-events: none;
}

/* API の imageUrl だけでは、本文に画像が表示されるとは限らない。 */
.prompt:not(:has(img)) {
  border-color: var(--basiq-color-border-control);

  &::before {
    position: absolute;
    inset: 7px;
    border: 1px solid var(--basiq-color-border-control);
    content: '';
    opacity: 0.65;
    pointer-events: none;
  }

  .markdown-body {
    box-sizing: border-box;
    width: 100%;
    padding: 20px 36px 20px 24px;
    text-align: left;
  }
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

.prompt:has(img) .prompt-link span {
  display: grid;
  place-items: center;
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: var(--basiq-color-surface-base);
  border: 1px solid var(--basiq-color-border-separator);
}

.prompt-link:focus-visible {
  outline: 2px solid var(--basiq-color-content-default);
  outline-offset: 2px;
}

.prompt .markdown-body {
  grid-area: 1 / 1;
  padding: 8px;
  pointer-events: none;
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
  min-width: 0;
  padding-top: 10px;
}

.answer:first-child {
  padding-top: 0;
}

.answer-text {
  color: var(--text-h);
  font-size: 1.4rem;
  font-weight: 600;
  line-height: 1.35;
  text-align: center;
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
