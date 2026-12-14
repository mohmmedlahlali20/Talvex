import type { H3Event } from 'h3'

let cachedKey: { token: string; expiresAt: number } | null = null
let issuingKey: Promise<KeyResult> | null = null
let refreshingKey: Promise<KeyResult> | null = null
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

  const key = await getKey(event, String(config.apiOrigin))
  if (key.failure) return key.failure.body
  const token = key.token
  const response = await proxy(event, upstream, method, token)
  if (response.status === 401) {
    cachedKey = null
    const refreshed = await getKey(event, String(config.apiOrigin), true)
    if (refreshed.failure) return refreshed.failure.body
    return (await proxy(event, upstream, method, refreshed.token)).body
  }
  return response.body
})

type KeyResult = { token?: string; failure?: ProxyResponse }

async function getKey(event: H3Event, origin: string, force = false): Promise<KeyResult> {
  const now = Date.now()
  if (!force && cachedKey && cachedKey.expiresAt > now) return { token: cachedKey.token }
  if (force && refreshingKey) return refreshingKey
  issuingKey ??= (async () => {
    const response = await proxy(event, new URL('/api/v1/sandbox/keys', origin), 'POST')
    if (response.status < 200 || response.status >= 300) return { failure: response }
    const token = (response.body?.data as { key?: string } | undefined)?.key
    if (!token) {
      setResponseStatus(event, 502)
      return { failure: { status: 502, body: { error: { code: 'invalid_upstream_response', message: 'Sandbox key issuance returned an invalid response.' } } } }
    }
    cachedKey = { token, expiresAt: now + 23 * 60 * 60 * 1000 }
    return { token }
  })().finally(() => { issuingKey = null })
  if (force) refreshingKey = issuingKey.finally(() => { refreshingKey = null })
  return force ? refreshingKey! : issuingKey!
}

type ProxyResponse = { status: number; body: Record<string, unknown> | null }

async function proxy(event: H3Event, url: URL, method: string, token?: string): Promise<ProxyResponse> {
  // Herd registers local domains in the Windows hosts file, which the Nuxt
  // runtime may not resolve in managed/dev shells. Keep the virtual host for
  // Laravel routing while connecting to loopback explicitly.
  const requestURL = new URL(url)
  const host = requestURL.hostname
  const headers: Record<string, string> = { Accept: 'application/json', ...(token ? { Authorization: `Bearer ${token}` } : {}) }
  if (host === 'talvex.test') {
    requestURL.hostname = '127.0.0.1'
    headers.Host = host
  }
  const response = await fetch(requestURL, {
    method,
    headers,
    signal: AbortSignal.timeout(10_000),
  }).catch((error) => {
    throw createError({ statusCode: 503, statusMessage: error instanceof Error ? error.message : 'Sandbox unavailable' })
  })
  const body = await response.text()
  setResponseStatus(event, response.status)
  setResponseHeaders(event, { 'content-type': response.headers.get('content-type') || 'application/json' })
  for (const header of ['retry-after', 'x-ratelimit-limit', 'x-ratelimit-remaining', 'x-ratelimit-reset', 'x-dailylimit-limit', 'x-dailylimit-remaining', 'x-dailylimit-reset']) {
    const value = response.headers.get(header)
    if (value) setResponseHeader(event, header, value)
  }
  const parsed: Record<string, unknown> | null = (() => {
    try { return body ? JSON.parse(body) as Record<string, unknown> : null } catch { return { error: { message: 'Invalid upstream response' } } }
  })()
  return { status: response.status, body: parsed }
}
