<script setup lang="ts">
import { computed, onBeforeUnmount, ref, useTemplateRef } from 'vue'

import { NButton, NCard, NFlex, NInput, NModal, NSwitch } from 'naive-ui'

import { ApiError } from '../api/client'
import { postPrompts } from '../api/prompt'

const props = defineProps<{ signedIn: boolean }>()
const emit = defineEmits<{ posted: [] }>()
const show = defineModel<boolean>('show', { default: false })

const body = ref('')
const anonymous = ref(true)
const submitting = ref(false)
const error = ref('')
const imageFile = ref<File | null>(null)
const imageUrl = ref('')
const imageInput = useTemplateRef<HTMLInputElement>('imageInput')
const imageTypes = ['image/png', 'image/jpeg', 'image/gif', 'image/webp']
const maxImageSize = 10 * 1024 * 1024
const canSubmit = computed(() => Boolean(body.value.trim() || imageFile.value))

function setImage(file: File | null) {
  if (imageUrl.value) URL.revokeObjectURL(imageUrl.value)
  imageFile.value = file
  imageUrl.value = file ? URL.createObjectURL(file) : ''
}

function clearImage() {
  setImage(null)
  if (imageInput.value) imageInput.value.value = ''
  error.value = ''
}

onBeforeUnmount(clearImage)

function attachImage(file?: File) {
  if (submitting.value || !file) return
  if (!imageTypes.includes(file.type)) {
    error.value = 'PNG・JPEG・GIF・WebP形式の画像を選択してください。'
    return
  }
  if (file.size > maxImageSize) {
    error.value = '10MB以下の画像を選択してください。'
    return
  }
  setImage(file)
  error.value = ''
}

function onImageChange() {
  const input = imageInput.value
  if (!input) return
  attachImage(input.files?.[0])
  input.value = ''
}

function onImageDragOver(event: DragEvent) {
  const transfer = event.dataTransfer
  if (!transfer) return
  transfer.dropEffect =
    !submitting.value && transfer.types.includes('Files') ? 'copy' : 'none'
}

function onImageDrop(event: DragEvent) {
  attachImage(event.dataTransfer?.files[0])
}

function onImagePaste(event: ClipboardEvent) {
  const clipboard = event.clipboardData
  if (submitting.value || !clipboard || clipboard.types.includes('text/plain'))
    return
  const file = Array.from(clipboard.files).find(file =>
    file.type.startsWith('image/')
  )
  if (!file) return
  event.preventDefault()
  attachImage(file)
}

async function submit() {
  if (submitting.value || !canSubmit.value) return
  const trimmedBody = body.value.trim()
  submitting.value = true
  error.value = ''
  try {
    await postPrompts({
      body: trimmedBody || undefined,
      image: imageFile.value ?? undefined,
      anonymous: !props.signedIn || anonymous.value
    })
    body.value = ''
    clearImage()
    anonymous.value = true
    show.value = false
    emit('posted')
  } catch (e) {
    if (e instanceof ApiError && e.status === 400) {
      error.value = '入力内容または画像を確認してください。'
    } else {
      error.value =
        '投稿を確認できませんでした。再投稿する前にお題一覧を確認してください。'
    }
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
      @paste="onImagePaste"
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
        <div
          class="image-dropzone"
          @dragover.prevent="onImageDragOver"
          @drop.prevent="onImageDrop"
        >
          <input
            ref="imageInput"
            type="file"
            :accept="imageTypes.join(',')"
            :disabled="submitting"
            hidden
            @change="onImageChange"
          />
          <template v-if="imageFile">
            <img
              class="image-preview"
              :src="imageUrl"
              alt="添付画像のプレビュー"
            />
            <NFlex justify="space-between" align="center" :wrap="false">
              <span class="image-filename" :title="imageFile.name">
                {{ imageFile.name }}
              </span>
              <NButton size="small" :disabled="submitting" @click="clearImage">
                画像を削除
              </NButton>
            </NFlex>
          </template>
          <NFlex align="center" :size="8">
            <NButton
              size="small"
              :disabled="submitting"
              @click="imageInput?.click()"
            >
              {{ imageFile ? '画像を変更' : '画像を選択' }}
            </NButton>
            <span class="image-drop-hint">ここに画像をドロップ</span>
          </NFlex>
        </div>
        <p v-if="error" role="alert">{{ error }}</p>
        <NFlex justify="end">
          <NButton
            type="primary"
            :disabled="!canSubmit"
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
  max-height: 90dvh;
  overflow: auto;
  border: 1px solid #d9d9d9;
  border-radius: 12px;
  background-color: #fafafa;
}

.image-dropzone {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 8px;
  padding: 12px;
  border: 1px dashed #d9d9d9;
  border-radius: 12px;
}

.image-preview {
  display: block;
  max-width: 100%;
  max-height: 240px;
  margin-inline: auto;
  object-fit: contain;
}

.image-filename {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.image-drop-hint {
  font-size: 14px;
}
</style>
