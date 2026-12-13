import { createApp, h, type DefineComponent } from 'vue'
import { createInertiaApp } from '@inertiajs/vue3'
import { resolvePageComponent } from 'laravel-vite-plugin/inertia-helpers'
import '@fontsource/geist/400.css'
import '@fontsource/geist/500.css'
import '@fontsource/geist/600.css'
import '@fontsource/geist/700.css'
import '@fontsource/geist-mono/400.css'
import '../css/app.css'
import { initializeTheme } from './composables/theme'

initializeTheme()
void createInertiaApp({
  title: (title) => title ? `${title} · Talvex` : 'Talvex',
  resolve: (name) => resolvePageComponent<DefineComponent>(`./pages/${name}.vue`, import.meta.glob<DefineComponent>('./pages/**/*.vue', { import: 'default' })),
  progress: { color: '#4c46a9', showSpinner: false },
  setup({ el, App, props, plugin }) {
    createApp({ render: () => h(App, props) }).use(plugin).mount(el)
  },
})
