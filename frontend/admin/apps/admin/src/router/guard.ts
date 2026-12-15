import type { Router } from 'vue-router';

import {
  DEFAULT_HOME_PATH,
  LOGIN_PATH,
  normalizeHomePath,
} from '@vben/constants';
import { preferences } from '@vben/preferences';
import { useAccessStore, useUserStore } from '@vben/stores';
import { startProgress, stopProgress } from '@vben/utils';

import { accessRoutes, coreRouteNames } from '#/router/routes';
import { useAuthStore, useDictStore } from '#/stores';

import { findFirstMenuPath, generateAccess } from './access';

/** Shown when the signed-in account has no accessible feature at all. */
const FORBIDDEN_PATH = '/403';

/**
 * Whether `path` resolves to a route that was actually registered for this
 * user (and not to the global 404 fallback). Redirect-only routes (e.g. "/")
 * are followed, because their target may have been filtered out.
 */
function isRouteAccessible(router: Router, path: string, depth = 0): boolean {
  const resolved = router.resolve(path);
  if (resolved.matched.some((record) => record.name === 'FallbackNotFound')) {
    return false;
  }

  const redirect = resolved.matched.at(-1)?.redirect;
  if (typeof redirect === 'string' && depth < 5) {
    return isRouteAccessible(router, redirect, depth + 1);
  }

  // A route without a component only redirects; it is not a page to land on.
  return resolved.matched.some((record) => !!record.component);
}

/**
 * Common guard configuration
 * @param router
 */
function setupCommonGuard(router: Router) {
  // Track pages that have already been loaded
  const loadedPaths = new Set<string>();

  router.beforeEach((to) => {
    to.meta.loaded = loadedPaths.has(to.path);

    // Page loading progress bar
    if (!to.meta.loaded && preferences.transition.progress) {
      startProgress();
    }
    return true;
  });

  router.afterEach((to) => {
    // Track whether a page has been loaded; if it has, effects such as subsequent page transition animations are not repeated

    loadedPaths.add(to.path);

    // Stop the page loading progress bar
    if (preferences.transition.progress) {
      stopProgress();
    }
  });
}

/**
 * Access guard configuration
 * @param router
 */
function setupAccessGuard(router: Router) {
  router.beforeEach(async (to, from) => {
    const accessStore = useAccessStore();
    const userStore = useUserStore();
    const authStore = useAuthStore();
    const dictStore = useDictStore();

    // Core routes, which do not need to go through permission interception
    if (coreRouteNames.includes(to.name as string)) {
      if (to.path === LOGIN_PATH && accessStore.accessToken) {
        return decodeURIComponent(
          (to.query?.redirect as string) ||
            normalizeHomePath(userStore.userInfo?.homePath),
        );
      }
      return true;
    }

    // accessToken check
    if (!accessStore.accessToken) {
      // If access permission is explicitly ignored, the route can be accessed
      if (to.meta.ignoreAccess) {
        return true;
      }

      // Without access permission, redirect to the login page
      if (to.fullPath !== LOGIN_PATH) {
        return {
          path: LOGIN_PATH,
          // If not needed, simply remove the query
          query:
            to.fullPath === DEFAULT_HOME_PATH
              ? {}
              : { redirect: encodeURIComponent(to.fullPath) },
          // Carry the current target page so it can be redirected to again after login
          replace: true,
        };
      }
      return to;
    }

    // Whether dynamic routes have already been generated
    if (accessStore.isAccessChecked) {
      return true;
    }

    // RBAC is disabled: prepare the session and grant every route to any signed-in user.
    if (!(await authStore.prepareAccess())) {
      return false;
    }

    // Preload dictionary data; some pages may use it, and without preloading it may cause page flicker
    await dictStore.fetchAllDictEntries();

    // Generate menus and routes filtered by the user's permission codes
    const { accessibleMenus, accessibleRoutes } = await generateAccess({
      router,
      routes: accessRoutes,
    });

    // Save menu information and route information
    accessStore.setAccessMenus(accessibleMenus);
    accessStore.setAccessRoutes(accessibleRoutes);
    accessStore.setIsAccessChecked(true);

    let redirectPath = (from.query.redirect ??
      (to.path === DEFAULT_HOME_PATH
        ? normalizeHomePath(userStore.userInfo?.homePath)
        : to.fullPath)) as string;
    redirectPath = decodeURIComponent(redirectPath);

    // Target page is not registered for this user → land on the first
    // accessible menu instead of a dead 404 page.
    if (!isRouteAccessible(router, redirectPath)) {
      redirectPath = findFirstMenuPath(accessibleMenus) ?? FORBIDDEN_PATH;
    }

    return {
      ...router.resolve(redirectPath),
      replace: true,
    };
  });
}

/**
 * Project guard configuration
 * @param router
 */
function createRouterGuard(router: Router) {
  /** Common */
  setupCommonGuard(router);
  /** Access permission */
  setupAccessGuard(router);
}

export { createRouterGuard };
