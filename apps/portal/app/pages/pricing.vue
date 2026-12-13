<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { Table, TableBody, TableCell, TableRow } from '@/components/ui/table'
useSeoMeta({title:'Pricing'})
</script>

<template>
  <div class="wrap narrow page">
    <header class="page-head"><h1>Pricing</h1><p class="intro">Talvex offers a free sandbox for evaluating the API and testing integrations.</p></header>
    <section class="panel">
      <header class="panel-head"><h2>Free Sandbox</h2><strong class="mono">$0</strong></header>
      <Table><TableBody>
        <TableRow><TableCell class="font-medium">Data</TableCell><TableCell>Synthetic fixtures</TableCell></TableRow>
        <TableRow><TableCell class="font-medium">Key lifetime</TableCell><TableCell>30 days by default</TableCell></TableRow>
        <TableRow><TableCell class="font-medium">Request quota</TableCell><TableCell>10 per minute and 100 per UTC day by default</TableCell></TableRow>
        <TableRow><TableCell class="font-medium">Access</TableCell><TableCell>Anonymous key issuance with rate limits</TableCell></TableRow>
      </TableBody></Table>
      <div class="panel-pad"><Button as-child><NuxtLink to="/api-key">Get API key</NuxtLink></Button></div>
    </section>
    <p class="intro">Commercial access is currently unavailable.</p>
  </div>
</template>
