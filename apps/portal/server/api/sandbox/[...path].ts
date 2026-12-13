import type { H3Event } from 'h3'

let cachedKey: { token: string; expiresAt: number } | null = null
let issuingKey: Promise<string> | null = null
const readPaths = new Set(['market/overview', 'market/regions', 'market/sectors', 'market/skills', 'market/occupations', 'data-quality', 'sources'])

export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig(event)
  const path = getRouterParam(event, 'path') || ''
  const upstream = new URL(`/api/v1/sandbox/${path}`, String(config.apiOrigin))
  const method = getMethod(event)

  if (method === 'POST' && path === 'keys') {
    return (await proxy(event, upstream, method)).body
  }

  if (method !== 'GET' || !readPaths.has(path)) {
    throw createError({ statusCode: 405, statusMessage: 'Method not allowed' })
  }

  const token = await getKey(event, String(config.apiOrigin))
  const response = await proxy(event, upstream, method, token)
  if (response.status === 401) {
    cachedKey = null
    return proxy(event, upstream, method, await getKey(event, String(config.apiOrigin)))
  }
  return response.body
})

async function getKey(event: H3Event, origin: string): Promise<string> {
  const now = Date.now()
  if (cachedKey && cachedKey.expiresAt > now) return cachedKey.token
  issuingKey ??= (async () => {
    const response = await proxy(event, new URL('/api/v1/sandbox/keys', origin), 'POST')
    const token = (response.body?.data as { key?: string } | undefined)?.key
    if (!token) throw createError({ statusCode: 503, statusMessage: 'Sandbox key issuance failed' })
    cachedKey = { token, expiresAt: now + 23 * 60 * 60 * 1000 }
    return token
  })().finally(() => { issuingKey = null })
  return issuingKey
}

type ProxyResponse = { status: number; body: Record<string, unknown> | null }

async function proxy(event: H3Event, url: URL, method: string, token?: string): Promise<ProxyResponse> {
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
  const parsed: Record<string, unknown> | null = (() => {
    try { return body ? JSON.parse(body) as Record<string, unknown> : null } catch { return { error: { message: 'Invalid upstream response' } } }
  })()
  return { status: response.status, body: parsed }
}
