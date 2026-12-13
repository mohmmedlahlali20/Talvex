<script setup lang="ts">
import { Link } from '@inertiajs/vue3'
import { ArrowUpRight } from '@lucide/vue'
import ControlCenter from '@/layouts/ControlCenter.vue'
import DataTable from '@/components/data-table/DataTable.vue'
import HorizontalBars from '@/components/charts/HorizontalBars.vue'
import ScopeNote from '@/components/shared/ScopeNote.vue'
import Status from '@/components/shared/Status.vue'
import { recentColumns } from '@/lib/tables'
import {count, formatDate} from '@/lib/utils'
import type { Check, Run } from '@/types/control'

defineProps<{overview:{
  registered:number; enabled:number; bronze:number; silver:number; quarantined:number;
  success:number|null; terminal_runs:number; completeness:number|null; latest:string|null;
  privacy:{
    validated:number; rejected:number; stripped_fields:number; pii_redactions:number;
    exact_duplicates:number; uncertain_semantic_matches:number; provider_requests:number; browser_ms:number;
  };
  recent:Run[]
};checks:Check[]}>()
</script>

<template>
  <ControlCenter title="Overview" description="Monitor collection, processing, data minimization and privacy across the Talvex pipeline.">
    <template #actions><Link href="/admin/runs" class="button">View ingestion runs <ArrowUpRight aria-hidden="true" /></Link></template>
    <ScopeNote><strong>Fixture scope.</strong> Pipeline counts and quality rates below use synthetic verification data.</ScopeNote>
    <div class="stack">
      <dl class="panel metrics">
        <div class="metric"><dt>Registered sources</dt><dd>{{ count(overview.registered) }}</dd><small>{{ count(overview.enabled) }} live-enabled</small></div>
        <div class="metric"><dt>Bronze records</dt><dd>{{ count(overview.bronze) }}</dd><small>Sanitized inputs only</small></div>
        <div class="metric"><dt>Silver postings</dt><dd>{{ count(overview.silver) }}</dd><small>{{ count(overview.privacy.validated) }} privacy-validated</small></div>
        <div class="metric"><dt>Quarantined</dt><dd>{{ count(overview.quarantined) }}</dd><small>{{ count(overview.privacy.rejected) }} privacy-rejected</small></div>
        <div class="metric"><dt>Processing success</dt><dd>{{ overview.success === null ? '—' : overview.success + '%' }}</dd><small>{{ count(overview.terminal_runs) }} finished attempts</small></div>
      </dl>
      <div class="grid-split">
        <section class="panel" aria-labelledby="pipeline-title">
          <header class="panel-heading">
            <div><h2 id="pipeline-title">Pipeline record counts</h2><p class="subtle">Bronze inventory and latest Silver outcomes</p></div>
            <Link href="/admin/quality" class="link nowrap">Data quality</Link>
          </header>
          <div class="panel-body">
            <HorizontalBars v-if="overview.bronze || overview.silver || overview.quarantined" label="Pipeline counts" :bars="[
              {label:'Bronze',value:overview.bronze,color:'--chart-secondary'},
              {label:'Silver',value:overview.silver},
              {label:'Quarantine',value:overview.quarantined,color:'--chart-muted'},
            ]" />
            <p v-else class="empty">Fixture records will appear after the first collection run.</p>
          </div>
        </section>
        <section class="panel" aria-labelledby="infra-title">
          <header class="panel-heading"><div><h2 id="infra-title">Infrastructure &amp; privacy</h2><p class="subtle">Dependency availability and minimization</p></div><Link href="/admin/health" class="link nowrap">System health</Link></header>
          <div class="panel-body">
            <div v-for="check in checks" :key="check.name" class="check-row"><strong>{{ check.name }}</strong><Status :value="check.status" /></div>
            <div class="check-row"><strong>Field completeness</strong><span class="mono">{{ overview.completeness === null ? '—' : overview.completeness + '%' }}</span></div>
            <div class="check-row"><strong>Stripped / PII redactions</strong><span class="mono">{{ count(overview.privacy.stripped_fields) }} / {{ count(overview.privacy.pii_redactions) }}</span></div>
            <div class="check-row"><strong>Exact / semantic matches</strong><span class="mono">{{ count(overview.privacy.exact_duplicates) }} / {{ count(overview.privacy.uncertain_semantic_matches) }}</span></div>
            <div class="check-row"><strong>Provider requests / Browser ms</strong><span class="mono">{{ count(overview.privacy.provider_requests) }} / {{ count(overview.privacy.browser_ms) }}</span></div>
            <div class="check-row"><strong>Last success (UTC)</strong><span class="mono subtle">{{ formatDate(overview.latest) }}</span></div>
          </div>
        </section>
      </div>
      <section class="panel" aria-labelledby="recent-title">
        <header class="panel-heading"><div><h2 id="recent-title">Recent ingestion runs</h2><p class="subtle">Latest collector and processor activity</p></div><Link href="/admin/runs" class="link nowrap">All runs</Link></header>
        <DataTable label="Recent ingestion runs" :rows="overview.recent" :columns="recentColumns" empty="No ingestion runs have been recorded." />
      </section>
    </div>
  </ControlCenter>
</template>
