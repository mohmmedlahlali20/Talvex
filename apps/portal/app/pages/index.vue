<script setup lang="ts">
import { ArrowRight, ArrowUpRight, Database, ListChecks, ShieldCheck } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import snapshot from '@/lib/overview-example.json'

useSeoMeta({ title: 'Labor market API' })
const { apiOrigin } = useSandboxApi()
const { copy, status } = useClipboard()
const request = computed(() => `curl ${apiOrigin.value}/api/v1/sandbox/market/overview \\\n  -H "Authorization: Bearer $TALVEX_API_KEY"`)
const features = [
  { name: 'Market endpoints', detail: 'Query sectors, skills and occupations from the fixture snapshot.', to: '/playground', icon: Database },
  { name: 'Data quality', detail: 'Inspect sample sizes, field coverage and missing values.', to: '/docs/data-quality', icon: ListChecks },
  { name: 'Source registry', detail: 'See registered sources and their collection status.', to: '/docs/endpoints', icon: ShieldCheck },
]
</script>

<template>
  <div>
  <section class="wrap hero">
    <div>
      <p class="eyeline">Developer portal / API v1</p>
      <h1>Moroccan labor market API</h1>
      <p class="hero-copy">Build and test integrations against structured job-market fixtures, with clear coverage and provenance.</p>
      <div class="hero-actions">
        <Button as-child><NuxtLink to="/api-key">Get a free API key <ArrowRight aria-hidden="true" /></NuxtLink></Button>
        <Button as-child variant="outline"><NuxtLink to="/docs/quickstart">Read the quickstart</NuxtLink></Button>
      </div>
      <p class="hero-note"><strong>Synthetic sandbox.</strong> No registration. Live collection is disabled.</p>
    </div>
    <div class="terminal" aria-label="Example sandbox request and response">
      <div class="terminal-bar">
        <span>GET /market/overview</span>
        <button type="button" class="cursor-pointer underline-offset-4 hover:underline" @click="copy(request)">{{ status === 'Copied' ? 'Copied' : 'Copy cURL' }}</button>
      </div>
      <pre class="tok-string">{{ request }}</pre>
      <div class="terminal-rule"><span>Example response</span><span class="ok">200 OK</span></div>
      <pre><code>{
  <span class="tok-key">"data"</span>: {
    <span class="tok-key">"valid"</span>: <span class="tok-num">{{ snapshot.data.valid }}</span>,
    <span class="tok-key">"invalid"</span>: <span class="tok-num">{{ snapshot.data.invalid }}</span>,
    <span class="tok-key">"duplicates"</span>: <span class="tok-num">{{ snapshot.data.duplicates }}</span>,
    <span class="tok-key">"input_records"</span>: <span class="tok-num">{{ snapshot.data.input_records }}</span>,
    <span class="tok-key">"fixture_sources"</span>: <span class="tok-num">{{ snapshot.data.fixture_sources }}</span>
  },
  <span class="tok-key">"meta"</span>: {
    <span class="tok-key">"environment"</span>: <span class="tok-string">"sandbox"</span>,
    <span class="tok-key">"synthetic"</span>: <span class="tok-num">true</span>,
    <span class="tok-key">"dataset_version"</span>: <span class="tok-string">"{{ snapshot.meta.dataset_version }}"</span>,
    <span class="tok-key">"sample_size"</span>: <span class="tok-num">{{ snapshot.meta.sample_size }}</span>
  }
}</code></pre>
      <div class="terminal-footer" aria-live="polite">{{ status && status !== 'Copied' ? status : 'Captured from the fixture API · abridged' }}</div>
    </div>
  </section>

  <div class="landing-rule">
    <section class="wrap feature-row">
      <header><h2>Explore the sandbox</h2><p class="muted">Responses share a versioned contract for counts, coverage and dataset limitations.</p></header>
      <div class="feature-list">
        <NuxtLink v-for="feature in features" :key="feature.name" :to="feature.to" class="feature-item">
          <span class="feature-icon"><component :is="feature.icon" :size="16" aria-hidden="true" /></span>
          <div><h3>{{ feature.name }}</h3><p>{{ feature.detail }}</p></div>
          <ArrowUpRight :size="15" aria-hidden="true" />
        </NuxtLink>
      </div>
    </section>
    <section class="wrap integration-strip">
      <div><h2>Integrate in your stack</h2><p class="muted">Use a bearer key with standard HTTP requests.</p></div>
      <div class="links-inline">
        <NuxtLink v-for="language in ['cURL','JavaScript','Python','PHP','Go']" :key="language" class="link mono" :to="'/docs/quickstart#'+language.toLowerCase()">{{ language }} <ArrowUpRight :size="13" class="inline" aria-hidden="true" /></NuxtLink>
      </div>
    </section>
  </div>
  </div>
</template>
