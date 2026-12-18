const allowed = new Set(['overview', 'regions', 'sectors', 'skills', 'occupations', 'weekly-comparison'])
export default defineEventHandler(async (event) => {
  const path = getRouterParam(event, 'path') || ''
  const operation = path.startsWith('market/') ? path.slice(7) : path
  if (getMethod(event) !== 'GET' || !allowed.has(operation)) throw createError({ statusCode: 405, statusMessage: 'Method not allowed' })
  const config = useRuntimeConfig(event)
  const url = new URL(`/api/v1/market/${operation}`, String(config.apiOrigin))
  const query = getQuery(event); for (const key of ['page', 'per_page']) if (query[key]) url.searchParams.set(key, String(query[key]))
  const response = await fetch(url, { headers: { Accept: 'application/json' }, signal: AbortSignal.timeout(10_000) })
  const body = await response.text(); setResponseStatus(event, response.status); setResponseHeader(event, 'content-type', response.headers.get('content-type') || 'application/json')
  return body ? JSON.parse(body) : null
})
