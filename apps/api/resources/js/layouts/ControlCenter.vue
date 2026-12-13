<script setup lang="ts">
import { computed, ref } from 'vue'
import { Head, Link, router, usePage } from '@inertiajs/vue3'
import { ChevronRight, LogOut, Menu, Moon, PanelLeftClose, PanelLeftOpen, Sun, X } from '@lucide/vue'
import { DialogClose, DialogContent, DialogOverlay, DialogPortal, DialogRoot, DialogTitle, DialogTrigger } from 'reka-ui'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import Brand from '@/components/shared/Brand.vue'
import Navigation from '@/components/layout/Navigation.vue'
import { useTheme } from '@/composables/theme'

defineProps<{title: string; description?: string; parent?: {label: string; href: string}}>()
const page = usePage<{admin: {name: string; email: string} | null; environment: string}>()
const compact = ref(localStorage.getItem('talvex.sidebar') === 'compact')
const mobile = ref(false)
const {theme,toggleTheme} = useTheme()
const initials = computed(() => page.props.admin?.name.split(/\s+/).slice(0,2).map(word => word[0]).join('').toUpperCase() || 'A')
function toggleSidebar() {
  compact.value = !compact.value
  localStorage.setItem('talvex.sidebar', compact.value ? 'compact' : 'expanded')
}
</script>

<template>
  <Head :title="title" />
  <a href="#main-content" class="button skip">Skip to content</a>
  <div class="shell" :class="{compact}">
    <aside class="sidebar">
      <div class="side-header">
        <Brand />
        <button class="icon-button" :aria-label="compact ? 'Expand sidebar' : 'Collapse sidebar'" :aria-expanded="!compact" @click="toggleSidebar">
          <PanelLeftOpen v-if="compact" aria-hidden="true" /><PanelLeftClose v-else aria-hidden="true" />
        </button>
      </div>
      <Navigation />
      <div class="side-footer"><span class="dot" aria-hidden="true" /><span>{{ page.props.environment }} environment</span></div>
    </aside>
    <div class="min-w-0">
      <header class="topbar">
        <div class="breadcrumb" aria-label="Breadcrumb">
          <DialogRoot v-model:open="mobile">
            <DialogTrigger class="icon-button mobile-toggle" aria-label="Open navigation"><Menu aria-hidden="true" /></DialogTrigger>
            <DialogPortal>
              <DialogOverlay class="menu-overlay" />
              <DialogContent class="mobile-drawer" :aria-describedby="undefined">
                <DialogTitle class="sr-only">Control Center navigation</DialogTitle>
                <div class="side-header">
                  <Brand />
                  <DialogClose class="icon-button" aria-label="Close navigation"><X aria-hidden="true" /></DialogClose>
                </div>
                <Navigation @navigate="mobile=false" />
                <div class="side-footer"><span class="dot" aria-hidden="true" /><span>{{ page.props.environment }} environment</span></div>
              </DialogContent>
            </DialogPortal>
          </DialogRoot>
          <Link class="breadcrumb-home" href="/admin">Control Center</Link>
          <ChevronRight class="breadcrumb-home" aria-hidden="true" />
          <Link v-if="parent" :href="parent.href" class="link">{{ parent.label }}</Link>
          <ChevronRight v-if="parent" aria-hidden="true" />
          <span aria-current="page">{{ title }}</span>
        </div>
        <div class="top-actions">
          <button class="icon-button" :aria-label="theme === 'light' ? 'Switch to dark theme' : 'Switch to light theme'" @click="toggleTheme">
            <Moon v-if="theme === 'light'" aria-hidden="true" /><Sun v-else aria-hidden="true" />
          </button>
          <DropdownMenu>
            <DropdownMenuTrigger class="avatar" aria-label="Account menu">{{ initials }}</DropdownMenuTrigger>
            <DropdownMenuContent :side-offset="8" align="end" class="min-w-48">
              <DropdownMenuLabel>
                <div class="font-semibold">{{ page.props.admin?.name }}</div>
                <div class="subtle">{{ page.props.admin?.email }}</div>
              </DropdownMenuLabel>
              <DropdownMenuSeparator />
              <DropdownMenuItem @select="router.post('/logout')"><LogOut aria-hidden="true" />Log out</DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </header>
      <main id="main-content" class="main-content" tabindex="-1">
        <div class="page-header">
          <div><h1>{{ title }}</h1><p v-if="description">{{ description }}</p></div>
          <slot name="actions" />
        </div>
        <slot />
      </main>
    </div>
  </div>
</template>
