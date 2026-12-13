<script setup lang="ts">
import { ChevronRight } from '@lucide/vue'
import { guides } from '@/lib/guides'

const route = useRoute()
const {data: guide, error} = await useAsyncData(() => 'guide-'+route.path, () => queryCollection('guides').path(route.path).first())
if (!guide.value || error.value) throw createError({statusCode:404,statusMessage:'Guide not found'})
const pos = computed(() => guides.findIndex(item => item.path === route.path))
const previous = computed(() => guides[pos.value - 1])
const next = computed(() => guides[pos.value + 1])
useSeoMeta({title:()=>guide.value?.title,description:()=>guide.value?.description})
</script>

<template>
  <div class="wrap page doc-shell">
    <DocsNav />
    <article v-if="guide" class="doc-content">
      <nav class="crumb" aria-label="Breadcrumb">
        <NuxtLink to="/">Home</NuxtLink><ChevronRight aria-hidden="true" />
        <NuxtLink v-if="route.path!=='/docs'" to="/docs">Docs</NuxtLink><ChevronRight v-if="route.path!=='/docs'" aria-hidden="true" />
        <span aria-current="page">{{ guide.title }}</span>
      </nav>
      <h1>{{ guide.title }}</h1>
      <p class="intro">{{ guide.description }}</p>
      <ContentRenderer :value="guide" />
      <nav class="doc-next" aria-label="Previous and next guides">
        <NuxtLink v-if="previous" :to="previous.path" class="link">Previous: {{ previous.title }}</NuxtLink>
        <NuxtLink v-if="next" :to="next.path" class="link ml-auto">Next: {{ next.title }}</NuxtLink>
      </nav>
    </article>
    <nav v-if="guide?.body?.toc?.links?.length" class="doc-toc" aria-label="On this page">
      <p class="font-semibold text-sm">On this page</p>
      <ul><li v-for="link in guide.body.toc.links" :key="link.id"><a :href="'#'+link.id">{{ link.text }}</a></li></ul>
    </nav>
  </div>
</template>
