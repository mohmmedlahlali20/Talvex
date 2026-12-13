<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3'
import { Activity, ChartNoAxesColumnIncreasing, Database, FileSearch, FlaskConical, KeyRound, LayoutGrid, ListFilter, ShieldAlert } from '@lucide/vue'
const emit = defineEmits<{navigate:[]}>()
const page = usePage()
const groups = [
  {label:'Workspace', links:[{label:'Overview',path:'/admin',icon:LayoutGrid}]},
  {label:'Data Operations',links:[
    {label:'Sources',path:'/admin/sources',icon:ListFilter},
    {label:'Ingestion Runs',path:'/admin/runs',icon:Activity},
    {label:'Data Explorer',path:'/admin/explorer',icon:FileSearch},
    {label:'Quarantine',path:'/admin/quarantine',icon:ShieldAlert},
  ]},
  {label:'Observability',links:[
    {label:'Data Quality',path:'/admin/quality',icon:ChartNoAxesColumnIncreasing},
    {label:'Storage',path:'/admin/storage',icon:Database},
    {label:'System Health',path:'/admin/health',icon:FlaskConical},
    {label:'Sandbox API',path:'/admin/sandbox',icon:KeyRound},
  ]},
]
function active(path: string) {
  const current = page.url.split('?')[0]
  return path === '/admin' ? current === path : current === path || current.startsWith(`${path}/`)
}
</script>

<template>
  <nav class="side-nav" aria-label="Control Center">
    <div v-for="group in groups" :key="group.label" class="side-group">
      <p class="side-label">{{ group.label }}</p>
      <Link v-for="item in group.links" :key="item.path" class="side-link" :href="item.path"
          :aria-current="active(item.path) ? 'page' : undefined" :aria-label="item.label" :title="item.label" @click="emit('navigate')">
        <component :is="item.icon" aria-hidden="true" :stroke-width="1.7" /><span>{{ item.label }}</span>
      </Link>
    </div>
  </nav>
</template>
