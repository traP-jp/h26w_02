<script setup lang="ts">
import { RouterView } from 'vue-router'

import Sidebar from './components/Sidebar.vue'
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
</template>
