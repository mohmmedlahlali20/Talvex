<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { router } from '@inertiajs/vue3'
import { Search, SlidersHorizontal } from '@lucide/vue'
import ControlCenter from '@/layouts/ControlCenter.vue'
import DataTable from '@/components/data-table/DataTable.vue'
import ScopeNote from '@/components/shared/ScopeNote.vue'
import { columns, labels } from '@/lib/tables'
import type { Kind, Paginated, SourceOption } from '@/types/control'

type Filter = {q:string; source:string; location:string; work_mode:string; mode:string; status:string; phase:string; priority:string; per_page:string; sort:string; direction:string}
const props = defineProps<{kind:Kind;rows:Paginated;filters:Partial<Filter>;sourceOptions:SourceOption[]}>()
const defaults: Filter = {q:'',source:'',location:'',work_mode:'',mode:'',status:'',phase:'',priority:'',per_page:'10',sort:'',direction:'asc'}
const filters=reactive<Filter>({...defaults,...props.filters})
watch(()=>props.filters,value=>Object.assign(filters,defaults,value))
const busy=ref(false)
const path=computed(()=>`/admin/${props.kind}`)
const description:Record<Kind,string>={
  sources:'Review source coverage, permission status and collection activity.',
  runs:'Inspect collector and processor attempts, checkpoints and diagnostics.',
  explorer:'Search privacy-minimized normalized postings in the bounded Silver index.',
  quarantine:'Review records rejected by the Silver processor and privacy gate.',
}
const showQuery=computed(()=>props.kind!=='runs')
const queryLabel=computed(()=>props.kind==='sources'?'Search sources':props.kind==='quarantine'?'Search IDs or reasons':'Search titles, occupations or IDs')
function apply() {
  const query=Object.fromEntries(Object.entries(filters).filter(([key,value])=>value!=='' && !(key==='per_page' && value==='10') && !(key==='direction'&&!filters.sort)))
  router.get(path.value,query,{preserveState:true,preserveScroll:true,replace:true,onStart:()=>busy.value=true,onFinish:()=>busy.value=false})
}
function sort(field:string) {
  filters.direction=(filters.sort || 'code')===field && filters.direction==='asc'?'desc':'asc'
  filters.sort=field
  apply()
}
function reset() { router.get(path.value, {}, {preserveScroll:true,replace:true}) }
</script>

<template>
  <ControlCenter :title="labels[kind]" :description="description[kind]">
    <ScopeNote v-if="kind !== 'sources'">
      <strong>Mode identifies record origin.</strong> Fixture records are synthetic.
      <template v-if="kind==='explorer'"> Search covers up to 200 privacy-minimized postings per source and stream.</template>
    </ScopeNote>
    <section class="panel" :aria-label="labels[kind]" :aria-busy="busy">
      <form class="toolbar" @submit.prevent="apply">
        <label v-if="showQuery" class="search-field">
          <span class="sr-only">{{ queryLabel }}</span><Search aria-hidden="true" />
          <input v-model="filters.q" class="input" type="search" name="q" :placeholder="queryLabel" maxlength="100" />
        </label>
        <label v-if="kind!=='sources'"><span class="sr-only">Source</span><select v-model="filters.source" class="input" name="source">
          <option value="">All sources</option><option v-for="source in sourceOptions" :key="source.code" :value="source.code">{{ source.name }}</option>
        </select></label>
        <label v-if="kind==='sources'"><span class="sr-only">Priority</span><select v-model="filters.priority" class="input" name="priority">
          <option value="">All priorities</option><option value="P0">P0</option><option value="P1">P1</option><option value="P2">P2</option>
        </select></label>
        <label v-if="kind==='sources' || kind==='runs'"><span class="sr-only">Status</span><select v-model="filters.status" class="input" name="status">
          <option value="">All statuses</option>
          <template v-if="kind==='sources'"><option value="enabled">Enabled</option><option value="disabled">Disabled</option></template>
          <template v-else><option value="running">Running</option><option value="completed">Completed</option><option value="failed">Failed</option><option value="interrupted">Interrupted</option></template>
        </select></label>
        <label v-if="kind==='runs'"><span class="sr-only">Stage</span><select v-model="filters.phase" class="input" name="phase">
          <option value="">All stages</option><option value="collect">Collect</option><option value="process">Process</option>
        </select></label>
        <label v-if="kind!=='sources'"><span class="sr-only">Mode</span><select v-model="filters.mode" class="input" name="mode">
          <option value="">All modes</option><option value="fixture">Fixture</option><option value="other">Other</option>
        </select></label>
        <template v-if="kind==='explorer'">
          <label><span class="sr-only">City or region</span><input v-model="filters.location" maxlength="120" class="input" name="location" placeholder="City or region" /></label>
          <label><span class="sr-only">Work mode</span><input v-model="filters.work_mode" maxlength="120" class="input" name="work_mode" placeholder="Work mode" /></label>
        </template>
        <label><span class="sr-only">Rows per page</span><select v-model="filters.per_page" class="input" name="per_page">
          <option value="10">10 rows</option><option value="25">25 rows</option><option value="50">50 rows</option>
        </select></label>
        <button class="button" type="submit" :disabled="busy"><SlidersHorizontal aria-hidden="true" />{{ busy ? 'Applying…' : 'Apply filters' }}</button>
        <button class="button" type="button" :disabled="busy" @click="reset">Reset</button>
        <p v-if="$page.props.errors && Object.keys($page.props.errors).length" class="form-error" role="alert">{{ Object.values($page.props.errors)[0] }}</p>
      </form>
      <DataTable :rows="rows.data" :columns="columns[kind]" :label="labels[kind]" :page="rows"
          :sort="filters.sort || (kind==='sources' ? 'code' : '')" :direction="filters.direction" @sort="sort" />
    </section>
  </ControlCenter>
</template>
