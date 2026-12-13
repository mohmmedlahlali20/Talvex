<script setup lang="ts">
import { ApiReference } from '@scalar/api-reference'
import '@scalar/api-reference/style.css'

const {theme} = usePortalTheme()
const {apiOrigin} = useSandboxApi()
const configuration = computed(() => ({
  url: '/api/openapi',
  servers: [{url:apiOrigin.value,description:'Talvex API'}],
  proxyUrl: '',
  hideTestRequestButton: true,
  hideClientButton: true,
  showDeveloperTools: 'never' as const,
  hideDarkModeToggle: true,
  hideModels: false,
  darkMode: theme.value==='dark',
  persistAuth: false,
  telemetry: false,
  agent: { disabled:true },
  withDefaultFonts: false,
  customCss: '.scalar-app .light-mode, .scalar-app .dark-mode { --scalar-color-accent: var(--brand-ink); }',
}))
</script>

<template>
  <div class="scalar-frame"><ApiReference :configuration="configuration" /></div>
</template>
