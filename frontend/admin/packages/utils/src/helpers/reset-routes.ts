import type { Router, RouteRecordName, RouteRecordRaw } from 'vue-router';

import { traverseTreeValues } from '@vben-core/shared/utils';

/**
 * @zh_CN Reset all routes, except those in the specified whitelist
 */
export function resetStaticRoutes(router: Router, routes: RouteRecordRaw[]) {
  // Get the names of all static route nodes, including children, and exclude routes without a name field
  const staticRouteNames = traverseTreeValues<
    RouteRecordRaw,
    RouteRecordName | undefined
  >(routes, (route) => {
    // These routes need a specified name; otherwise, routes without a name cannot be deleted when routes are reset
    if (!route.name) {
      console.warn(
        `The route with the path ${route.path} needs to have the field name specified.`,
      );
    }
    return route.name;
  });

  const { getRoutes, hasRoute, removeRoute } = router;
  const allRoutes = getRoutes();
  allRoutes.forEach(({ name }) => {
    // Only routes that exist in the route table and are not in the whitelist need to be removed
    if (name && !staticRouteNames.includes(name) && hasRoute(name)) {
      removeRoute(name);
    }
  });
}
