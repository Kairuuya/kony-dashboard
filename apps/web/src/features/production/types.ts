export type SnapshotScope = 'latest' | 'missing' | 'all'
export type TrendGranularity = 'day' | 'week' | 'month'

export interface ProductionFilterState {
  snapshotId: string
  compareWith: string
  snapshotScope: SnapshotScope
  from: string
  to: string
  status: string
  remainStatus: string
  workCenter: string
  moduleId: string
  batch: string
  itemNumber: string
  itemName: string
  production: string
  activeOnly: boolean
}

export interface ProductionOrder {
  productionCode: string
  itemNumber: string
  textDescription: string
  quantity: string
  status: string
  remainStatus: string | null
  pool: string
  workCenterRaw: string
  workCenterKey: string
  workCenterCasefoldKey: string
  effectiveWorkCenter: string
  productionBatch: string
  scheduleDate: string
  moduleId: string | null
  itemName: string
  lastSeenImportBatchId: string
  presentInLatestSnapshot: boolean
  updatedAt: string
}

export interface PaginationMeta {
  page: number
  pageSize: number
  totalItems: number
  totalPages: number
}

export interface ProductionOrderPage {
  data: ProductionOrder[]
  meta: {
    pagination: PaginationMeta
  }
}

export interface OrderHistoryEntry {
  id: string
  importBatchId: string
  action: 'inserted' | 'updated' | 'missing_from_snapshot'
  beforePayload: Record<string, unknown> | null
  afterPayload: Record<string, unknown> | null
  recordedAt: string
}

export interface OrderHistoryPage {
  data: OrderHistoryEntry[]
  meta: {
    pagination: PaginationMeta
  }
}

export interface DashboardSummary {
  productionOrderCount: number
  openOrderCount: number
  quantitySum: string
  distinctItemCount: number
  workCenterCount: number
  casefoldVariantGroups: number
  latestImportBatchId: string | null
  latestImportFilename: string | null
  latestAppliedAt: string | null
  minScheduleDate: string | null
  maxScheduleDate: string | null
  activeSnapshotId: string | null
  activeSnapshotState: string | null
  activeSnapshotFilename: string | null
}

export interface TrendPoint {
  period: string
  orderCount: number
  quantitySum: string
  endedCount: number
  openCount: number
  endedQuantitySum: string
  openQuantitySum: string
}

export interface CategoryValue {
  label: string
  isMissing: boolean
  orderCount: number
  quantitySum: string
}

export interface TopItem {
  itemNumber: string
  itemName: string
  orderCount: number
  quantitySum: string
}

export interface SnapshotComparison {
  baseSummary: DashboardSummary
  targetSummary: DashboardSummary
  baseStatus: CategoryValue[]
  targetStatus: CategoryValue[]
}

export interface WorkCenterSummary {
  workCenterKey: string
  casefoldKey: string
  rawVariants: string[]
  orderCount: number
  quantitySum: string
}

export interface ItemSummary {
  itemNumber: string
  itemName: string
  orderCount: number
  quantitySum: string
}

export interface BatchSummary {
  productionBatch: string
  orderCount: number
  quantitySum: string
}

export interface WorkCenterBacklog {
  workCenter: string
  createdCount: number
  estimatedCount: number
  reportedCount: number
  otherOpenCount: number
  totalOpenCount: number
  openQuantitySum: string
}

export interface AgingBucket {
  bucket: string
  createdCount: number
  estimatedCount: number
  reportedCount: number
  otherOpenCount: number
  totalOpenCount: number
  openQuantitySum: string
}

export interface OpenOrderAging {
  asOfDate: string
  data: AgingBucket[]
}

export interface WorkCenterModuleCell {
  workCenter: string
  moduleId: string
  isMissing: boolean
  orderCount: number
  quantitySum: string
}

export interface WorkCenterModuleMatrix {
  workCenters: string[]
  modules: string[]
  cells: WorkCenterModuleCell[]
}

export interface ModuleTrendSeries {
  moduleId: string
  isMissing: boolean
  data: string[]
}

export interface ModuleTrend {
  granularity: TrendGranularity
  periods: string[]
  series: ModuleTrendSeries[]
}
