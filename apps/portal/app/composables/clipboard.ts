export function useClipboard() {
  const status = ref('')

  async function copy(value: string) {
    try {
      await navigator.clipboard.writeText(value)
      status.value = 'Copied'
    } catch {
      status.value = 'Clipboard unavailable. Select the text to copy it.'
    }
  }
  return { status, copy }
}
