import withNuxt from './.nuxt/eslint.config.mjs'

export default withNuxt({
  rules: { 'vue/multi-word-component-names': 'off' },
}, {
  files: ['app/components/ui/**/*.vue'],
  rules: { 'vue/require-default-prop': 'off' },
})
