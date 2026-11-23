import type { RouteRecordRaw } from 'vue-router';

// Define the module type
interface RouteModuleType {
  default: RouteRecordRaw[];
}

/**
 * Merge the default exports of dynamic route modules
 * @param routeModules Dynamically imported route module object
 * @returns The merged route configuration array
 */
function mergeRouteModules(
  routeModules: Record<string, unknown>,
): RouteRecordRaw[] {
  const mergedRoutes: RouteRecordRaw[] = [];

  for (const routeModule of Object.values(routeModules)) {
    const moduleRoutes = (routeModule as RouteModuleType)?.default ?? [];
    mergedRoutes.push(...moduleRoutes);
  }

  return mergedRoutes;
}

export { mergeRouteModules };

export type { RouteModuleType };
