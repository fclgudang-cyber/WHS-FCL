import type {
  inventoryservicev1_GetMovementTrendRequest,
  inventoryservicev1_GetStockQuantOverviewRequest,
  inventoryservicev1_GetStockQuantRequest,
  inventoryservicev1_ListStockQuantResponse,
  inventoryservicev1_StockQuant,
  inventoryservicev1_StockQuantOverview,
} from '#/api/generated/admin/service/v1';

import {
  useQuery,
  type UseQueryOptions,
} from '@tanstack/vue-query';

import { apiClient } from '#/api/client';
import { queryClient } from '#/plugins/vue-query';
import { type PaginationQuery } from '#/transport/rest';

// ==============================
// Stock quantity (read-only: modeled after Odoo stock.quant, quantity changes only on picking validation)
// ==============================

export function useListStockQuants(
  query: PaginationQuery,
  options?: UseQueryOptions<inventoryservicev1_ListStockQuantResponse, Error>,
) {
  return useQuery({
    queryKey: ['listStockQuants', query],
    queryFn: () => apiClient.stockQuantService.List(query.toRawParams()),
    ...options,
  });
}

export async function fetchListStockQuants(params: PaginationQuery) {
  return queryClient.fetchQuery({
    queryKey: ['listStockQuants', params],
    queryFn: () => apiClient.stockQuantService.List(params.toRawParams()),
    staleTime: 0,
    retry: 0,
  });
}

export function useGetStockQuant(
  req: inventoryservicev1_GetStockQuantRequest,
  options?: UseQueryOptions<inventoryservicev1_StockQuant, Error>,
) {
  return useQuery({
    queryKey: ['getStockQuant', req],
    queryFn: () => apiClient.stockQuantService.Get(req),
    ...options,
  });
}

// ==============================
// Inventory operations overview (dashboard aggregation)
// ==============================

export function useGetStockQuantOverview(
  req: inventoryservicev1_GetStockQuantOverviewRequest,
  options?: UseQueryOptions<inventoryservicev1_StockQuantOverview, Error>,
) {
  return useQuery({
    queryKey: ['getStockQuantOverview', req],
    queryFn: () => apiClient.stockQuantService.GetOverview(req),
    ...options,
  });
}

export async function fetchStockQuantOverview(
  req: inventoryservicev1_GetStockQuantOverviewRequest,
) {
  return queryClient.fetchQuery({
    queryKey: ['getStockQuantOverview', req],
    queryFn: () => apiClient.stockQuantService.GetOverview(req),
    staleTime: 0,
    retry: 0,
  });
}

// Fetch the inventory movement trend for the last 30 days (for the dashboard line chart).
export async function fetchMovementTrend(
  req: inventoryservicev1_GetMovementTrendRequest = {},
) {
  return queryClient.fetchQuery({
    queryKey: ['getMovementTrend'],
    queryFn: () => apiClient.stockQuantService.GetMovementTrend(req),
    staleTime: 0,
    retry: 0,
  });
}
