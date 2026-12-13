<script setup lang="ts">
import Definitions from '@/components/shared/Definitions.vue'
import Status from '@/components/shared/Status.vue'
import type { SourceAudit } from '@/types/control'

defineProps<{ assessment: SourceAudit | null }>()
const labels: Record<string, string> = {
  external_id: 'Posting ID', title: 'Job title', company: 'Company', city: 'City', region: 'Region',
  sector: 'Sector', occupation: 'Occupation', description: 'Description', contract: 'Contract type',
  work_mode: 'Work mode', experience: 'Experience', education: 'Education', skills: 'Skills',
  languages: 'Languages', salary: 'Salary', published: 'Publication date', expires: 'Expiration date',
}
const availability = {
  structured: 'Structured',
  extraction: 'Extraction needed',
  inference: 'Inference candidate',
}
</script>

<template>
  <section class="panel">
    <header class="panel-heading">
      <h2>Access assessment</h2>
      <Status :value="assessment?.status ?? 'Not assessed'" />
    </header>
    <template v-if="assessment">
      <Definitions :items="[
        {label:'Recommended acquisition', value:assessment.method},
        {label:'Last assessed', value:assessment.assessed_on, mono:true},
        {label:'Collection readiness', value:assessment.status==='APPROVED' ? 'Verified' : 'Blocked'},
      ]" />
      <div class="panel-body stack">
        <div><h3 class="font-semibold">Coverage and languages</h3><p class="muted">{{ assessment.details.coverage }}</p></div>
        <div><h3 class="font-semibold">Listing structure</h3><p class="muted">{{ assessment.details.structure }}</p></div>
        <div><h3 class="font-semibold">Formats and channels</h3><p class="muted">{{ assessment.details.formats }}</p></div>
        <div><h3 class="font-semibold">Terms and crawler policy</h3><p class="muted">{{ assessment.details.policy }}</p></div>
        <div><h3 class="font-semibold">Expected costs</h3><p class="muted">{{ assessment.details.cost }}</p></div>
        <div v-if="assessment.details.blockers.length">
          <h3 class="font-semibold">Blocking reasons</h3>
          <ul class="list-disc pl-5">
            <li v-for="blocker in assessment.details.blockers" :key="blocker">{{ blocker }}</li>
          </ul>
        </div>
        <div>
          <h3 class="font-semibold">Evidence</h3>
          <ul class="list-disc pl-5">
            <li v-for="reference in assessment.details.evidence" :key="reference.url">
              <a class="link" :href="reference.url" rel="noreferrer">{{ reference.label }}</a>
            </li>
          </ul>
        </div>
      </div>
      <div class="panel-heading"><h3 class="font-semibold">Data availability</h3></div>
      <Definitions :items="Object.entries(assessment.details.fields).map(([field, state]) => ({
        label: labels[field] ?? field,
        value: state ? availability[state] : 'Unverified',
      }))" />
    </template>
    <p v-else class="panel-body">No access assessment has been recorded for this source.</p>
  </section>
</template>
