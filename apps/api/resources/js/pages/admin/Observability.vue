<script setup lang="ts">
import { Link } from '@inertiajs/vue3'
import ControlCenter from '@/layouts/ControlCenter.vue'
import DataTable from '@/components/data-table/DataTable.vue'
import Status from '@/components/shared/Status.vue'
import {recentColumns} from '@/lib/tables'
import {bytes,count,formatDate} from '@/lib/utils'
import type {Check,ProviderUsage,Run} from '@/types/control'
defineProps<{
  kind:'storage'|'health'
  layers?:{layer:string;bucket:string;objects:number|null;bytes:number|null;activity:string|null;scope:string}[]
  checks?:Check[];execution?:Run|null;providers?:ProviderUsage[]
}>()
</script>

<template>
  <ControlCenter :title="kind==='storage'?'Storage':'System Health'" :description="kind==='storage'
      ? 'Review tracked objects across Bronze, Silver and Gold.'
      : 'Check application dependencies, provider usage and the latest Go batch execution.'">
    <section v-if="kind==='storage'" class="panel">
      <header class="panel-heading"><div><h2>Object inventory</h2><p class="subtle">Counts use database references. Unindexed objects and bucket-wide sizes are outside this inventory.</p></div></header>
      <div class="table-scroll" tabindex="0" role="region" aria-label="Storage inventory">
        <table class="data-table"><thead><tr><th scope="col">Layer</th><th scope="col">Bucket</th><th scope="col" class="num">Tracked objects</th><th scope="col" class="num">Tracked size</th><th scope="col">Last activity (UTC)</th><th scope="col">Scope</th></tr></thead>
          <tbody><tr v-for="layer in layers ?? []" :key="layer.layer">
            <td><strong>{{ layer.layer }}</strong></td><td class="mono">{{ layer.bucket }}</td>
            <td class="num">{{ layer.objects===null?'Unknown':count(layer.objects) }}</td><td class="num">{{ bytes(layer.bytes) }}</td>
            <td class="mono nowrap">{{ formatDate(layer.activity) }}</td><td>{{ layer.scope }}</td>
          </tr></tbody>
        </table>
      </div>
    </section>
    <div v-else class="stack">
      <section class="panel">
        <header class="panel-heading"><h2>Dependency availability</h2></header>
        <div class="panel-body">
          <div v-for="check in checks ?? []" :key="check.name" class="check-row"><div><strong>{{ check.name }}</strong><p class="subtle">{{ check.detail }}</p></div><Status :value="check.status" /></div>
        </div>
      </section>
      <section class="panel">
        <header class="panel-heading"><div><h2>Provider &amp; browser usage</h2><p class="subtle">Configured acquisition providers and Cloudflare browser rendering totals</p></div></header>
        <DataTable label="Provider usage" :rows="providers ?? []" :columns="[
          {key:'provider',label:'Provider',type:'mono'},
          {key:'requests',label:'Requests',type:'number'},
          {key:'succeeded',label:'Succeeded',type:'number'},
          {key:'failed',label:'Failed',type:'number'},
          {key:'budget_blocked',label:'Budget blocked',type:'number'},
          {key:'browser_ms',label:'Browser ms',type:'number'},
          {key:'last_used',label:'Last used (UTC)',type:'date'},
        ]" empty="No provider usage has been recorded." />
      </section>
      <section class="panel">
        <header class="panel-heading"><div><h2>Go engine execution</h2><p class="subtle">Batch CLI. This is the latest recorded execution.</p></div><Link class="link" href="/admin/runs">Ingestion runs</Link></header>
        <DataTable label="Latest Go execution" :rows="execution ? [execution] : []" :columns="recentColumns" empty="No Go execution has been recorded." />
      </section>
    </div>
  </ControlCenter>
</template>
