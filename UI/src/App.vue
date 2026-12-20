<script setup lang="ts">
import { RouterView } from 'vue-router'

import Sidebar from './components/Sidebar.vue'
import { useStamps } from './composables/useStamps'

const { notice } = useStamps()
</script>

<style scoped>
.main-construct {
  display: grid;
  grid-template-columns: clamp(240px, 25vw, 320px) minmax(0, 1fr);
  min-height: 100dvh;
}
.main {
  min-width: 0;
}

.notice {
  position: fixed;
  z-index: 10;
  bottom: 16px;
  left: 50%;
  transform: translateX(-50%);
  width: max-content;
  max-width: calc(100% - 48px);
  padding: 10px 14px;
  border-radius: 8px;
  background: #333;
  color: white;
  font-size: 0.85rem;
}

@media (max-width: 1023px) {
  .main-construct {
    display: block;
  }
}
</style>

<template>
  <div class="main-construct">
    <Sidebar />
    <main class="main">
      <RouterView />
    </main>
  </div>
  <p v-if="notice" class="notice" role="status">{{ notice }}</p>
</template>
