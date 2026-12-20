import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vite'

// https://vite.dev/config/
export default defineConfig({
  // Share one KaTeX build between markdown-it's require() and the splitter's import.
  resolve: {
    alias: [{ find: /^katex$/, replacement: 'katex/dist/katex.js' }]
  },
  devtools: {
    // Remove this `apply` property to enable devtools for build as well
    apply: 'serve'
  },
  plugins: [vue()]
})
