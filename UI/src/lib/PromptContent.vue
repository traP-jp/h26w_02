<script setup lang="ts">
import { computed, ref } from 'vue'

import type { components } from '../types/openapi'
import { hasMarkdownImage } from './markdown'
import MarkdownContent from './MarkdownContent.vue'

const props = defineProps<{ message: components['schemas']['Message'] }>()
const failedUrl = ref<string | null>(null)

const imageUrl = computed(() => {
  const { imageUrl, content } = props.message
  if (!imageUrl || !/^https?:\/\//i.test(imageUrl)) return null
  // Markdown に埋め込まれた画像は元の位置と代替テキストを保つ。
  return hasMarkdownImage(content, imageUrl) ? null : imageUrl
})

const caption = computed(() => {
  const { content } = props.message
  if (!imageUrl.value) return content
  // traQ の添付画像 URL だけの行は、画像と重ねて表示しない。
  return content
    .split('\n')
    .filter(line => line.trim() !== imageUrl.value)
    .join('\n')
    .trim()
})
</script>

<template>
  <div class="prompt-content">
    <template v-if="imageUrl">
      <p v-if="failedUrl === imageUrl" class="image-error">
        画像を読み込めませんでした
      </p>
      <img
        v-else
        :key="imageUrl"
        class="prompt-image"
        :src="imageUrl"
        alt="お題の画像"
        loading="lazy"
        referrerpolicy="no-referrer"
        @error="failedUrl = imageUrl"
      />
    </template>
    <MarkdownContent v-if="caption" class="caption" :content="caption" />
  </div>
</template>

<style scoped>
.prompt-content {
  min-width: 0;
}

.prompt-image {
  display: block;
  width: 100%;
  max-height: 240px;
  object-fit: contain;
  border-radius: 5px;
  background: var(--basiq-color-surface-container);
}

/* ボケのカード内では、お題文の高さを引いた残りを画像に使う。 */
.framed:has(> .prompt-image) {
  display: grid;
  align-self: stretch;
  grid-template-rows: minmax(100px, 1fr) auto;
}

.framed .prompt-image {
  contain: size;
  height: 100%;
  max-height: none;
  min-height: 0;
}

.image-error {
  color: var(--basiq-color-content-subtle);
  font-size: 0.85rem;
  font-weight: 400;
}

.caption:not(:first-child) {
  margin-top: 8px;
}

.caption :deep(> :last-child) {
  margin-bottom: 0;
}

.caption :deep(img) {
  max-width: 100%;
  max-height: 240px;
  object-fit: contain;
}

/* Markdown 内の画像にも、4:3 の枠内で本文 2 行分の余裕を持たせる。 */
.framed .caption:has(img) {
  container-type: inline-size;
}

.framed .caption :deep(img) {
  max-height: calc(75cqi - 2lh);
}
</style>
