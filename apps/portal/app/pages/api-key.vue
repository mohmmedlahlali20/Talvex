<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'

useSeoMeta({ title: 'Get an API key' })
type Issued = {key:string; expires_at:string; quota: {per_minute:number; per_day:number}}
const { issue, revoke } = useSandboxApi({ proxy: true })
const { copy, status } = useClipboard()
const issued = ref<Issued|null>(null)
const revocationKey = ref('')
const busy = ref<'issue'|'revoke'|null>(null)
const error = ref('')
const notice = ref('')

async function newKey() {
  error.value = ''; notice.value = ''; busy.value = 'issue'
  try {
    const res = await issue()
    const body = await res.json()
    if (!res.ok) { error.value = body.error?.message ?? 'Could not issue a key.'; return }
    issued.value = body.data
  } catch { error.value = 'Could not reach the sandbox API.' } finally { busy.value = null }
}

async function revokeKey() {
  error.value = ''; notice.value = ''; busy.value = 'revoke'
  const token = revocationKey.value.trim()
  try {
    const res = await revoke(token)
    if (!res.ok) {
      const body = await res.json()
      error.value = body.error?.message ?? 'Could not revoke the key.'
      return
    }
    if (issued.value?.key === token) issued.value = null
    revocationKey.value = ''
    notice.value = 'Key revoked.'
  } catch { error.value = 'Could not reach the sandbox API.' } finally { busy.value = null }
}

const expiry = computed(() => issued.value ? new Intl.DateTimeFormat('en-GB', {
  dateStyle:'long', timeStyle:'short', timeZone:'UTC',
}).format(new Date(issued.value.expires_at)) : '')
</script>

<template>
  <div class="wrap narrow page">
    <header class="page-head"><h1>Get a sandbox API key</h1><p class="intro">Generate a free key for synthetic fixture endpoints. No account or email is required.</p></header>
    <div class="stack">
      <Alert v-if="error" variant="destructive" role="alert"><AlertTitle>Request failed</AlertTitle><AlertDescription>{{ error }}</AlertDescription></Alert>
      <Alert v-if="notice" role="status"><AlertTitle>{{ notice }}</AlertTitle></Alert>
      <section class="panel panel-pad stack">
        <h2>Issue a key</h2>
        <p class="muted">Copy the complete key as soon as it appears. Talvex stores a hash and cannot recover it.</p>
        <template v-if="issued">
          <div class="key-display mono" role="status" aria-label="New sandbox key">{{ issued.key }}</div>
          <div class="links-inline">
            <Button type="button" @click="copy(issued.key)">{{ status === 'Copied' ? 'Copied' : 'Copy API key' }}</Button>
            <Button variant="outline" as-child><NuxtLink to="/playground">Open playground</NuxtLink></Button>
            <button type="button" class="link" @click="revocationKey = issued.key">Use this key in the revocation form</button>
          </div>
          <p class="muted" aria-live="polite">{{ status === 'Copied' ? '' : status }}</p>
          <p>Expires {{ expiry }} UTC. Quota is {{ issued.quota.per_minute }} requests per minute and {{ issued.quota.per_day }} per UTC day.</p>
          <p class="muted">Send the key with <code class="mono">Authorization: Bearer &lt;key&gt;</code>.</p>
        </template>
        <div v-else><Button type="button" :disabled="busy !== null" @click="newKey">{{ busy === 'issue' ? 'Generating…' : 'Generate API key' }}</Button></div>
      </section>
      <section class="panel panel-pad stack">
        <h2>Revoke a key</h2>
        <p class="muted">Enter the complete key to permanently revoke its access.</p>
        <form class="stack" @submit.prevent="revokeKey">
          <label class="field">Key to revoke<Input v-model="revocationKey" type="password" autocomplete="off" required maxlength="120" /></label>
          <div><Button type="submit" variant="outline" :disabled="busy !== null || !revocationKey.trim()">{{ busy === 'revoke' ? 'Revoking…' : 'Revoke key' }}</Button></div>
        </form>
      </section>
      <p class="muted">See <NuxtLink class="link" to="/docs/rate-limits">rate limits</NuxtLink> and the <NuxtLink class="link" to="/privacy">draft privacy notice</NuxtLink>.</p>
    </div>
  </div>
</template>
