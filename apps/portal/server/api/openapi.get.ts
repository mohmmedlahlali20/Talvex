export default defineEventHandler(async (event) => {
  const spec = await useStorage('assets:contracts').getItem<Record<string, unknown>>('sandbox-v1.json')
  if (!spec) throw createError({statusCode:503,statusMessage:'OpenAPI contract unavailable'})
  const url = new URL(String(useRuntimeConfig(event).public.apiOrigin)).origin
  return { ...spec, servers: [{url,description:'Talvex API'}] }
})
