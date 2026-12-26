import { defineConfig } from 'astro/config'
import starlight from '@astrojs/starlight'

export default defineConfig({
  base: '/handbook/',
  output: 'static',
  integrations: [
    starlight({ title: 'Operations handbook', disable404Route: true, pagefind: false }),
  ],
})
