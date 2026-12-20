<script setup lang="ts">
import { onMounted, onUnmounted, useTemplateRef } from 'vue'

const emit = defineEmits<{ visible: [] }>()
const target = useTemplateRef<HTMLElement>('target')
let observer: IntersectionObserver | undefined

// カーソルごとに一度だけ通知する。追加後も末尾が見えていれば次のページも読み込む。
onMounted(() => {
  if (!target.value) return
  observer = new IntersectionObserver(
    entries => {
      if (!target.value || !entries.some(entry => entry.isIntersecting)) return
      observer?.disconnect()
      emit('visible')
    },
    { rootMargin: '0px 0px 160px' }
  )
  observer.observe(target.value)
})

onUnmounted(() => observer?.disconnect())
</script>

<template>
  <div ref="target" class="list-end" aria-hidden="true" />
</template>

<style scoped>
.list-end {
  height: 1px;
}
</style>
