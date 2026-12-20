<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'

import { useStamps } from '../composables/useStamps'

const { session, busy, disconnect } = useStamps()
const route = useRoute()

const menuOpen = ref(false)

const menus = [
  { label: '投稿を見る', to: '/' },
  { label: 'お題一覧', to: '/odai' },
  { label: 'ランキング', to: '/ranking' },
  { label: '検索', to: '/search' },
  { label: 'お題を投稿する', to: '/odai/post' },
  { label: 'ボケを投稿する', to: '/boke/post' },
  { label: 'test:health', to: '/health' }
]

const toggleMenu = () => {
  menuOpen.value = !menuOpen.value
}

const closeMenu = () => {
  menuOpen.value = false
}

const onKeydown = (event: KeyboardEvent) => {
  if (event.key === 'Escape') closeMenu()
}

watch(
  () => route.path,
  () => closeMenu()
)

onMounted(() => document.addEventListener('keydown', onKeydown))
onBeforeUnmount(() => document.removeEventListener('keydown', onKeydown))
</script>

<template>
  <aside class="sidebar">
    <RouterLink class="brand" to="/" aria-label="boQete ホーム">
      <img src="/boQete.png" width="52" height="52" alt="" />
      <span>boQete</span>
    </RouterLink>
    <ul class="desktop-nav">
      <li v-for="value in menus" :key="value.to" class="sidebar-item">
        <RouterLink :to="value.to">{{ value.label }}</RouterLink>
      </li>
      <li v-if="session.connected" class="sidebar-item">
        <button type="button" :disabled="busy" @click="disconnect">
          草スタンプの連携を解除
        </button>
      </li>
    </ul>

    <div class="mobile-bar">
      <button
        type="button"
        class="hm-btn"
        :class="{ open: menuOpen }"
        :aria-expanded="menuOpen"
        aria-controls="mobile-menu"
        :aria-label="menuOpen ? 'メニューを閉じる' : 'メニューを開く'"
        @click="toggleMenu"
      >
        <span class="hm-wrap" aria-hidden="true">
          <span class="hm-lines">
            <span class="hm-line top"></span>
            <span class="hm-line mid"></span>
            <span class="hm-line bot"></span>
          </span>
        </span>
      </button>
    </div>

    <nav
      id="mobile-menu"
      class="mobile-menu"
      :class="{ open: menuOpen }"
      aria-label="メニュー"
    >
      <ul>
        <li
          v-for="(value, index) in menus"
          :key="value.to"
          :style="{ '--i': index }"
        >
          <RouterLink :to="value.to" @click="closeMenu">{{
            value.label
          }}</RouterLink>
        </li>
        <li v-if="session.connected">
          <button type="button" :disabled="busy" @click="disconnect">
            草スタンプの連携を解除
          </button>
        </li>
      </ul>
    </nav>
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

.mobile-bar,
.mobile-menu {
  display: none;
}

@media (max-width: 1023px) {
  .sidebar {
    position: sticky;
    top: 0;
    z-index: 20;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    height: auto;
    padding: 8px 16px;
    overflow: visible;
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

  .desktop-nav {
    display: none;
  }

  .mobile-bar {
    position: relative;
    z-index: 30;
    display: flex;
    justify-content: flex-end;
  }

  .hm-btn {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 54px;
    height: 42px;
    padding: 0;
    border: 0;
    background: none;
    color: #000;
    cursor: pointer;
    -webkit-tap-highlight-color: transparent;
  }

  .hm-btn:focus-visible {
    outline: 2px solid #000;
    outline-offset: 2px;
  }

  .hm-wrap {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 26px;
    height: 18px;
    transition: transform 0.5s cubic-bezier(0.68, -0.6, 0.32, 1.6);
  }

  .hm-btn.open .hm-wrap {
    transform: rotate(180deg);
  }

  .hm-lines {
    position: relative;
    width: 100%;
    height: 100%;
  }

  .hm-line {
    position: absolute;
    left: 0;
    width: 100%;
    height: 2px;
    border-radius: 1px;
    background: #000;
    transition:
      top 0.4s cubic-bezier(0.68, -0.6, 0.32, 1.6),
      bottom 0.4s cubic-bezier(0.68, -0.6, 0.32, 1.6),
      transform 0.4s cubic-bezier(0.68, -0.6, 0.32, 1.6),
      opacity 0.25s ease;
  }

  .hm-line.top {
    top: 0;
  }

  .hm-line.mid {
    top: 50%;
    transform: translateY(-50%);
  }

  .hm-line.bot {
    bottom: 0;
  }

  .hm-btn.open .hm-line.top {
    top: 50%;
    transform: translateY(-50%) rotate(45deg);
  }

  .hm-btn.open .hm-line.mid {
    transform: translateY(-50%) scaleY(0);
    opacity: 0;
  }

  .hm-btn.open .hm-line.bot {
    top: 50%;
    bottom: auto;
    transform: translateY(-50%) rotate(-45deg);
  }

  .mobile-menu {
    position: fixed;
    inset: 0;
    z-index: 15;
    display: flex;
    flex-direction: column;
    width: 100%;
    height: 100dvh;
    overflow-y: auto;
    padding: 0 24px;
    box-sizing: border-box;
    background: var(--yellow);
    opacity: 0;
    visibility: hidden;
    pointer-events: none;
    transform: translate3d(0, -100%, 0);
    transition:
      opacity 0.28s ease,
      transform 0.42s cubic-bezier(0.22, 0.9, 0.24, 1),
      visibility 0s linear 0.42s;
  }

  .mobile-menu.open {
    opacity: 1;
    visibility: visible;
    pointer-events: auto;
    transform: translate3d(0, 0, 0);
    transition-delay: 0s;
  }

  .mobile-menu ul {
    width: 100%;
    margin: auto 0;
    padding: 0;
    list-style: none;
  }

  .mobile-menu li {
    opacity: 0;
    transform: translate3d(0, 10px, 0);
    transition:
      opacity 0.3s ease,
      transform 0.4s cubic-bezier(0.68, -0.6, 0.32, 1.6);
  }

  .mobile-menu.open li {
    opacity: 1;
    transform: translate3d(0, 0, 0);
    transition-delay: calc(var(--i, 0) * 30ms + 60ms);
  }

  .mobile-menu a,
  .mobile-menu button {
    display: block;
    width: 100%;
    padding: 18px 0;
    border: 0;
    background: transparent;
    color: #000;
    font-size: clamp(24px, 7vw, 32px);
    font-weight: bold;
    text-align: center;
    text-decoration: none;
    cursor: pointer;
    -webkit-tap-highlight-color: transparent;
  }
}
</style>
