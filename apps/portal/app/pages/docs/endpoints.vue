<script setup lang="ts">
useSeoMeta({ title: 'API reference' })
</script>

<template>
  <div class="wrap page doc-shell reference-shell">
    <DocsNav />
    <section class="doc-content">
      <nav class="crumb" aria-label="Breadcrumb"><NuxtLink to="/docs">Docs</NuxtLink><span aria-current="page">/ API reference</span></nav>
      <h1>API reference</h1><p class="intro">Version 1 OpenAPI contract for the synthetic sandbox.</p>
      <div class="links-inline my-4"><a class="link" href="/api/openapi">OpenAPI JSON</a><NuxtLink class="link" to="/playground">Open playground</NuxtLink></div>
      <ClientOnly><LazyScalarReference /><template #fallback><div class="panel panel-pad" role="status">Loading API reference…</div></template></ClientOnly>
    </section>
  </div>
</template>

<style scoped>.reference-shell{grid-template-columns:190px minmax(0,1fr)}@media(max-width:740px){.reference-shell{grid-template-columns:minmax(0,1fr)}}</style>
