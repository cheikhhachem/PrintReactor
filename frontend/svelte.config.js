import { vitePreprocess } from '@sveltejs/vite-plugin-svelte'
import { preprocessMeltUI } from '@melt-ui/pp'

/** @type {import("@sveltejs/vite-plugin-svelte").SvelteConfig} */

const config = {
  preprocess: [
    vitePreprocess(),
    preprocessMeltUI()
  ],
}
export default config
