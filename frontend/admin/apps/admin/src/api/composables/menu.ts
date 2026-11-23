import type {
  permissionservicev1_Menu as Menu,
  permissionservicev1_Menu_Type as Menu_Type,
  permissionservicev1_DeleteMenuRequest,
  permissionservicev1_GetMenuRequest,
  permissionservicev1_ListMenuResponse,
  permissionservicev1_Menu,
} from '#/api/generated/admin/service/v1';

import { computed } from 'vue';

import { i18n } from '@vben/locales';

import {
  useMutation,
  type UseMutationOptions,
  useQuery,
  type UseQueryOptions,
} from '@tanstack/vue-query';

import { apiClient } from '#/api/client';
import { queryClient } from '#/plugins/vue-query';
import { makeUpdateMask, type PaginationQuery } from '#/transport/rest';

const t = i18n.global.t;

// ==============================
// Menu management
// ==============================

export function useListMenus(
  query: PaginationQuery,
  options?: UseQueryOptions<permissionservicev1_ListMenuResponse, Error>,
) {
  return useQuery({
    queryKey: ['listMenus', query],
    queryFn: () => apiClient.menuService.List(query.toRawParams()),
    ...options,
  });
}

export async function fetchListMenus(params: PaginationQuery) {
  return queryClient.fetchQuery({
    queryKey: ['listMenus', params],
    queryFn: () => apiClient.menuService.List(params.toRawParams()),
    staleTime: 0,
    retry: 0,
  });
}

export function useGetMenu(
  req: permissionservicev1_GetMenuRequest,
  options?: UseQueryOptions<permissionservicev1_Menu, Error>,
) {
  return useQuery({
    queryKey: ['getMenu', req],
    queryFn: () => apiClient.menuService.Get(req),
    ...options,
  });
}

export function useCreateMenu(
  options?: UseMutationOptions<object, Error, Record<string, any>>,
) {
  return useMutation({
    mutationFn: (values) =>
      apiClient.menuService.Create({ data: { ...values } as Menu }),
    ...options,
  });
}

export function useUpdateMenu(
  options?: UseMutationOptions<
    object,
    Error,
    { id: number; values: Record<string, any> }
  >,
) {
  return useMutation({
    mutationFn: ({ id, values }: { id: number; values: Record<string, any> }) =>
      apiClient.menuService.Update({
        id,
        data: { ...values } as any,
        updateMask: makeUpdateMask(Object.keys(values ?? {})),
      }),
    ...options,
  });
}

export function useDeleteMenu(
  options?: UseMutationOptions<
    object,
    Error,
    permissionservicev1_DeleteMenuRequest
  >,
) {
  return useMutation({
    mutationFn: (data) => apiClient.menuService.Delete(data),
    ...options,
  });
}

// ==============================
// Sync menus (push frontend static routes to the backend)
// ==============================


/**
 * Convert frontend static route definitions to the backend menu sync request format
 *
 * Traverse the route tree, extract fields such as path / name / component / redirect / meta,
 * and map them to the permissionservicev1_Menu structure.
 *
 * component path rules:
 * - Layout components → "BasicLayout" / "IFrameView"
 * - Page components → paths relative to views/, e.g. "app/opm/user/index.vue"
 */
/**
 * Convert a list of frontend static route definitions into a backend menu sync request
 */

// ==============================
// Menu enums and utility functions
// ==============================

export const menuTypeList = computed(() => [
  { value: 'CATALOG', label: t('enum.menu.type.CATALOG') },
  { value: 'MENU', label: t('enum.menu.type.MENU') },
  { value: 'BUTTON', label: t('enum.menu.type.BUTTON') },
  { value: 'EMBEDDED', label: t('enum.menu.type.EMBEDDED') },
  { value: 'LINK', label: t('enum.menu.type.LINK') },
]);

export function menuTypeToName(menuType: any): string {
  const values = menuTypeList.value;
  const matchedItem = values.find((item) => item.value === menuType);
  return matchedItem ? matchedItem.label : '';
}

export function menuTypeToColor(menuType: Menu_Type) {
  switch (menuType) {
    case 'BUTTON': {
      return '#F56C6C';
    }
    case 'CATALOG': {
      return '#27AE60';
    }
    case 'EMBEDDED': {
      return '#4096FF';
    }
    case 'LINK': {
      return '#9B59B6';
    }
    case 'MENU': {
      return '#165DFF';
    }
    default: {
      return '#86909C';
    }
  }
}

export const isCatalog = (type: string) => type === 'CATALOG';
export const isMenu = (type: string) => type === 'MENU';
export const isButton = (type: string) => type === 'BUTTON';
export const isEmbedded = (type: string) => type === 'EMBEDDED';
export const isLink = (type: string) => type === 'LINK';

export function travelMenuChild(
  nodes: Menu[] | undefined,
  parent: Menu,
): boolean {
  if (nodes === undefined) return false;
  if (parent.parentId === 0 || parent.parentId === undefined) {
    nodes.push(parent);
    return true;
  }
  for (const node of nodes) {
    if (node === undefined) continue;
    if (node.id === parent.parentId) {
      if (node.children !== undefined) node.children.push(parent);
      return true;
    }
    if (travelMenuChild(node.children, parent)) return true;
  }
  return false;
}

export function buildMenuTree(menus: Menu[]): Menu[] {
  // Deep copy to avoid mutating the original data in the vue-query cache
  const cloned = structuredClone(menus);
  const tree: Menu[] = [];
  for (const menu of cloned) {
    if (!menu) continue;
    if (menu.parentId !== 0 && menu.parentId !== undefined) continue;
    tree.push(menu);
  }
  for (const menu of cloned) {
    if (!menu) continue;
    if (menu.parentId === 0 || menu.parentId === undefined) continue;
    if (travelMenuChild(tree, menu)) continue;
    tree.push(menu);
  }
  return tree;
}
