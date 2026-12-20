<script setup lang="ts">
import { ref } from 'vue'

import { NButton, NCard, NFlex, NInput, NModal, NSwitch } from 'naive-ui'

import { postPrompts } from '../api/prompt'

const props = defineProps<{ signedIn: boolean }>()
const emit = defineEmits<{ posted: [] }>()
const show = defineModel<boolean>('show', { default: false })

const body = ref('')
const anonymous = ref(true)
const submitting = ref(false)
const error = ref('')

async function submit() {
  if (submitting.value || !body.value.trim()) return
  submitting.value = true
  error.value = ''
  try {
    await postPrompts({
      body: body.value,
      anonymous: !props.signedIn || anonymous.value
    })
    body.value = ''
    anonymous.value = true
    show.value = false
    emit('posted')
  } catch {
    error.value =
      '投稿を確認できませんでした。再投稿する前にお題一覧を確認してください。'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <NModal
    v-model:show="show"
    :mask-closable="!submitting"
    :close-on-esc="!submitting"
  >
    <NCard
      class="post-prompt-card"
      title="お題を投稿"
      :bordered="false"
      :closable="!submitting"
      @close="show = false"
    >
      <NFlex vertical :size="16">
        <NFlex justify="end" align="center" :size="8">
          <span>匿名で投稿</span>
          <NSwitch
            v-if="signedIn"
            v-model:value="anonymous"
            aria-label="匿名で投稿"
            :disabled="submitting"
          />
        </NFlex>
        <NInput
          v-model:value="body"
          type="textarea"
          placeholder="お題を入力..."
          :disabled="submitting"
          :autosize="{ minRows: 5, maxRows: 10 }"
        />
        <p v-if="error" role="alert">{{ error }}</p>
        <NFlex justify="end">
          <NButton
            type="primary"
            :disabled="!body.trim()"
            :loading="submitting"
            @click="submit"
          >
            投稿
          </NButton>
        </NFlex>
      </NFlex>
    </NCard>
  </NModal>
</template>

<style scoped>
.post-prompt-card {
  width: 90vw;
  max-width: 600px;
  border-radius: 16px;
}
</style>
