import { ref } from 'vue'

const theme = ref<'light' | 'dark'>('light')

function apply(value: 'light' | 'dark') {
  theme.value = value
  document.documentElement.dataset.theme = value
  document.documentElement.style.colorScheme = value
}

export function initializeTheme() {
  const stored = localStorage.getItem('talvex.theme')
  apply(stored === 'dark' || (!stored && matchMedia('(prefers-color-scheme: dark)').matches) ? 'dark' : 'light')
}

export function useTheme() {
  return {
    theme,
    toggleTheme() {
      const value = theme.value === 'dark' ? 'light' : 'dark'
      apply(value)
      localStorage.setItem('talvex.theme', value)
    },
  }
}
