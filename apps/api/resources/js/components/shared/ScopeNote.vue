<script setup lang="ts">
import { FlaskConical } from '@lucide/vue'
</script>

<template>
  <aside class="scope-note" aria-label="Data scope">
    <FlaskConical aria-hidden="true" />
    <div><slot><strong>Synthetic fixture data.</strong> These records are for pipeline verification.</slot></div>
  </aside>
</template>
