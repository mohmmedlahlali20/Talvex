<script setup lang="ts">
import { computed } from 'vue'
import { human } from '@/lib/utils'

const props = defineProps<{value: string}>()
const tone = computed(() => {
  const value = props.value.toLowerCase()
  if (['available', 'completed', 'enabled', 'observed', 'approved', 'verified', 'validated', 'unique'].includes(value)) return 'good'
  if (['interrupted', 'running', 'permission required', 'ambiguous', 'inferred', 'review_required', 'partnership_required', 'uncertain_semantic_match', 'exact_duplicate'].includes(value)) return 'warn'
  if (['unavailable', 'failed', 'conflicting', 'restricted', 'blocked', 'rejected'].includes(value)) return 'bad'
  return ''
})
</script>

<template>
  <span class="status" :class="tone"><span class="dot" aria-hidden="true" />{{ human(value.includes('_') ? value.toLowerCase() : value) }}</span>
</template>
