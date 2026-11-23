import type {
  InitialContextResponse,
  ListPermissionCodeResponse,
  ListRouteResponse,
} from '#/api/generated/admin/service/v1';

import { useQuery, type UseQueryOptions } from '@tanstack/vue-query';

import { apiClient } from '#/api/client';
import { queryClient } from '#/plugins/vue-query';

// Pure functions for use outside Vue context
export async function getMyPermissionCode() {
  return apiClient.adminPortalService.GetMyPermissionCode({});
}

// ------------------------------
// 1. Get navigation routes (left-side menu)
// ------------------------------
export function useGetRouteNavigation(
  options?: UseQueryOptions<ListRouteResponse, Error>,
) {
  return useQuery({
    queryKey: ['getRouteNavigation'],
    queryFn: () => apiClient.adminPortalService.GetNavigation({}),
    ...options,
  });
}

// ==============================================
// Get navigation routes [for Store / external calls] non-hook version
// ==============================================
export async function fetchNavigation() {
  return queryClient.fetchQuery({
    queryKey: ['navigation'],
    queryFn: () => apiClient.adminPortalService.GetNavigation({}),
    staleTime: 0,
    retry: 0,
  });
}

// ------------------------------
// 2. Get current user's permission codes
// ------------------------------
export function useGetMyPermissionCode(
  options?: UseQueryOptions<ListPermissionCodeResponse, Error>,
) {
  return useQuery({
    queryKey: ['getMyPermissionCode'],
    queryFn: () => getMyPermissionCode(),
    ...options,
  });
}

// ==============================================
// Get current user's permission codes [for Store / external calls] non-hook version
// ==============================================
export async function fetchMyPermissionCode() {
  return queryClient.fetchQuery({
    queryKey: ['permissionCode'],
    queryFn: () => getMyPermissionCode(),
    staleTime: 0,
    retry: 0,
  });
}

// ------------------------------
// 3. Get initial context (all data fetched once upon entering the admin panel)
// ------------------------------
export function useGetInitialContext(
  options?: UseQueryOptions<InitialContextResponse, Error>,
) {
  return useQuery({
    queryKey: ['getInitialContext'],
    queryFn: () => apiClient.adminPortalService.GetInitialContext({}),
    ...options,
  });
}

// ==============================================
// Get initial context [for Store / external calls] non-hook version
// ==============================================
export async function fetchInitialContext() {
  return queryClient.fetchQuery({
    queryKey: ['initialContext'],
    queryFn: () => apiClient.adminPortalService.GetInitialContext({}),
    staleTime: 0,
    retry: 0,
  });
}
