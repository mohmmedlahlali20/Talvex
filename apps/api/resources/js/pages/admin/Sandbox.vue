<script setup lang="ts">
import { Link, router } from '@inertiajs/vue3'
import { ShieldOff } from '@lucide/vue'
import { ref } from 'vue'
import ControlCenter from '@/layouts/ControlCenter.vue'
import DataTable from '@/components/data-table/DataTable.vue'
import Status from '@/components/shared/Status.vue'
import { formatDate, count } from '@/lib/utils'
import type { GridRow } from '@/types/control'

defineProps<{
  counts: { active: number; expired: number; revoked: number; requests: number };
  dailyLimit: number;
  keys: { data: { id: string; status: string; created_at: string; expires_at: string; last_used_at: string | null; requests_today: number }[]; prev_page_url: string | null; next_page_url: string | null };
  errors: GridRow[];
}>()
const pending = ref<string|null>(null)
function revoke(id: string) {
  router.post(`/admin/sandbox/${id}/revoke`, {}, {preserveScroll:true,onFinish:()=>pending.value=null})
}
</script>

<template>
  <ControlCenter title="Sandbox API" description="Review sandbox key status, admitted requests and quota usage.">
    <div class="stack">
      <dl class="panel metrics">
        <div class="metric"><dt>Active keys</dt><dd>{{ count(counts.active) }}</dd></div>
        <div class="metric"><dt>Expired keys</dt><dd>{{ count(counts.expired) }}</dd></div>
        <div class="metric"><dt>Revoked keys</dt><dd>{{ count(counts.revoked) }}</dd></div>
        <div class="metric"><dt>Requests today</dt><dd>{{ count(counts.requests) }}</dd><small>Admitted sandbox data requests, UTC</small></div>
      </dl>
      <section class="panel">
        <header class="panel-heading"><h2>Key inventory</h2></header>
        <div class="table-scroll" role="region" aria-label="Sandbox keys" tabindex="0">
          <table class="data-table">
            <thead><tr><th scope="col">Lookup ID</th><th scope="col">Status</th><th scope="col">Issued (UTC)</th><th scope="col">Expires (UTC)</th><th scope="col">Last used (UTC)</th><th scope="col">Daily quota</th><th scope="col">Action</th></tr></thead>
            <tbody>
              <tr v-for="key in keys.data" :key="key.id">
                <td class="mono">{{ key.id }}</td><td><Status :value="key.status" /></td>
                <td class="mono nowrap">{{ formatDate(key.created_at) }}</td><td class="mono nowrap">{{ formatDate(key.expires_at) }}</td>
                <td class="mono nowrap">{{ formatDate(key.last_used_at) }}</td><td class="mono nowrap">{{ key.requests_today }} / {{ dailyLimit }}</td>
                <td v-if="pending===key.id" class="nowrap"><button class="button" @click="revoke(key.id)">Confirm revoke</button> <button class="button" @click="pending=null">Cancel</button></td>
                <td v-else><button v-if="key.status==='active'" class="button" @click="pending=key.id"><ShieldOff aria-hidden="true" />Revoke</button><span v-else>—</span></td>
              </tr>
              <tr v-if="!keys.data.length"><td colspan="7" class="empty">No sandbox keys have been issued.</td></tr>
            </tbody>
          </table>
        </div>
        <nav v-if="keys.prev_page_url || keys.next_page_url" class="pager" aria-label="Key pagination">
          <Link v-if="keys.prev_page_url" class="button" :href="keys.prev_page_url">Previous</Link>
          <Link v-if="keys.next_page_url" class="button" :href="keys.next_page_url">Next</Link>
        </nav>
      </section>
      <section class="panel">
        <header class="panel-heading"><div><h2>Recent API errors</h2><p class="subtle">Sanitized codes grouped by UTC day</p></div></header>
        <DataTable label="Sandbox API errors" :rows="errors" :columns="[{key:'reason',label:'Code',type:'mono'},{key:'day',label:'Window start (UTC)',type:'date'},{key:'hits',label:'Requests',type:'number'}]" empty="No sandbox API errors recorded." />
      </section>
    </div>
  </ControlCenter>
</template>
