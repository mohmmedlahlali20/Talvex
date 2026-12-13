<script setup lang="ts">
import { Button } from '@/components/ui/button'
defineOptions({ inheritAttrs: false })
defineProps<{ code?:string; language?:string; filename?:string; class?:string }>()
const {copy,status}=useClipboard()
</script>

<template>
  <div class="code-frame">
    <div class="code-header">
      <span class="mono">{{ filename || language || 'Code' }}</span>
      <Button v-if="code" variant="ghost" size="sm" type="button" @click="copy(code)">{{ status === 'Copied' ? 'Copied' : 'Copy code' }}</Button>
    </div>
    <pre :class="['shiki', $props.class]"><slot /></pre>
    <p v-if="status && status!=='Copied'" class="panel-pad muted" role="status">{{ status }}</p>
  </div>
</template>
