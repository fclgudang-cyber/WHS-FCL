import { defineOverridesPreferences } from '@vben/preferences';

/**
 * @description Project configuration file
 * Only part of the project configuration needs to be overridden; settings that don't need overriding can be omitted and will automatically use the defaults
 * !!! Clear the cache after changing the configuration, otherwise the changes may not take effect
 */
export const overridesPreferences = defineOverridesPreferences({
  // overrides
  app: {
    name: import.meta.env.VITE_APP_TITLE,
    accessMode: import.meta.env.VITE_ROUTER_ACCESS_MODE,
    locale: 'en-US',
  },
});
