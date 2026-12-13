export function usePortalTheme() {
  const preference = useCookie<'light' | 'dark'>('talvex-portal-theme', {
    default: () => 'light', sameSite: 'lax', maxAge: 31_536_000,
  })
  const theme = useState<'light' | 'dark'>('talvex-portal-theme', () => preference.value)

  function toggle() {
    theme.value = theme.value === 'dark' ? 'light' : 'dark'
    preference.value = theme.value
  }

  return { theme, toggle }
}
