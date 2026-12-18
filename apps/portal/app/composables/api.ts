export function useSandboxApi(options: { proxy?: boolean } = {}) {
  const config = useRuntimeConfig()
  const proxied = options.proxy === true
  const apiOrigin = computed(() => new URL(String(config.public.apiOrigin || config.apiOrigin || 'http://127.0.0.1:18081')).origin)
  const endpoints = {
    overview: { path: '/api/v1/sandbox/market/overview', label: 'Market overview', paginated: false },
    regions: { path: '/api/v1/sandbox/market/regions', label: 'Regions', paginated: true },
    sectors: { path: '/api/v1/sandbox/market/sectors', label: 'Sectors', paginated: true },
    skills: { path: '/api/v1/sandbox/market/skills', label: 'Skills', paginated: true },
    occupations: { path: '/api/v1/sandbox/market/occupations', label: 'Occupations', paginated: true },
    'data-quality': { path: '/api/v1/sandbox/data-quality', label: 'Data quality', paginated: true },
    sources: { path: '/api/v1/sandbox/sources', label: 'Source registry', paginated: true },
  } as const
  type Endpoint = keyof typeof endpoints

  function endpointUrl(key: Endpoint, page?: number, perPage?: number) {
    const route = endpoints[key]
    const url = new URL(proxied ? route.path.replace('/api/v1/sandbox', '/api/sandbox') : route.path, proxied ? 'http://nuxt.local' : apiOrigin.value)
    if (route.paginated && page) url.searchParams.set('page', String(page))
    if (route.paginated && perPage) url.searchParams.set('per_page', String(perPage))
    return url
  }

  async function request(url: URL, method: 'GET' | 'POST', key?: string) {
    if (!proxied && (!['http:', 'https:'].includes(url.protocol) || url.origin !== apiOrigin.value)) {
      throw new Error('Unexpected API origin')
    }
    return fetch(proxied ? `${url.pathname}${url.search}` : url, {
      method,
      headers: { Accept: 'application/json', ...(key ? { Authorization: `Bearer ${key}` } : {}) },
      credentials: 'omit',
      redirect: 'error',
      signal: AbortSignal.timeout(10_000),
      cache: 'no-store',
    })
  }

  return {
    apiOrigin, endpoints, endpointUrl,
    read: (key: Endpoint, token: string, page?: number, perPage?: number) => request(endpointUrl(key, page, perPage), 'GET', token),
    liveRead: (key: Endpoint | 'weekly-comparison', page?: number, perPage?: number) => {
      const operation = key === 'data-quality' || key === 'sources' ? key : `market/${key}`
      const url = new URL(`/api/market/${operation}`, 'http://nuxt.local')
      if (page) url.searchParams.set('page', String(page)); if (perPage) url.searchParams.set('per_page', String(perPage))
      return fetch(`${url.pathname}${url.search}`, { headers: { Accept: 'application/json' }, credentials: 'omit', cache: 'no-store', signal: AbortSignal.timeout(10_000) })
    },
    issue: () => request(new URL(proxied ? '/api/sandbox/keys' : '/api/v1/sandbox/keys', proxied ? 'http://nuxt.local' : apiOrigin.value), 'POST'),
    revoke: (token: string) => request(new URL(proxied ? '/api/sandbox/keys/revoke' : '/api/v1/sandbox/keys/revoke', proxied ? 'http://nuxt.local' : apiOrigin.value), 'POST', token),
    probe: (kind: 'health' | 'readiness') => request(new URL(`/api/v1/${kind}`, apiOrigin.value), 'GET'),
  }
}
