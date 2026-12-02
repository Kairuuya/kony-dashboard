import { ApiRequestError } from '../auth/api'
import type {
  BatchSummary,
  CategoryValue,
  DashboardSummary,
  ItemSummary,
  ModuleTrend,
  OpenOrderAging,
  OrderHistoryPage,
  PaginationMeta,
  ProductionFilterState,
  ProductionOrder,
  ProductionOrderPage,
  SnapshotComparison,
  TopItem,
  TrendGranularity,
  TrendPoint,
  WorkCenterBacklog,
  WorkCenterModuleMatrix,
  WorkCenterSummary,
} from './types'

export function buildFilterSearchParams(
  filters: Partial<ProductionFilterState>,
  extra?: Record<string, string | number | undefined>,
): URLSearchParams {
  const params = new URLSearchParams()
  if (filters.snapshotId) params.set('snapshotId', filters.snapshotId)
  if (filters.snapshotScope && filters.snapshotScope !== 'latest') {
    params.set('snapshotScope', filters.snapshotScope)
  }
  if (filters.from) params.set('from', filters.from)
  if (filters.to) params.set('to', filters.to)
  if (filters.status) params.set('status', filters.status)
  if (filters.remainStatus) params.set('remainStatus', filters.remainStatus)
  if (filters.workCenter) params.set('workCenter', filters.workCenter)
  if (filters.moduleId) params.set('moduleId', filters.moduleId)
  if (filters.batch) params.set('batch', filters.batch)
  if (filters.itemNumber) params.set('itemNumber', filters.itemNumber)
  if (filters.itemName) params.set('itemName', filters.itemName)
  if (filters.production) params.set('production', filters.production)
  if (filters.activeOnly) params.set('activeOnly', 'true')

  if (extra) {
    for (const [k, v] of Object.entries(extra)) {
      if (v !== undefined && v !== '') {
        params.set(k, String(v))
      }
    }
  }
  return params
}

async function fetchJson<T>(url: string): Promise<T> {
  const response = await fetch(url, { credentials: 'same-origin' })
  if (!response.ok) {
    let code = 'request_failed'
    let message = `Request failed with status ${response.status}`
    try {
      const body = (await response.json()) as {
        error?: { code: string; message: string }
      }
      if (body.error) {
        code = body.error.code
        message = body.error.message
      }
    } catch {
      // ignore non-json
    }
    throw new ApiRequestError(response.status, code, message)
  }
  return (await response.json()) as T
}

export function fetchDashboardSummary(filters: ProductionFilterState) {
  const qs = buildFilterSearchParams(filters).toString()
  return fetchJson<DashboardSummary>(`/api/v1/dashboard/summary?${qs}`)
}

export function fetchProductionTrend(
  filters: ProductionFilterState,
  granularity: TrendGranularity,
) {
  const qs = buildFilterSearchParams(filters, { granularity }).toString()
  return fetchJson<{ data: TrendPoint[]; granularity: TrendGranularity }>(
    `/api/v1/analytics/production-trend?${qs}`,
  )
}

export function fetchStatusDistribution(filters: ProductionFilterState) {
  const qs = buildFilterSearchParams(filters).toString()
  return fetchJson<{ data: CategoryValue[] }>(
    `/api/v1/analytics/status-distribution?${qs}`,
  )
}

export function fetchWorkCenterDistribution(
  filters: ProductionFilterState,
  limit = 12,
) {
  const qs = buildFilterSearchParams(filters, { limit }).toString()
  return fetchJson<{ data: CategoryValue[] }>(
    `/api/v1/analytics/quantity-by-work-center?${qs}`,
  )
}

export function fetchModuleDistribution(filters: ProductionFilterState) {
  const qs = buildFilterSearchParams(filters).toString()
  return fetchJson<{ data: CategoryValue[] }>(
    `/api/v1/analytics/quantity-by-module?${qs}`,
  )
}

export function fetchTopItems(filters: ProductionFilterState, limit = 10) {
  const qs = buildFilterSearchParams(filters, { limit }).toString()
  return fetchJson<{ data: TopItem[] }>(`/api/v1/analytics/top-items?${qs}`)
}

export function fetchBatchDistribution(filters: ProductionFilterState) {
  const qs = buildFilterSearchParams(filters).toString()
  return fetchJson<{ data: CategoryValue[] }>(
    `/api/v1/analytics/batch-distribution?${qs}`,
  )
}

export function fetchSnapshotComparison(
  baseSnapshotId: string,
  targetSnapshotId: string,
  filters: ProductionFilterState,
) {
  const qs = buildFilterSearchParams(filters, {
    baseSnapshotId,
    targetSnapshotId,
  }).toString()
  return fetchJson<SnapshotComparison>(
    `/api/v1/analytics/snapshot-compare?${qs}`,
  )
}

export function fetchOpenBacklogByWorkCenter(
  filters: ProductionFilterState,
  limit = 12,
) {
  const qs = buildFilterSearchParams(filters, { limit }).toString()
  return fetchJson<{ data: WorkCenterBacklog[] }>(
    `/api/v1/analytics/open-backlog-by-work-center?${qs}`,
  )
}

export function fetchOpenOrderAging(filters: ProductionFilterState) {
  const qs = buildFilterSearchParams(filters).toString()
  return fetchJson<OpenOrderAging>(`/api/v1/analytics/open-order-aging?${qs}`)
}

export function fetchWorkCenterModuleMatrix(
  filters: ProductionFilterState,
  limit = 12,
) {
  const qs = buildFilterSearchParams(filters, { limit }).toString()
  return fetchJson<WorkCenterModuleMatrix>(
    `/api/v1/analytics/work-center-module-matrix?${qs}`,
  )
}

export function fetchModuleTrend(
  filters: ProductionFilterState,
  granularity: TrendGranularity,
) {
  const qs = buildFilterSearchParams(filters, { granularity }).toString()
  return fetchJson<ModuleTrend>(`/api/v1/analytics/module-trend?${qs}`)
}

export function fetchProductionOrders(
  filters: ProductionFilterState,
  page: number,
  pageSize: number,
  sortBy: string,
  sortDir: 'ASC' | 'DESC',
) {
  const qs = buildFilterSearchParams(filters, {
    page,
    pageSize,
    sortBy,
    sortDir,
  }).toString()
  return fetchJson<ProductionOrderPage>(`/api/v1/production-orders?${qs}`)
}

export async function fetchProductionOrder(
  productionCode: string,
): Promise<ProductionOrder> {
  const res = await fetchJson<{ order: ProductionOrder }>(
    `/api/v1/production-orders/${encodeURIComponent(productionCode)}`,
  )
  return res.order
}

export function fetchProductionOrderHistory(
  productionCode: string,
  page = 1,
  pageSize = 25,
) {
  return fetchJson<OrderHistoryPage>(
    `/api/v1/production-orders/${encodeURIComponent(productionCode)}/history?page=${page}&pageSize=${pageSize}`,
  )
}

export function fetchWorkCenters(filters: ProductionFilterState) {
  const qs = buildFilterSearchParams(filters).toString()
  return fetchJson<{ data: WorkCenterSummary[] }>(
    `/api/v1/work-centers?${qs}`,
  )
}

export function fetchItems(
  filters: ProductionFilterState,
  page = 1,
  pageSize = 25,
) {
  const qs = buildFilterSearchParams(filters, { page, pageSize }).toString()
  return fetchJson<{
    data: ItemSummary[]
    meta: { pagination: PaginationMeta }
  }>(`/api/v1/items?${qs}`)
}

export function fetchBatches(filters: ProductionFilterState) {
  const qs = buildFilterSearchParams(filters).toString()
  return fetchJson<{ data: BatchSummary[] }>(`/api/v1/batches?${qs}`)
}

export function getReportExportUrl(filters: ProductionFilterState): string {
  const qs = buildFilterSearchParams(filters).toString()
  return qs
    ? `/api/v1/reports/production.xlsx?${qs}`
    : '/api/v1/reports/production.xlsx'
}
