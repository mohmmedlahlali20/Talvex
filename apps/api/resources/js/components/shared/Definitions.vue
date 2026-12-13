<script setup lang="ts">
defineProps<{items: {label: string; value: string | number | null; mono?: boolean}[]}>()
</script>

<template>
  <dl class="definition-list">
    <div v-for="item in items" :key="item.label">
      <dt>{{ item.label }}</dt>
      <dd :class="{ mono: item.mono, muted: item.value === null }">{{ item.value ?? '—' }}</dd>
    </div>
  </dl>
</template>
