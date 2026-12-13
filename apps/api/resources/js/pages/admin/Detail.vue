<script setup lang="ts">
import { computed } from 'vue'
import { Link } from '@inertiajs/vue3'
import ControlCenter from '@/layouts/ControlCenter.vue'
import DataTable from '@/components/data-table/DataTable.vue'
import Definitions from '@/components/shared/Definitions.vue'
import ScopeNote from '@/components/shared/ScopeNote.vue'
import SourceAssessment from '@/components/shared/SourceAssessment.vue'
import Status from '@/components/shared/Status.vue'
import {labels,recentColumns} from '@/lib/tables'
import {count,duration,formatDate,human} from '@/lib/utils'
import type { GridRow, Kind, Run, SourceAudit } from '@/types/control'

type Evidence = {state:string;source:string;input?:string[]}
type Posting = {
  source_code:string;posting_id:string;title:string;city:string|null;region:string|null;location:string|null;
  occupation:string|null;sector:string|null;contract_type:string|null;work_mode:string|null;published_at:string|null;
  collected_at:string;mode:string;content_fingerprint:string|null;semantic_signature:string|null;
  dedup_status:string;privacy_validated:boolean;
  evidence:{experience:string|null;education:string|null;skills:string[]|null;languages:string[]|null;
    salary:{min:number|null;max:number|null;currency:string|null;period:string|null;basis:string|null}|null;
    minimization?:{provider?:string;stripped_fields?:string[];pii_redactions?:number};
    provenance:Record<string,Evidence>}
}
const props=defineProps<{
  kind:Kind; source?:{code:string;name:string;priority:string;enabled:boolean};assessment?:SourceAudit|null;records?:number;history?:Run[];
  quality?:GridRow|null;run?:Run; checkpoint?:{cursor:string;completed:boolean;updated_at:string}|null;errors?:GridRow[];
  providerUsage?:GridRow[];
  posting?:Posting; item?:{id:number;posting_id:string|null;source_code:string;reason:string;created_at:string;run_id:number;mode:string}
}>()
const title=computed(()=>props.source?.name ?? (props.run ? 'Run #'+props.run.id : props.posting?.title ?? 'Quarantined record'))
const parent=computed(()=>({label:labels[props.kind],href:`/admin/${props.kind}`}))
const fixture=computed(()=>(props.run?.mode ?? props.posting?.mode ?? props.item?.mode)==='Fixture')
const salary=computed(()=>{
  const item=props.posting?.evidence.salary
  if (!item) return null
  return [item.min == null ? null : count(item.min),item.max==null ? null : '– '+count(item.max),item.currency,item.period ? '/ '+item.period : null,item.basis].filter(Boolean).join(' ')
})
</script>

<template>
  <ControlCenter :title="title" :parent="parent" :description="source ? 'Source configuration and operational history.' : undefined">
    <ScopeNote v-if="fixture" />
    <div class="stack">
      <template v-if="source">
        <section class="panel">
          <header class="panel-heading"><h2>Source configuration</h2><Status :value="source.enabled ? 'Enabled' : 'Disabled'" /></header>
          <Definitions :items="[{label:'Source ID',value:source.code,mono:true},{label:'Priority',value:source.priority},{label:'Bronze records',value:count(records)},
            {label:'Latest fixture Silver',value:count(quality?.valid as number|undefined)},{label:'Latest fixture rejected',value:count(quality?.invalid as number|undefined)}]" />
        </section>
        <SourceAssessment :assessment="assessment ?? null" />
        <section class="panel">
          <header class="panel-heading"><h2>Recent ingestion history</h2><Link :href="`/admin/runs?source=${source.code}`" class="link">All source runs</Link></header>
          <DataTable label="Source ingestion history" :rows="history ?? []" :columns="recentColumns" empty="This source has no recorded runs." />
        </section>
      </template>
      <template v-else-if="run">
        <section class="panel">
          <header class="panel-heading"><h2>Execution details</h2><Status :value="run.status" /></header>
          <Definitions :items="[
            {label:'Source',value:run.source,mono:true},{label:'Stage',value:human(run.phase)},{label:'Mode',value:run.mode},
            {label:'Started (UTC)',value:formatDate(run.started),mono:true},{label:'Finished (UTC)',value:formatDate(run.finished),mono:true},{label:'Duration',value:duration(run.duration),mono:true},
            {label:'Discovered',value:count(run.discovered)},{label:'Collected',value:count(run.collected)},{label:'Duplicates',value:count(run.duplicates)},
            {label:'Valid',value:count(run.valid)},{label:'Invalid',value:count(run.invalid)},{label:'Processing errors',value:count(run.processingErrors)},
          ]" />
        </section>
        <section class="panel">
          <header class="panel-heading"><div><h2>Current source checkpoint</h2><p class="subtle">Latest saved cursor for this source and stream</p></div></header>
          <Definitions v-if="checkpoint" :items="[{label:'Cursor',value:checkpoint.cursor,mono:true},{label:'Collection state',value:checkpoint.completed?'Complete':'Incomplete'},{label:'Saved (UTC)',value:formatDate(checkpoint.updated_at),mono:true}]" />
          <p v-else class="empty">No checkpoint has been committed.</p>
        </section>
        <section v-if="providerUsage && providerUsage.length" class="panel">
          <header class="panel-heading"><h2>Provider usage</h2></header>
          <DataTable label="Run provider usage" :rows="providerUsage" :columns="[
            {key:'provider',label:'Provider',type:'mono'},
            {key:'requests_count',label:'Requests',type:'number'},
            {key:'success_count',label:'Succeeded',type:'number'},
            {key:'failure_count',label:'Failed',type:'number'},
            {key:'budget_blocked_count',label:'Budget blocked',type:'number'},
            {key:'browser_ms',label:'Browser ms',type:'number'},
          ]" />
        </section>
        <section class="panel">
          <header class="panel-heading"><h2>Recorded diagnostics</h2></header>
          <DataTable label="Run diagnostics" :rows="errors ?? []" :columns="[
            {key:'posting_id',label:'Record ID',type:'mono'}, {key:'reason',label:'Reason code',type:'mono'},
            {key:'created_at',label:'Recorded (UTC)',type:'date'},
          ]" empty="No diagnostics were recorded for this run." />
        </section>
      </template>
      <template v-else-if="posting">
        <section class="panel">
          <header class="panel-heading"><h2>Normalized analytical fields</h2><Status :value="posting.privacy_validated ? 'Validated' : 'Unverified'" /></header>
          <Definitions :items="[
            {label:'Source',value:posting.source_code,mono:true},{label:'Record ID',value:posting.posting_id,mono:true},
            {label:'City',value:posting.city ?? posting.location},{label:'Region',value:posting.region},
            {label:'Occupation',value:posting.occupation},{label:'Sector',value:posting.sector},{label:'Contract',value:posting.contract_type},
            {label:'Work mode',value:posting.work_mode},{label:'Experience',value:posting.evidence.experience},{label:'Education',value:posting.evidence.education},
            {label:'Skills',value:posting.evidence.skills?.join(', ') ?? null},{label:'Languages',value:posting.evidence.languages?.join(', ') ?? null},{label:'Salary',value:salary},
            {label:'Published',value:posting.published_at},{label:'Collected (UTC)',value:formatDate(posting.collected_at),mono:true},
            {label:'Dedup status',value:human(posting.dedup_status)},
            {label:'Content fingerprint',value:posting.content_fingerprint,mono:true},
            {label:'Semantic signature',value:posting.semantic_signature,mono:true},
            {label:'Stripped fields',value:posting.evidence.minimization?.stripped_fields?.join(', ') || 'None',mono:true},
            {label:'PII redactions',value:count(posting.evidence.minimization?.pii_redactions ?? 0)},
          ]" />
        </section>
        <section class="panel">
          <header class="panel-heading"><div><h2>Field provenance</h2><p class="subtle">Source evidence and normalization state</p></div></header>
          <div class="table-scroll" tabindex="0" role="region" aria-label="Field provenance">
            <table class="data-table"><thead><tr><th scope="col">Field</th><th scope="col">State</th><th scope="col">Source</th><th scope="col">Input evidence</th></tr></thead>
              <tbody>
                <tr v-for="(field,name) in posting.evidence.provenance" :key="name">
                  <td class="mono">{{ name }}</td><td><Status :value="field.state" /></td>
                  <td class="mono">{{ field.source }}</td><td dir="auto">{{ field.input?.join(' / ') ?? '—' }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
      </template>
      <section v-else-if="item" class="panel">
        <header class="panel-heading"><h2>Validation failure</h2><Status value="Quarantined" /></header>
        <Definitions :items="[
          {label:'Record ID',value:item.posting_id,mono:true},{label:'Source',value:item.source_code,mono:true},
          {label:'Reason code',value:item.reason,mono:true},{label:'Processed (UTC)',value:formatDate(item.created_at),mono:true},
          {label:'Mode',value:item.mode},
        ]" />
        <div class="panel-body"><Link :href="`/admin/runs/${item.run_id}`" class="link">View related ingestion run #{{ item.run_id }}</Link></div>
      </section>
    </div>
  </ControlCenter>
</template>
