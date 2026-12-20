<script setup lang="ts">
import { BasiqButton } from 'basiq-ui'
</script>

<template>
  <BasiqButton class="post-button"><slot /></BasiqButton>
</template>

<style scoped>
.post-button {
  --basiq-color-button-background-accent-solid-rest: var(--yellow);
  --basiq-color-button-background-accent-solid-hover: var(--yellow-shadow);
  --basiq-color-button-background-accent-solid-pressed: var(--yellow-shadow);
  --basiq-color-button-content-accent-solid: #333;
}
</style>
