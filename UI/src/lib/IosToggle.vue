<script setup lang="ts">
// Vue 3.4以降の defineModel を使用（v-modelを簡単に扱えます）
const model = defineModel({ type: Boolean, default: false })

defineProps({
  disabled: {
    type: Boolean,
    default: false
  }
})
</script>

<template>
  <label class="ios-toggle" :class="{ 'is-disabled': disabled }">
    <input
      v-model="model"
      type="checkbox"
      :disabled="disabled"
      class="ios-toggle__input"
    />
    <span class="ios-toggle__slider"></span>
  </label>
</template>

<style scoped>
.ios-toggle {
  position: relative;
  display: inline-block;
  width: 51px;
  height: 31px;
  cursor: pointer;
  user-select: none;
  -webkit-tap-highlight-color: transparent;
}

.ios-toggle.is-disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

/* デフォルトのチェックボックスを隠す */
.ios-toggle__input {
  opacity: 0;
  width: 0;
  height: 0;
  position: absolute;
}

/* 背景のトラック部分 */
.ios-toggle__slider {
  position: absolute;
  inset: 0;
  background-color: #e9e9ea; /* iOS標準のOFFカラー */
  border-radius: 31px;
  transition: background-color 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}

/* 丸いツマミ部分 */
.ios-toggle__slider::before {
  content: '';
  position: absolute;
  height: 27px;
  width: 27px;
  left: 2px;
  bottom: 2px;
  background-color: #ffffff;
  border-radius: 50%;
  box-shadow:
    0 3px 8px rgba(0, 0, 0, 0.15),
    0 3px 1px rgba(0, 0, 0, 0.06);
  transition: transform 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}

/* ON状態（チェック時） */
.ios-toggle__input:checked + .ios-toggle__slider {
  background-color: #34c759; /* iOS標準のグリーン */
}

.ios-toggle__input:checked + .ios-toggle__slider::before {
  transform: translateX(20px);
}

/* キーボードフォーカス時のリング */
.ios-toggle__input:focus-visible + .ios-toggle__slider {
  outline: 2px solid #007aff;
  outline-offset: 2px;
}
</style>
