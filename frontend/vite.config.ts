import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import path from 'path';

// https://vite.dev/config/
export default defineConfig({
  base: '',
  plugins: [tailwindcss(), svelte()],
  build: {
    outDir: 'build',
    emptyOutDir: true
  },
  resolve: {
    alias: {
      $lib: path.resolve("./src/lib"),
    },
  },
});
