import type { GenerateMenuAndRoutesOptions } from '@vben/types';
import type { RouteRecordRaw } from 'vue-router';

import { useAccessStore } from '@vben/stores';
import { cloneDeep, generateMenus } from '@vben/utils';

import { hasAnyAuthority } from '#/constants/permissions';

/** Join a parent path with a (possibly relative) child path. */
function joinPath(base: string, path: string): string {
  if (!path) {
    return base || '/';
  }
  if (path.startsWith('/')) {
    return path;
  }
  return `${base.replace(/\/+$/, '')}/${path}`;
}

/** Collect every absolute path declared under the given routes. */
function collectPaths(
  routes: RouteRecordRaw[],
  base = '',
  acc = new Set<string>(),
): Set<string> {
  for (const route of routes) {
    const fullPath = joinPath(base, route.path);
    acc.add(fullPath);
    if (route.children?.length) {
      collectPaths(route.children, fullPath, acc);
    }
  }
  return acc;
}

/**
 * A pure alias route: only redirects, never renders anything (legacy URLs).
 * These are always registered but must not keep an otherwise empty menu alive.
 */
function isAliasRoute(route: RouteRecordRaw): boolean {
  return !route.component && !!route.redirect;
}

/**
 * Drop every route the current user cannot access.
 *
 * - A leaf route is kept when `meta.authority` is empty or intersects the
 *   user's permission codes.
 * - A parent route is kept only when at least one child survives, and its
 *   `redirect` is repointed to the first surviving child.
 */
function filterAccessRoutes(
  routes: RouteRecordRaw[],
  codes: Set<string>,
  base = '',
): RouteRecordRaw[] {
  const result: RouteRecordRaw[] = [];

  for (const route of routes) {
    const fullPath = joinPath(base, route.path);

    if (route.children?.length) {
      const kept = filterAccessRoutes(route.children, codes, fullPath);
      const realChildren = kept.filter((child) => !isAliasRoute(child));
      const aliasChildren = kept.filter((child) => isAliasRoute(child));

      // Alias children only survive when they are still useful: either a real
      // page is reachable, or the parent itself is granted.
      let children: RouteRecordRaw[];
      if (realChildren.length > 0) {
        children = [...realChildren, ...aliasChildren];
      } else if (
        hasAnyAuthority(route.meta?.authority as string[] | undefined, codes)
      ) {
        children = aliasChildren;
      } else {
        children = [];
      }

      if (children.length === 0) {
        continue;
      }

      const clone: RouteRecordRaw = { ...route, children } as RouteRecordRaw;

      // Keep the original redirect only when it still points to a kept child.
      const allowedPaths = collectPaths(children, fullPath);
      const redirect = (route as { redirect?: unknown }).redirect;
      const firstChild = children[0];
      if (
        firstChild &&
        typeof redirect === 'string' &&
        !allowedPaths.has(redirect)
      ) {
        (clone as { redirect?: string }).redirect = joinPath(
          fullPath,
          firstChild.path,
        );
      }

      result.push(clone);
      continue;
    }

    if (hasAnyAuthority(route.meta?.authority as string[] | undefined, codes)) {
      result.push(route);
    }
  }

  return result;
}

/** First navigable menu path (depth first). */
function findFirstMenuPath(
  menus: Array<{ children?: any[]; path?: string }>,
): string | undefined {
  for (const menu of menus) {
    if (menu.children?.length) {
      const childPath = findFirstMenuPath(menu.children);
      if (childPath) {
        return childPath;
      }
    } else if (menu.path) {
      return menu.path;
    }
  }
  return undefined;
}

async function generateAccess(options: GenerateMenuAndRoutesOptions) {
  const accessStore = useAccessStore();
  const codes = new Set<string>(accessStore.accessCodes ?? []);

  const routes = filterAccessRoutes(cloneDeep(options.routes), codes);

  routes.forEach((route) => {
    options.router.addRoute(route);
  });

  const accessibleMenus = await generateMenus(routes, options.router);

  return { accessibleMenus, accessibleRoutes: routes };
}

export { findFirstMenuPath, generateAccess };
