<script setup lang="ts">
defineProps<{ label?: string }>()
const model = defineModel<boolean>({ default: false })
</script>

<template>
  <label class="pk-check">
    <input type="checkbox" v-model="model" />
    <span class="pk-box" aria-hidden="true"></span>
    <span class="pk-check-text"><slot>{{ label }}</slot></span>
  </label>
</template>
