import type { GenerateMenuAndRoutesOptions } from '@vben/types';

import { cloneDeep, generateMenus } from '@vben/utils';

/**
 * RBAC is disabled in this deployment: every signed-in user receives all
 * routes and menus. No role/permission codes are fetched or evaluated.
 */
async function generateAccess(options: GenerateMenuAndRoutesOptions) {
  const routes = cloneDeep(options.routes);

  routes.forEach((route) => {
    options.router.addRoute(route);
  });

  const accessibleMenus = await generateMenus(routes, options.router);

  return { accessibleMenus, accessibleRoutes: routes };
}

export { generateAccess };
