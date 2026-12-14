import { fileURLToPath, URL } from 'node:url';

import Vue from '@vitejs/plugin-vue';
import VueJsx from '@vitejs/plugin-vue-jsx';
import { configDefaults, defineConfig } from 'vitest/config';

export default defineConfig({
  plugins: [Vue(), VueJsx()],
  resolve: {
    alias: {
      // The admin app resolves `#/` to its src directory (see apps/admin/package.json imports).
      '#': fileURLToPath(new URL('apps/admin/src', import.meta.url)),
    },
  },
  test: {
    environment: 'happy-dom',
    exclude: [...configDefaults.exclude, '**/e2e/**'],
    server: {
      deps: {
        // Workspace packages are consumed from source/dist; inline them so the
        // shared component registry stays a single module instance.
        inline: [/@vben/],
      },
    },
    setupFiles: ['./vitest.setup.ts'],
  },
});
