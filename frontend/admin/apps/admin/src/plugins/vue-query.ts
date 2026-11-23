import type { App } from 'vue';
import { defineAsyncComponent } from 'vue';

import { QueryClient, VueQueryPlugin } from '@tanstack/vue-query';

/** Global QueryClient instance, for use outside hooks (Store, route guards, etc.) */
export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      // List/detail queries are never cached: staleTime=0 makes data expire immediately and hits the backend on every mount;
      // gcTime=0 immediately reclaims the cached object when a query loses its subscribers, avoiding retention of the default 5 minutes of historical data.
      staleTime: 0,
      gcTime: 0,
      retry: false,
      refetchOnWindowFocus: false,
      refetchOnReconnect: false,
    },
  },
});

/** Vue Query Devtools component (loaded only in development, null in production) */
export const TanstackQueryDevtools = import.meta.env.DEV
  ? defineAsyncComponent(async () => {
      const m = await import('@tanstack/vue-query-devtools');
      return m.VueQueryDevtools;
    })
  : null;

export function setupVueQuery(app: App) {
  app.use(VueQueryPlugin, {
    queryClient,
  });
}
