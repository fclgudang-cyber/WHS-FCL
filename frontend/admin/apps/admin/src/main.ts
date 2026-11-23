import { initPreferences } from '@vben/preferences';
import { unmountGlobalLoading } from '@vben/utils';

import { overridesPreferences } from './preferences';

/**
 * Load and render pages only after the application initialization is complete
 */
async function initApplication() {
  // name is used to specify the unique project identifier
  // It distinguishes preferences of different projects, the key prefix for stored data, and other data that needs to be isolated
  const env = import.meta.env.PROD ? 'prod' : 'dev';
  const appVersion = import.meta.env.VITE_APP_VERSION;
  const namespace = `${import.meta.env.VITE_APP_NAMESPACE}-${appVersion}-${env}`;

  // Initialize app preferences
  await initPreferences({
    namespace,
    overrides: overridesPreferences,
  });

  // Start the application and mount it
  // Main logic and views of the Vue application
  const { bootstrap } = await import('./bootstrap');
  await bootstrap(namespace);

  // Remove and destroy the loading screen
  unmountGlobalLoading();
}

initApplication();
