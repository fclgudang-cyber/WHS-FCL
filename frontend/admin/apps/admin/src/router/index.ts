import {
  createRouter,
  createWebHashHistory,
  createWebHistory,
} from 'vue-router';

import { resetStaticRoutes } from '@vben/utils';

import { createRouterGuard } from './guard';
import { routes } from './routes';

/**
 *  @zh_CN Create the vue-router instance
 */
const router = createRouter({
  history:
    import.meta.env.VITE_ROUTER_HISTORY === 'hash'
      ? createWebHashHistory(import.meta.env.VITE_BASE)
      : createWebHistory(import.meta.env.VITE_BASE),
  // The initial list of routes that should be added to the router.
  routes,
  scrollBehavior: (to, _from, savedPosition) => {
    if (savedPosition) {
      return savedPosition;
    }
    return to.hash ? { behavior: 'smooth', el: to.hash } : { left: 0, top: 0 };
  },
  // Whether trailing slashes should be forbidden.
  // strict: true,
});

const resetRoutes = () => resetStaticRoutes(router, routes);

// Map off any stale-chunk failures from an open tab across deploys:
// force a full reload so the fresh index.html + chunks are picked up.
router.onError((error) => {
  const msg = String(error?.message ?? error ?? '');
  if (
    /chunk|loading chunk|failed to fetch|dynamically imported module|importing a module/i.test(
      msg,
    )
  ) {
    // eslint-disable-next-line no-console
    console.warn('[router] chunk load failed, hard reload', msg);
    window.location.reload();
    return;
  }
  throw error;
});

// Create route guards
createRouterGuard(router);

export { resetRoutes, router };
