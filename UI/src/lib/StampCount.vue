<script setup lang="ts">
import { computed, ref, watch } from 'vue'

import wImage from '../assets/w.png'
import { useStamps } from '../composables/useStamps'
import type { components } from '../types/openapi'

const props = defineProps<{
  post: components['schemas']['Joke']
  metric: 'w' | 'total'
}>()
const { session, busy, stamp } = useStamps()
const added = ref(0)
const count = computed(() => props.post.wStampCount + added.value)
const label = computed(() =>
  session.value.connected
    ? 'traQ で草スタンプを付ける'
    : 'traQ の書き込みを許可して草スタンプを使う'
)
const reverse = ref(false)
watch(count, (next, previous) => {
  reverse.value = next < previous
})
watch(
  () => props.post,
  () => {
    added.value = 0
  }
)

async function add() {
  const post = props.post
  if ((await stamp(post.id)) && props.post === post) added.value++
}
</script>

<template>
  <span v-if="metric === 'total'" class="stamp-count">
    <span class="stamp-label">スタンプ数</span>
    <strong>{{ post.totalStampCount + added }}</strong>
  </span>
  <component
    v-else
    :is="session.available ? 'button' : 'span'"
    :type="session.available ? 'button' : undefined"
    class="stamp-count reaction"
    :class="{ stamped: added > 0 }"
    :disabled="session.available && busy"
    :aria-label="session.available ? `${label}（現在${count}個）` : undefined"
    @click="add"
  >
    <img
      :key="added"
      :class="{ pressed: added > 0 }"
      :src="wImage"
      alt="草スタンプ"
      draggable="false"
    />
    <strong class="count" aria-live="polite">
      <Transition :name="reverse ? 'down' : 'up'">
        <span :key="count">{{ count }}</span>
      </Transition>
    </strong>
  </component>
</template>

<style scoped>
@font-face {
  font-family: 'Stamp Inter';
  font-weight: 700;
  font-display: swap;
  src: url('@fontsource/inter/files/inter-latin-700-normal.woff2')
    format('woff2');
}

.stamp-count {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  white-space: nowrap;
  color: var(--text-h);
  font-size: 0.9rem;
  line-height: 1;
}

.stamp-label {
  color: var(--basiq-color-content-subtle);
  font-size: 0.75rem;
  font-weight: 600;
}

/* traQ の標準テーマ。boQete のルート文字サイズに左右されないよう px で指定。 */
.reaction {
  --stamp-ink: #49535b;
  --stamp-surface: #e2e5e9;
  --stamp-mine: rgb(0 91 172 / 30%);
  font-family: 'Stamp Inter', sans-serif;
  letter-spacing: normal;
  line-height: 1.5;
}

@media (prefers-color-scheme: dark) {
  .reaction {
    --stamp-ink: #f2f5f8;
    --stamp-surface: #1a242d;
    --stamp-mine: rgb(72 153 249 / 30%);
  }
}

.reaction {
  box-sizing: border-box;
  height: 24px;
  padding: 2px 8px 2px 4px;
  gap: 6px;
  font-size: 14px;
  border: 0;
  border-radius: 4px;
  color: color-mix(in srgb, var(--stamp-ink) 60%, transparent);
  background: var(--stamp-surface);
  user-select: none;
  cursor: not-allowed;
}

.reaction img {
  width: 20px;
  height: 20px;
  object-fit: contain;
}

button.reaction {
  position: relative;
  cursor: pointer;
}

button.reaction::after {
  content: '';
  position: absolute;
  inset: -6px -4px;
}

button.reaction:disabled {
  cursor: wait;
}

.reaction.stamped {
  background: var(--stamp-mine);
}

.reaction.stamped,
.reaction:hover,
button.reaction:focus-visible {
  color: var(--stamp-ink);
}

button.reaction:focus-visible {
  outline: 2px solid currentColor;
  outline-offset: 2px;
}

.count {
  position: relative;
  height: 100%;
  overflow: hidden;
  font-weight: 700;
}

.count span {
  display: block;
}

@media (prefers-reduced-motion: no-preference) {
  .pressed {
    animation: press 500ms ease;
  }

  .up-leave-active,
  .down-leave-active {
    position: absolute;
    inset: 0;
  }

  .up-enter-active,
  .up-leave-active,
  .down-enter-active,
  .down-leave-active {
    transition: transform 300ms cubic-bezier(0.175, 0.885, 0.32, 1.275);
  }

  .up-enter-from,
  .down-leave-to {
    transform: translateY(100%);
  }

  .up-leave-to,
  .down-enter-from {
    transform: translateY(-100%);
  }
}

@keyframes press {
  from {
    transform: scale(0.7);
  }
  50% {
    transform: scale(1.1);
  }
  to {
    transform: scale(1);
  }
}
</style>
