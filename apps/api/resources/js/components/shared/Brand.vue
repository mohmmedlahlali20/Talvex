<script setup lang="ts">
import { Link } from '@inertiajs/vue3'
import { Workflow } from '@lucide/vue'
withDefaults(defineProps<{href?: string}>(),{href:'/admin'})
</script>

<template>
  <Link class="brand" :href="href" aria-label="Talvex">
    <span class="brand-symbol"><Workflow aria-hidden="true" :stroke-width="1.8" /></span>
    <span class="brand-text">Talvex</span>
  </Link>
</template>
