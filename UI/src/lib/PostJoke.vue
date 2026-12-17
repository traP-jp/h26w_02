<script setup lang="ts">
import { ref } from 'vue'

import { NButton, NCard, NFlex, NInput, NModal, NSwitch } from 'naive-ui'

// 親から v-model:show で開閉制御する
//解説
const show = defineModel<boolean>('show', { default: false })

const promptText = ref('___')
const jokeBody = ref('')
const anonymous = ref(true)

function postJoke() {
  if (!jokeBody.value.trim()) return
  console.log({ body: jokeBody.value, anonymous: anonymous.value })

  // 投稿後にリセットしてモーダルを閉じる
  jokeBody.value = ''
  show.value = false
}
</script>

<template>
  <NModal v-model:show="show">
    <NCard
      class="post-joke-card"
      :bordered="false"
      closable
      @close="show = false"
    >
      <NFlex vertical :size="16">
        <!-- お題エリア -->
        <div>
          <div class="prompt-label">お題</div>
          <div class="prompt-box">
            {{ promptText }}
          </div>
        </div>

        <!-- 右寄せの「とくめい」トグル -->
        <NFlex justify="end" align="center" :size="8">
          <span class="anonymous-label">匿名で投稿</span>
          <NSwitch v-model:value="anonymous" />
        </NFlex>

        <!-- ボケ入力欄 -->
        <NInput
          v-model:value="jokeBody"
          type="textarea"
          placeholder="ボケを入力..."
          :autosize="{ minRows: 5, maxRows: 10 }"
        />

        <!-- 投稿ボタン -->
        <NFlex justify="end">
          <NButton
            type="primary"
            :disabled="!jokeBody.trim()"
            @click="postJoke"
          >
            投稿
          </NButton>
        </NFlex>
      </NFlex>
    </NCard>
  </NModal>
</template>

<style scoped>
.post-joke-card {
  width: 90vw;
  max-width: 600px;
  border-radius: 16px;
}

.prompt-label {
  font-size: 14px;
  font-weight: 600;
  margin-bottom: 6px;
}

.prompt-box {
  padding: 16px 20px;
  border: 1px solid #d9d9d9;
  border-radius: 12px;
  font-size: 20px;
  font-weight: 600;
  background-color: #fafafa;
}

.anonymous-label {
  font-size: 14px;
}
</style>
