<script setup lang="ts">
const menus = [
  { label: '投稿を見る', to: '/' },
  //{ label: 'test', to: '/hello' }
  { label: 'お題一覧', to: '/odai' },
  { label: 'ランキング', to: '/ranking' },
  { label: '検索', to: '/search' },
  { label: 'test:お題を投稿する', to: '/odai/post' },
  { label: 'test:ボケを投稿する', to: '/boke/post' },
  { label: 'test:health', to: '/health' }
]
</script>

<template>
  <aside class="sidebar">
    <div>(ここにいい感じのロゴを配置)</div>
    <ul>
      <li v-for="value in menus" :key="value.to" class="sidebar-item">
        <RouterLink :to="value.to">{{ value.label }}</RouterLink>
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

.sidebar ul {
  padding-left: 0;
}

@media (max-width: 1023px) {
  .sidebar {
    position: static;
    height: auto;
    padding: 8px 16px;
    overflow-y: visible;
  }

  .sidebar > div {
    display: none;
  }

  .sidebar ul {
    display: flex;
    gap: 4px;
    margin: 0;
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
