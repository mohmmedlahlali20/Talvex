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
const selectedFields=computed(()=>['company','location','sector','salary','published_at'].flatMap(key=> {
  const field=props.quality.fields.find(item=>item.field===key)
  return field && field.eligible ? [{label:key.replaceAll('_',' '),value:Math.round(100*field.present/field.eligible)}] : []
}))
</script>

<template>
  <ControlCenter title="Data Quality" description="Measure validation outcomes and field coverage across the latest Silver snapshots.">
    <ScopeNote><strong>Fixture scope.</strong> Metrics use the latest successful fixture processing run per source.</ScopeNote>
    <div class="stack">
      <dl class="panel metrics">
        <div class="metric"><dt>Input records</dt><dd>{{ count(quality.totals.total) }}</dd><small>Before deduplication</small></div>
        <div class="metric"><dt>Valid</dt><dd>{{ count(quality.totals.valid) }}</dd><small>Written to Silver</small></div>
        <div class="metric"><dt>Invalid</dt><dd>{{ count(quality.totals.invalid) }}</dd><small>Quarantined records</small></div>
        <div class="metric"><dt>Duplicate rate</dt><dd>{{ percent(quality.totals.duplicates,quality.totals.total) }}</dd><small>Duplicates ÷ inputs</small></div>
        <div class="metric"><dt>Processing errors</dt><dd>{{ count(quality.totals.processing_errors) }}</dd><small>Within selected successful runs</small></div>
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
          <header class="panel-heading"><h2>Metric definitions</h2></header>
          <div class="panel-body stack muted">
            <p><strong>Completeness</strong> counts observed or inferred values over valid rows tracked for that field.</p>
            <p><strong>Missing and conflicts</strong> use recorded provenance states. Missing rates divide by rows with state coverage. A dash means the metric was not recorded or has no denominator.</p>
            <p><strong>Processing errors</strong> on failed attempts are available in the run diagnostics.</p>
          </div>
        </section>
      </div>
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
