<script setup lang="ts">
import { computed } from 'vue'
import ControlCenter from '@/layouts/ControlCenter.vue'
import DataTable from '@/components/data-table/DataTable.vue'
import HorizontalBars from '@/components/charts/HorizontalBars.vue'
import ScopeNote from '@/components/shared/ScopeNote.vue'
import {count,percent} from '@/lib/utils'
import type {Quality} from '@/types/control'
const props=defineProps<{quality:Quality}>()
const sourceRows=computed(()=>props.quality.sources.map(row=>({...row,rate:percent(row.duplicates,row.total ?? 0)})))
const selectedFields=computed(()=>['occupation','city','region','sector','salary','published_at'].flatMap(key=> {
  const field=props.quality.fields.find(item=>item.field===key)
  return field && field.eligible ? [{label:key.replaceAll('_',' '),value:Math.round(100*field.present/field.eligible)}] : []
}))
const strippedBars=computed(()=>Object.entries(props.quality.minimization.stripped_by_field ?? {}).map(([label,value])=>({
  label:label.replaceAll('_',' '),value,color:'--chart-secondary',
})))
</script>

<template>
  <ControlCenter title="Data Quality" description="Measure validation outcomes, data minimization, deduplication and field coverage across the latest Silver snapshots.">
    <ScopeNote><strong>Fixture scope.</strong> Metrics use the latest successful fixture processing run per source.</ScopeNote>
    <div class="stack">
      <dl class="panel metrics">
        <div class="metric"><dt>Input records</dt><dd>{{ count(quality.totals.total) }}</dd><small>Before deduplication</small></div>
        <div class="metric"><dt>Valid</dt><dd>{{ count(quality.totals.valid) }}</dd><small>{{ count(quality.minimization.privacy_validated) }} privacy-validated</small></div>
        <div class="metric"><dt>Invalid</dt><dd>{{ count(quality.totals.invalid) }}</dd><small>{{ count(quality.minimization.privacy_rejected) }} privacy-rejected</small></div>
        <div class="metric"><dt>Stripped fields</dt><dd>{{ count(quality.minimization.stripped_fields_total) }}</dd><small>{{ count(quality.minimization.pii_redactions_total) }} PII redactions</small></div>
        <div class="metric"><dt>Deduplication</dt><dd>{{ count(quality.dedup.exact_duplicates) }} / {{ count(quality.dedup.uncertain_semantic_matches) }}</dd><small>Exact / semantic matches</small></div>
      </dl>
      <div class="grid-split">
        <section class="panel">
          <header class="panel-heading"><div><h2>Selected fields</h2><p class="subtle">Completeness in percent of eligible valid rows</p></div></header>
          <div class="panel-body">
            <HorizontalBars v-if="selectedFields.length" :bars="selectedFields" label="Field completeness in percent" />
            <p v-else class="empty">No field metrics are available.</p>
          </div>
        </section>
        <section class="panel">
          <header class="panel-heading"><div><h2>Data minimization</h2><p class="subtle">Prohibited attributes stripped prior to Bronze storage</p></div></header>
          <div class="panel-body">
            <HorizontalBars v-if="strippedBars.length" :bars="strippedBars" label="Stripped prohibited fields" />
            <div v-else class="stack muted">
              <p><strong>Privacy gate</strong> validates every Silver row and provenance input for prohibited fields, emails, phone numbers, and URLs.</p>
              <p><strong>Deduplication</strong> distinguishes exact content fingerprints from uncertain semantic matches without storing employer names.</p>
            </div>
          </div>
        </section>
      </div>
      <section class="panel">
        <header class="panel-heading"><div><h2>Provider &amp; browser usage</h2><p class="subtle">Acquisition requests, failures, budget blocks and Cloudflare browser rendering time</p></div></header>
        <DataTable label="Provider usage" :rows="quality.providers" :columns="[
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
        <header class="panel-heading"><h2>Field completeness</h2></header>
        <div class="table-scroll" tabindex="0" role="region" aria-label="Field completeness metrics">
          <table class="data-table"><thead><tr><th scope="col">Field</th><th scope="col" class="num">Present</th><th scope="col" class="num">Eligible</th>
            <th scope="col" class="num">Completeness</th><th scope="col" class="num">Missing rate</th><th scope="col" class="num">Conflicting</th></tr></thead>
            <tbody><tr v-for="field in quality.fields" :key="field.field">
              <td class="mono">{{ field.field }}</td><td class="num">{{ count(field.present) }}</td><td class="num">{{ count(field.eligible) }}</td>
              <td class="num">{{ percent(field.present,field.eligible) }}</td><td class="num">{{ percent(field.missing,field.state_eligible) }}</td>
              <td class="num">{{ count(field.conflicting) }}</td>
            </tr><tr v-if="!quality.fields.length"><td colspan="6"><p class="empty">No field data has been recorded.</p></td></tr></tbody>
          </table>
        </div>
      </section>
      <section class="panel">
        <header class="panel-heading"><h2>Quality by source</h2></header>
        <DataTable label="Quality by source" :rows="sourceRows" :columns="[
          {key:'source',label:'Source',type:'mono',href:'/admin/sources/:value'},
          {key:'run',label:'Run',type:'mono',href:'/admin/runs/:value'},
          {key:'total',label:'Inputs',type:'number'},{key:'valid',label:'Valid',type:'number'},
          {key:'invalid',label:'Invalid',type:'number'},{key:'duplicates',label:'Duplicates',type:'number'},
          {key:'rate',label:'Duplicate rate',type:'rate'},{key:'processing_errors',label:'Processing errors',type:'number'},
        ]" />
      </section>
      <section class="panel">
        <header class="panel-heading"><h2>Recent processing errors</h2></header>
        <DataTable label="Processing errors" :rows="quality.recentErrors" :columns="[
          {key:'run_id',label:'Run',type:'mono',href:'/admin/runs/:value'},
          {key:'source_code',label:'Source',type:'mono',href:'/admin/sources/:value'},
          {key:'reason',label:'Reason code',type:'mono'},
          {key:'created_at',label:'Recorded (UTC)',type:'date'},
        ]" empty="No fixture processing errors have been recorded." />
      </section>
    </div>
  </ControlCenter>
</template>
