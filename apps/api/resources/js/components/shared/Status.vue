<script setup lang="ts">
import { computed } from 'vue'
import { human } from '@/lib/utils'

const props = defineProps<{value: string}>()
const tone = computed(() => {
  const value = props.value.toLowerCase()
  if (['available', 'completed', 'enabled', 'observed'].includes(value)) return 'good'
  if (['interrupted', 'running', 'permission required', 'ambiguous', 'inferred'].includes(value)) return 'warn'
  if (['unavailable', 'failed', 'conflicting'].includes(value)) return 'bad'
  return ''
})
</script>

<template>
  <span class="status" :class="tone"><span class="dot" aria-hidden="true" />{{ human(value) }}</span>
</template>
