<script setup lang="ts">
//import { ref } from 'vue'
import { RouterView } from "vue-router";
import Sidebar from "./components/Sidebar.vue";
</script>

<style scoped>
.main-construct {
  display: flex;
  min-height: 100dvh;
}
.main {
  flex: 1;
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
