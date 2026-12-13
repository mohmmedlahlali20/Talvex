<script setup lang="ts">
import { Menu, Moon, Sun } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import { Sheet, SheetContent, SheetTitle, SheetTrigger } from '@/components/ui/sheet'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'

const links = [
  { label: 'Market insights', url: '/market-insights' },
  { label: 'Documentation', url: '/docs' },
  { label: 'Playground', url: '/playground' },
  { label: 'Pricing', url: '/pricing' },
  { label: 'Status', url: '/status' },
]
const { theme, toggle } = usePortalTheme()
const mobile = ref(false)
</script>

<template>
  <header class="site-header">
    <div class="wrap site-nav">
      <Brand />
      <nav class="desktop-nav" aria-label="Main navigation">
        <NuxtLink v-for="link in links" :key="link.url" :to="link.url">{{ link.label }}</NuxtLink>
      </nav>
      <div class="header-actions">
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger as-child>
              <Button variant="ghost" size="icon" :aria-label="theme === 'light' ? 'Switch to dark theme' : 'Switch to light theme'" @click="toggle">
                <Moon v-if="theme === 'light'" aria-hidden="true" /><Sun v-else aria-hidden="true" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>{{ theme === 'light' ? 'Dark theme' : 'Light theme' }}</TooltipContent>
          </Tooltip>
        </TooltipProvider>
        <Button as-child size="sm" class="header-key"><NuxtLink to="/api-key">Get API key</NuxtLink></Button>
        <Sheet v-model:open="mobile">
          <SheetTrigger as-child>
            <Button class="mobile-toggle" variant="outline" size="icon" aria-label="Open navigation"><Menu aria-hidden="true" /></Button>
          </SheetTrigger>
          <SheetContent side="right" :aria-describedby="undefined">
            <SheetTitle>Navigation</SheetTitle>
            <nav class="mobile-nav" aria-label="Mobile navigation">
              <NuxtLink v-for="link in links" :key="link.url" :to="link.url" @click="mobile = false">{{ link.label }}</NuxtLink>
              <NuxtLink to="/api-key" @click="mobile = false">Get API key</NuxtLink>
            </nav>
          </SheetContent>
        </Sheet>
      </div>
    </div>
  </header>
</template>
