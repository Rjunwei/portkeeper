<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'

export type PkOption = { value: string; label: string }

const props = defineProps<{
  options: PkOption[]
  placeholder?: string
  compact?: boolean
}>()
const model = defineModel<string>({ default: '' })
const open = ref(false)
const root = ref<HTMLElement | null>(null)
const label = computed(() => props.options.find(o => o.value === model.value)?.label || props.placeholder || '')

function pick(v: string) {
  model.value = v
  open.value = false
}
function onDoc(e: MouseEvent) {
  if (!root.value?.contains(e.target as Node)) open.value = false
}
onMounted(() => document.addEventListener('mousedown', onDoc))
onUnmounted(() => document.removeEventListener('mousedown', onDoc))
</script>

<template>
  <div ref="root" class="pk-select" :class="{ open, compact }">
    <button type="button" class="pk-select-btn" @click="open = !open">
      <span>{{ label }}</span>
      <svg viewBox="0 0 12 12" width="12" height="12" aria-hidden="true"><path d="M2.5 4.5L6 8l3.5-3.5" fill="none" stroke="currentColor" stroke-width="1.4"/></svg>
    </button>
    <div v-if="open" class="pk-select-menu">
      <button
        v-for="o in options" :key="o.value" type="button"
        class="pk-select-item" :class="{ on: o.value === model }"
        @click="pick(o.value)"
      >{{ o.label }}</button>
    </div>
  </div>
</template>
