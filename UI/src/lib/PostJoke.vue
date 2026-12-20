<script setup lang="ts">
import { computed, ref, useTemplateRef, watch } from 'vue'

import {
  type InputInst,
  NButton,
  NCard,
  NFlex,
  NInput,
  NModal,
  NSwitch
} from 'naive-ui'

import { ApiError } from '../api/client'
import { postJoke } from '../api/joke'
import type { joke } from '../types/joke'
import type { prompt } from '../types/prompt'
import PromptContent from './PromptContent.vue'
import PromptPicker from './PromptPicker.vue'

const props = defineProps<{
  signedIn: boolean
  prompt?: prompt
}>()
const emit = defineEmits<{ posted: [created: joke] }>()
const selected = ref<prompt>()
const target = computed(() => props.prompt ?? selected.value)
const show = defineModel<boolean>('show', { default: false })

const jokeBody = ref('')
const anonymous = ref(true)
const submitting = ref(false)
const error = ref('')
const bodyInput = useTemplateRef<InputInst>('bodyInput')
watch(bodyInput, input => input?.focus(), { flush: 'post' })

function selectPrompt(item?: prompt) {
  selected.value = item
  error.value = ''
}

function onClosed() {
  if (!jokeBody.value.trim()) selectPrompt()
}

async function submit() {
  if (!target.value || submitting.value || !jokeBody.value.trim()) return
  submitting.value = true
  error.value = ''
  try {
    const created = await postJoke(target.value.id, {
      body: jokeBody.value,
      anonymous: !props.signedIn || anonymous.value
    })
    jokeBody.value = ''
    anonymous.value = true
    show.value = false
    emit('posted', created)
  } catch (e) {
    if (e instanceof ApiError && e.status === 404) {
      error.value = '投稿先のお題が見つかりませんでした。'
    } else {
      error.value =
        '投稿を確認できませんでした。再投稿の前にボケ一覧を確認してください。'
    }
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <NModal
    v-model:show="show"
    :auto-focus="!target"
    :mask-closable="!submitting"
    :close-on-esc="!submitting"
    @after-leave="onClosed"
  >
    <NCard
      class="post-joke-card"
      :title="target ? 'ボケを投稿' : 'お題を選ぶ'"
      :bordered="false"
      :closable="!submitting"
      @close="show = false"
    >
      <NFlex v-if="!target" vertical :size="16">
        <PromptPicker @select="selectPrompt" />
      </NFlex>
      <NFlex v-else vertical :size="16">
        <div>
          <NFlex class="prompt-label" justify="space-between" align="center">
            <span>お題</span>
            <NButton
              v-if="!prompt"
              text
              :disabled="submitting"
              @click="selectPrompt()"
              >お題を変更</NButton
            >
          </NFlex>
          <div class="prompt-box">
            <PromptContent :message="target.message" />
          </div>
        </div>

        <NFlex justify="end" align="center" :size="8">
          <span class="anonymous-label">匿名で投稿</span>
          <NSwitch
            v-if="signedIn"
            v-model:value="anonymous"
            aria-label="匿名で投稿"
            :disabled="submitting"
          />
        </NFlex>

        <NInput
          ref="bodyInput"
          v-model:value="jokeBody"
          type="textarea"
          placeholder="ボケを入力..."
          :disabled="submitting"
          :autosize="{ minRows: 5, maxRows: 10 }"
        />

        <p v-if="error" role="alert">{{ error }}</p>
        <NFlex justify="end">
          <NButton
            type="primary"
            :disabled="!jokeBody.trim()"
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
.post-joke-card {
  width: 90vw;
  max-width: 600px;
  border-radius: 16px;
  max-height: 90dvh;
  overflow: auto;
}

.prompt-label {
  font-size: 14px;
  font-weight: 600;
  margin-bottom: 6px;
}

.prompt-box {
  max-height: 35dvh;
  overflow: auto;
  overflow-wrap: anywhere;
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
