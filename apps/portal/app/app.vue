<script setup lang="ts">
const { theme } = usePortalTheme()
const route = useRoute()
const config = useRuntimeConfig()
const canonical = computed(() => new URL(route.path, String(config.public.siteOrigin)).href)

useHead({
  htmlAttrs: { lang: 'en', class: () => theme.value, 'data-theme': () => theme.value },
  titleTemplate: (title) => title ? `${title} · Talvex` : 'Talvex API',
  link: [{ rel: 'canonical', href: canonical }, { rel: 'icon', type: 'image/svg+xml', href: '/talvex.svg' }],
})
useSeoMeta({
  description: 'Build against Talvex’s synthetic Morocco-focused labor market API sandbox.',
  ogSiteName: 'Talvex',
  ogType: 'website',
  ogTitle: 'Talvex Developer Portal',
  ogDescription: 'Developer guides, API reference and an interactive synthetic sandbox.',
  ogUrl: canonical,
  twitterCard: 'summary',
})
</script>

<template>
  <NuxtLayout><NuxtPage /></NuxtLayout>
</template>
