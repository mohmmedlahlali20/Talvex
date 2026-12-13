<script setup lang="ts">
import { List, Search } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Dialog, DialogContent, DialogTitle } from '@/components/ui/dialog'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { guides } from '@/lib/guides'

const searchOpen = ref(false)
const query = ref('')
const {data: sections} = await useAsyncData('portal-guide-search', () => queryCollectionSearchSections('guides'), {default:()=>[]})
const results = computed(() => {
  const term = query.value.toLowerCase().trim()
  return term ? sections.value.filter(section => `${section.title} ${section.content}`.toLowerCase().includes(term)).slice(0, 10) : []
})
</script>

<template>
  <aside class="doc-sidebar">
    <div class="docs-mobile">
      <DropdownMenu>
        <DropdownMenuTrigger as-child><Button variant="outline" size="sm"><List aria-hidden="true" /> Guides</Button></DropdownMenuTrigger>
        <DropdownMenuContent>
          <DropdownMenuItem v-for="guide in guides" :key="guide.path" as-child><NuxtLink :to="guide.path">{{ guide.title }}</NuxtLink></DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      <Button variant="outline" size="sm" @click="searchOpen=true"><Search aria-hidden="true" /> Search docs</Button>
    </div>
    <div class="doc-desktop">
      <Button variant="outline" class="mb-3 w-full justify-start" @click="searchOpen=true"><Search aria-hidden="true" /> Search docs</Button>
      <nav aria-label="Documentation"><ul><li v-for="guide in guides" :key="guide.path"><NuxtLink :to="guide.path">{{ guide.title }}</NuxtLink></li></ul></nav>
    </div>
    <Dialog v-model:open="searchOpen">
      <DialogContent :aria-describedby="undefined">
        <DialogTitle>Search documentation</DialogTitle>
        <Input v-model="query" type="search" aria-label="Search documentation" placeholder="Search guides and sections" />
        <ul v-if="results.length" class="search-results">
          <li v-for="section in results" :key="section.id">
            <NuxtLink :to="section.id" @click="searchOpen=false">{{ section.title }}</NuxtLink>
          </li>
        </ul>
        <p v-else class="muted text-sm">{{ query ? 'No matching sections.' : 'Enter a term to search the developer guides.' }}</p>
      </DialogContent>
    </Dialog>
  </aside>
</template>
