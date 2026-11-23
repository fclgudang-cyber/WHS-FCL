import { createApp, watchEffect } from 'vue';

import { registerAccessDirective } from '@vben/access';
import { preferences, updatePreferences } from '@vben/preferences';
import { initStores, useAccessStore } from '@vben/stores';
import '@vben/styles';
import '@vben/styles/antd';

import { useTitle } from '@vueuse/core';

import { $t, setupI18n } from '#/locales';
import { setupVueQuery } from '#/plugins/vue-query';
import { RequestClient } from '#/transport/rest';

import { initComponentAdapter } from './adapter/component';
import App from './app.vue';
import { registerGlobComp } from './registerGlobComp';
import { router } from './router';
import { setupTokenSerializer } from './stores/token-serializer';
import { useAuthStore } from './stores';

async function bootstrap(namespace: string) {
  // Initialize component adapters
  await initComponentAdapter();

  const app = createApp(App);

  // Register global components
  registerGlobComp(app);

  // Initialize Vue Query
  setupVueQuery(app);

  // Configure i18n
  await setupI18n(app);

  // Configure pinia stores
  await initStores(app, { namespace });

  // Nama aplikasi selalu mengikuti environment (abaikan preferensi lama yang tersimpan).
  updatePreferences({ app: { name: import.meta.env.VITE_APP_TITLE || 'Warehouse FCL' } });

  // AUD9-M5: Inject the token persistence encryption/decryption serializer.
  // Must run before the first instantiation of useAccessStore() (below), otherwise the initial hydration uses the plaintext default serializer.
  setupTokenSerializer();

  // Inject RequestClient callbacks (business layer → infrastructure layer)
  // Must run after initStores because getToken depends on accessStore
  const accessStore = useAccessStore();
  const authStore = useAuthStore();
  RequestClient.init(import.meta.env.VITE_GLOB_API_URL, {
    getToken: () => accessStore.accessToken,
    refreshToken: () => authStore.refreshToken(),
    onReAuthenticate: () => authStore.reauthenticate(),
    onError: (msg) => console.error('[RequestClient]', msg),
  });

  // Install access directives
  registerAccessDirective(app);

  // Configure routes and route guards
  app.use(router);

  // Dynamically update the title
  watchEffect(() => {
    if (preferences.app.dynamicTitle) {
      const routeTitle = router.currentRoute.value.meta?.title;
      const pageTitle =
        (routeTitle ? `${$t(routeTitle)} - ` : '') + preferences.app.name;
      useTitle(pageTitle);
    }
  });

  app.mount('#app');
}

export { bootstrap };
