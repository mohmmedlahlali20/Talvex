export default defineEventHandler((event) => {
  const origin = String(useRuntimeConfig(event).public.siteOrigin)
  setResponseHeader(event, 'Content-Type', 'text/plain; charset=utf-8')
  return `User-agent: *\nAllow: /\nSitemap: ${new URL('/sitemap.xml', origin)}\n`
})
