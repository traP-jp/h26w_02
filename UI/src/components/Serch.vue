<script setup lang="ts">
import { ref } from 'vue'
import { NButton, NCard, NFlex, NInput,NInputGroup, NText } from 'naive-ui'

const serchBody = ref('')

function handleSerchEnter(e: KeyboardEvent) {
    if(e.isComposing)return
    handleSearch()
}

function handleSearch() {
  console.log('検索:', serchBody.value)
}
</script>

<template>
    <NCard
        class = "serch-card"
        :bordered = "false"
    >
        <NFlex vertical>
            <div>
                <NInputGroup class="serch-bar">
                    <NInput
                        v-model:value="serchBody"
                        placeholder="キーワード..."
                        clearable
                        @keydown.enter="handleSerchEnter"
                    />
                    <NButton
                        type="primary"
                        :disabled="!serchBody.trim()"
                        @click="handleSearch"
                    >
                        検索
                    </NButton>
                </NInputGroup>
                <NText>人かお題で検索できます</NText>
            </div>
        </NFlex>

    </NCard>
</template>

<style scoped>
.serch-bar {
    margin-top: 10px;
    margin-bottom: 10px;
}
</style>      