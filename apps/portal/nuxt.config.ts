import tailwindcss from '@tailwindcss/vite'

export default defineNuxtConfig({
  compatibilityDate: '2025-07-15',
  devtools: { enabled: false },
  modules: ['@nuxt/content', '@nuxt/eslint', 'shadcn-nuxt'],
  css: ['~/assets/app.css'],
  vite: { plugins: [tailwindcss()] },
  shadcn: { prefix: '', componentDir: './app/components/ui' },
  content: {
    experimental: { sqliteConnector: 'native' },
    build: { markdown: { highlight: {
      theme: { default: 'github-light', dark: 'github-dark' },
      langs: ['bash', 'json', 'javascript', 'python', 'php', 'go'],
    } } },
  },
  runtimeConfig: {
    apiOrigin: 'http://talvex.test',
    public: {
      apiOrigin: 'http://talvex.test',
      siteOrigin: 'http://localhost:3000',
    },
  },
  nitro: {
    output: { dir: process.env.TALVEX_NUXT_OUTPUT_DIR || '.output' },
    serverAssets: [{ baseName: 'contracts', dir: '../../contracts/openapi' }],
  },
  routeRules: {
    '/**': { headers: {
      'X-Content-Type-Options': 'nosniff',
      'Referrer-Policy': 'no-referrer',
      'X-Frame-Options': 'DENY',
    } },
  },
})
