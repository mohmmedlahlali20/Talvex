import type { H3Event } from 'h3'

let cachedKey: { token: string; expiresAt: number } | null = null

export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig(event)
  const path = getRouterParam(event, 'path') || ''
  const upstream = new URL(`/api/v1/sandbox/${path}`, String(config.apiOrigin))
  const method = getMethod(event)

  if (method === 'POST' && path === 'keys') {
    return proxy(event, upstream, method)
  }

  if (method !== 'GET' || path.includes('..')) {
    throw createError({ statusCode: 405, statusMessage: 'Method not allowed' })
  }

  const now = Date.now()
  if (!cachedKey || cachedKey.expiresAt <= now) {
    const issued = await proxy(event, new URL('/api/v1/sandbox/keys', String(config.apiOrigin)), 'POST') as { data?: { key?: string } }
    const token = issued.data?.key
    if (!token) throw createError({ statusCode: 503, statusMessage: 'Sandbox key issuance failed' })
    cachedKey = { token, expiresAt: now + 23 * 60 * 60 * 1000 }
  }

  return proxy(event, upstream, method, cachedKey.token)
})

async function proxy(event: H3Event, url: URL, method: string, token?: string) {
  const response = await fetch(url, {
    method,
    headers: { Accept: 'application/json', ...(token ? { Authorization: `Bearer ${token}` } : {}) },
    signal: AbortSignal.timeout(10_000),
  }).catch((error) => {
    throw createError({ statusCode: 503, statusMessage: error instanceof Error ? error.message : 'Sandbox unavailable' })
  })
  const body = await response.text()
  setResponseStatus(event, response.status)
  setResponseHeaders(event, { 'content-type': response.headers.get('content-type') || 'application/json' })
  return body ? JSON.parse(body) : null
}
