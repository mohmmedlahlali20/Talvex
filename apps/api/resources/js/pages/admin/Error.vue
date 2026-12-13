<script setup lang="ts">
import { computed } from 'vue'
import { Link } from '@inertiajs/vue3'
import ControlCenter from '@/layouts/ControlCenter.vue'

const props=defineProps<{status:number}>()
const title=computed(()=>props.status===404?'Record not found':props.status===403?'Access denied':'Control Center unavailable')
const detail=computed(()=>props.status===404?'This record may have changed or the link is incomplete.':props.status===403?'Your account cannot open this page.':'The request could not be completed. Try again or check system health.')
</script>

<template>
  <ControlCenter :title="title" :description="detail">
    <div class="panel panel-body">
      <Link class="button" href="/admin">Return to overview</Link>
    </div>
  </ControlCenter>
</template>
