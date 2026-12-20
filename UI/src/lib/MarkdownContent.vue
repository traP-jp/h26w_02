<script setup lang="ts">
import { computed, ref, watchPostEffect } from 'vue'

import { layoutBreakableKatex } from '../plugins/breakable-katex'
import { renderMarkdown } from './markdown'

const props = defineProps<{ content: string }>()
const html = computed(() => renderMarkdown(props.content))
const root = ref<HTMLElement | null>(null)

watchPostEffect(onCleanup => {
  const element = root.value
  if (!element || !html.value || !element.querySelector('.breakable-katex'))
    return

  const layout = () => layoutBreakableKatex(element)
  layout()
  const observer = new ResizeObserver(layout)
  observer.observe(element)
  document.fonts.addEventListener('loadingdone', layout)
  onCleanup(() => {
    observer.disconnect()
    document.fonts.removeEventListener('loadingdone', layout)
  })
})
</script>

<template>
  <div ref="root" v-html="html"></div>
</template>
