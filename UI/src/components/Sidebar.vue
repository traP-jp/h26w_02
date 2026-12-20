<script setup lang="ts">
import { useStamps } from '../composables/useStamps'

const { session, busy, disconnect } = useStamps()

const menus = [
  { label: '投稿を見る', to: '/' },
  { label: 'お題一覧', to: '/odai' },
  { label: 'ランキング', to: '/ranking' },
  { label: '検索', to: '/search' },
  { label: 'お題を投稿する', to: '/odai/post' },
  { label: 'ボケを投稿する', to: '/boke/post' },
  { label: 'test:health', to: '/health' }
]
</script>

<template>
  <aside class="sidebar">
    <RouterLink class="brand" to="/" aria-label="boQete ホーム">
      <img src="/boQete.png" width="52" height="52" alt="" />
      <span>boQete</span>
    </RouterLink>
    <ul>
      <li v-for="value in menus" :key="value.to" class="sidebar-item">
        <RouterLink :to="value.to">{{ value.label }}</RouterLink>
      </li>
      <li v-if="session.connected" class="sidebar-item">
        <button type="button" :disabled="busy" @click="disconnect">
          草スタンプの連携を解除
        </button>
      </li>
    </ul>
  </aside>
</template>

<style scoped>
.sidebar {
  position: sticky;
  top: 0;
  height: 100dvh;
  background: var(--yellow);
  padding: 20px;
  box-sizing: border-box;
  overflow-y: auto;
}

.brand {
  display: flex;
  align-items: center;
  gap: 12px;
  width: fit-content;
  margin-left: 10px;
  color: #2b2b2b;
  font-size: 28px;
  font-weight: 800;
  letter-spacing: -0.04em;
  text-decoration: none;
}

.brand img {
  border-radius: 24%;
}

.sidebar-item {
  list-style: none;
  margin-top: 20px;
  margin-bottom: 20px;
  margin-left: 10px;
  border-radius: 8px;
  transition: box-shadow 0.2s;
}

.sidebar-item a {
  display: block;
  text-decoration: none;
  font-size: 20px;
  font-weight: bold;
  padding: 16px 12px 16px 24px;
  color: inherit;
}

.sidebar-item:hover {
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  background: var(--yellow-shadow);
}

.sidebar-item button {
  padding: 8px 12px;
  border: 0;
  color: inherit;
  background: transparent;
  cursor: pointer;
}

.sidebar ul {
  padding-left: 0;
}

@media (max-width: 1023px) {
  .sidebar {
    display: flex;
    align-items: center;
    gap: 8px;
    position: static;
    height: auto;
    padding: 0;
    overflow-y: visible;
  }

  .brand {
    margin-left: 0;
  }

  .brand img {
    width: 36px;
    height: 36px;
  }

  .brand span {
    display: none;
  }

  .sidebar ul {
    display: flex;
    gap: 4px;
    margin: 0;
    padding: 16px;
    overflow-x: auto;
  }

  .sidebar-item {
    flex: none;
    margin: 0;
  }

  .sidebar-item a {
    padding: 8px 12px;
    font-size: 16px;
    white-space: nowrap;
  }
}
</style>
