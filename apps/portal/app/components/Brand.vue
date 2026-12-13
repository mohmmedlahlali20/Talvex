<script setup lang="ts">
import { Workflow } from '@lucide/vue'
</script>

<template>
  <NuxtLink to="/" class="brand" aria-label="Talvex home">
    <span class="brand-mark"><Workflow :size="19" :stroke-width="1.8" aria-hidden="true" /></span>
    <span>Talvex</span>
  </NuxtLink>
</template>
