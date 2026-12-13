<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
useSeoMeta({ title: 'Status' })
const api = useSandboxApi()
const { data, pending, refresh } = await useAsyncData('public-api-status', async () => {
  const checks = await Promise.allSettled([api.probe('health'), api.probe('readiness')])
  return { checks: checks.map(check => check.status === 'fulfilled' && check.value.ok), timestamp: new Date().toISOString() }
}, {server:false, default:()=>null})
const checked = computed(() => data.value?.timestamp.replace('T',' ').slice(0,19))
</script>

<template>
  <div class="wrap narrow page">
    <div class="page-head"><h1>Status</h1><p class="intro">Current availability from the public Talvex API probes.</p></div>
    <section class="panel">
      <div class="panel-head"><h2>Service checks</h2><Button size="sm" variant="outline" :disabled="pending" @click="refresh()">Check now</Button></div>
      <div v-for="(label,index) in ['API reachability','API dependency readiness']" :key="label" class="status-row">
        <span>{{ label }}</span><Skeleton v-if="!data || pending" class="h-4 w-20" />
        <strong v-else :class="data.checks[index] ? 'ok-text' : 'bad-text'">{{ data.checks[index] ? 'Available' : 'Unavailable' }}</strong>
      </div>
    </section>
    <p v-if="checked" class="intro mono">Checked {{ checked }} UTC</p>
  </div>
</template>
