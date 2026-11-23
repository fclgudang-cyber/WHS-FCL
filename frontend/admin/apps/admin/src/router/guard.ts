import type { Router } from 'vue-router';

import { DEFAULT_HOME_PATH, LOGIN_PATH, normalizeHomePath } from '@vben/constants';
import { preferences } from '@vben/preferences';
import { useAccessStore, useUserStore } from '@vben/stores';
import { startProgress, stopProgress } from '@vben/utils';

import { accessRoutes, coreRouteNames } from '#/router/routes';
import { useAuthStore, useDictStore } from '#/stores';

import { generateAccess } from './access';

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

    // Generate the route table
    // List of role identifiers owned by the currently logged-in user

    const userPermissionCodes = await authStore.getUserPermissionCodes();
    if (!userPermissionCodes) {
      return false;
    }

    // Preload dictionary data; some pages may use it, and without preloading it may cause page flicker
    await dictStore.fetchAllDictEntries();

    // Generate menus and routes
    const { accessibleMenus, accessibleRoutes } = await generateAccess({
      roles: userPermissionCodes,
      router,
      // It will be shown in the menu, but access will be redirected to 403
      routes: accessRoutes,
    });

    // Save menu information and route information
    accessStore.setAccessMenus(accessibleMenus);
    accessStore.setAccessRoutes(accessibleRoutes);
    accessStore.setIsAccessChecked(true);

    const redirectPath = (from.query.redirect ??
      (to.path === DEFAULT_HOME_PATH
        ? normalizeHomePath(userStore.userInfo?.homePath)
        : to.fullPath)) as string;

    return {
      ...router.resolve(decodeURIComponent(redirectPath)),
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
