import type {
  ComponentRecordType,
  GenerateMenuAndRoutesOptions,
  RouteRecordStringComponent,
} from '@vben-core/typings';
import type { RouteRecordRaw } from 'vue-router';

import { mapTree } from '@vben-core/shared/utils';

/**
 * Dynamically generate routes - backend approach
 */
async function generateRoutesByBackend(
  options: GenerateMenuAndRoutesOptions,
): Promise<RouteRecordRaw[]> {
  const { fetchMenuListAsync, layoutMap = {}, pageMap = {} } = options;

  try {
    const menuRoutes = await fetchMenuListAsync?.();
    if (!menuRoutes) {
      return [];
    }

    const normalizePageMap: ComponentRecordType = {};

    for (const [key, value] of Object.entries(pageMap)) {
      normalizePageMap[normalizeViewPath(key)] = value;
    }

    return convertRoutes(menuRoutes, layoutMap, normalizePageMap);
  } catch (error) {
    console.error(error);
    return [];
  }
}

function convertRoutes(
  routes: RouteRecordStringComponent[],
  layoutMap: ComponentRecordType,
  pageMap: ComponentRecordType,
): RouteRecordRaw[] {
  return mapTree(routes, (node) => {
    const route = node as unknown as RouteRecordRaw;
    const { component, name } = node;

    if (!name) {
      console.error('route name is required', route);
    }

    // layout conversion
    if (component && layoutMap[component]) {
      route.component = layoutMap[component];
      // page component conversion
    } else if (component) {
      const normalizePath = normalizeViewPath(component);

      route.component =
        pageMap[
          normalizePath.endsWith('.vue')
            ? normalizePath
            : `${normalizePath}.vue`
        ];
    }

    return route;
  });
}

function normalizeViewPath(path: string): string {
  // Remove relative path prefixes
  const normalizedPath = path.replace(/^(\.\/|\.\.\/)+/, '');

  // Ensure the path starts with '/'
  const viewPath = normalizedPath.startsWith('/')
    ? normalizedPath
    : `/${normalizedPath}`;

  // This is coupled to the vben-admin directory structure
  return viewPath.replace(/^\/views/, '');
}
export { generateRoutesByBackend };
