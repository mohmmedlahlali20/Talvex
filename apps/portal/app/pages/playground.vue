<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Skeleton } from '@/components/ui/skeleton'

useSeoMeta({ title: 'API playground' })
const api = useSandboxApi({ proxy: true })
const endpoint = ref<keyof typeof api.endpoints>('overview')
const token = ref('')
const page = ref(1)
const perPage = ref(10)
const pending = ref(false)
const failure = ref('')
const result = ref<{status:number;ms:number;body:string;headers:[string,string][]}|null>(null)
const requestCopy = useClipboard()
const responseCopy = useClipboard()
const preview = computed(() => `curl '${api.endpointUrl(endpoint.value, page.value, perPage.value)}' \\\n  -H "Authorization: Bearer $TALVEX_API_KEY"`)
async function send() {
  pending.value = true; failure.value = ''; result.value = null
  const start = performance.now()
  try {
    const response = await api.read(endpoint.value, token.value.trim(), page.value, perPage.value)
    let body: string
    try { body = JSON.stringify(await response.json(), null, 2) } catch { body = 'The API did not return a JSON response.' }
    result.value = {status:response.status,ms:Math.round(performance.now()-start),body,headers:Array.from(response.headers.entries())}
  } catch { failure.value = 'Could not reach the Talvex API. Check service status and try again.' } finally { pending.value = false }
}
</script>

<template>
  <div class="wrap page">
    <header class="page-head"><h1>API playground</h1><p class="intro">Send a real request to the synthetic sandbox and inspect the response.</p></header>
    <div class="split">
      <section class="panel">
        <header class="panel-head"><h2>Request</h2><NuxtLink class="link" to="/api-key">Get a key</NuxtLink></header>
        <form class="panel-pad stack" @submit.prevent="send">
          <label class="field">Endpoint<select v-model="endpoint"><option v-for="(choice,key) in api.endpoints" :key="key" :value="key">{{ choice.label }}</option></select></label>
          <label class="field">Sandbox API key<Input v-model="token" required type="password" autocomplete="off" maxlength="120" placeholder="tvx_test_…" /></label>
          <div v-if="api.endpoints[endpoint].paginated" class="field-row">
            <label class="field">Page<Input v-model.number="page" required type="number" min="1" max="1000" /></label>
            <label class="field">Rows per page<Input v-model.number="perPage" required type="number" min="1" max="50" /></label>
          </div>
          <div class="code-frame">
            <div class="code-header"><span class="mono">cURL preview</span><Button variant="ghost" size="sm" type="button" @click="requestCopy.copy(preview)">{{ requestCopy.status.value === 'Copied' ? 'Copied' : 'Copy request' }}</Button></div>
            <pre>{{ preview }}</pre>
          </div>
          <div><Button type="submit" :disabled="pending">{{ pending ? 'Sending…' : 'Send request' }}</Button></div>
          <p class="muted text-sm">The key is held in this page’s memory and sent only to the configured Talvex API.</p>
        </form>
      </section>
      <section class="panel" :aria-busy="pending">
        <header class="panel-head"><h2>Response</h2><span v-if="result" class="mono text-sm" role="status" :class="result.status < 400 ? 'ok-text' : 'bad-text'">{{ result.status }} · {{ result.ms }} ms</span></header>
        <div class="panel-pad">
          <div v-if="pending" class="stack" role="status"><span class="sr-only">Waiting for API response</span><Skeleton class="h-4 w-3/4" /><Skeleton class="h-4 w-2/3" /><Skeleton class="h-4 w-3/5" /></div>
          <Alert v-else-if="failure" variant="destructive" role="alert"><AlertTitle>Request failed</AlertTitle><AlertDescription>{{ failure }}</AlertDescription></Alert>
          <Tabs v-else-if="result" default-value="body">
            <TabsList><TabsTrigger value="body">JSON</TabsTrigger><TabsTrigger value="headers">Headers</TabsTrigger></TabsList>
            <TabsContent value="body">
              <div class="code-frame"><div class="code-header"><span class="mono">Response body</span><Button size="sm" variant="ghost" @click="responseCopy.copy(result.body)">{{ responseCopy.status.value === 'Copied' ? 'Copied' : 'Copy response' }}</Button></div><pre>{{ result.body }}</pre></div>
            </TabsContent>
            <TabsContent value="headers">
              <Table><TableHeader><TableRow><TableHead>Header</TableHead><TableHead>Value</TableHead></TableRow></TableHeader><TableBody>
                <TableRow v-for="[name, value] in result.headers" :key="name"><TableCell class="mono">{{ name }}</TableCell><TableCell>{{ value }}</TableCell></TableRow>
              </TableBody></Table>
            </TabsContent>
          </Tabs>
          <p v-else class="muted">Send a request to see its status, duration, headers and JSON.</p>
        </div>
      </section>
    </div>
  </div>
</template>
