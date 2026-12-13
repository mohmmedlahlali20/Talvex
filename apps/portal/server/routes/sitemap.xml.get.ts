import { publicPaths } from '#shared/public-paths'

export default defineEventHandler((event) => {
  const origin = String(useRuntimeConfig(event).public.siteOrigin)
  setResponseHeader(event, 'Content-Type', 'application/xml; charset=utf-8')
  const entries = publicPaths.map(path => `<url><loc>${new URL(path, origin).href.replace(/&/g, '&amp;')}</loc></url>`)
  return `<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">${entries.join('')}</urlset>`
})
