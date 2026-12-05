export type PeriodValidationStatus =
  | 'SELECT DATE'
  | 'INVALID DATE RANGE'
  | 'NO DATA'
  | 'VALID PERIOD'

export interface RowValidationIssue {
  productionOrder: string
  productionBatch: string
  workCenter: string
  itemNumber: string
  scheduleDate: string
  field: string
  code: string
  message: string
}

export interface AxDashboardMetrics {
  periodStatus: PeriodValidationStatus
  startDate: string
  endDate: string
  minAvailableDate: string
  maxAvailableDate: string
  whePercent: number
  productivityIndexKgPerMh: number
  planningProductivityIndex: number
  productionLossKg: number
  productionLossPercent: number
  planningTonnageKg: number
  actualMaterialInputKg: number
  actualOutputKg: number
  productionAchievementPercent: number
  loadingBreakdown: {
    production: number
    packing: number
    prepare: number
    dailyActivity: number
    pouring: number
    spray: number
    additional: number
    supporting: number
  }
  loadingDonut: {
    utilizedHours: number
    remainingHours: number
    overloadHours: number
    totalLoading: number
    availableWorking: number
  }
  trends: Array<{
    date: string
    planningProductivityIndex: number
    actualProductivityIndex: number
    lossPercent: number
    totalLoadingHours: number
    availableHours: number
  }>
  machinePerformance: Array<{
    workCenter: string
    loadingHoursMh: number
    planKg: number
    actualKg: number
    lossPercent: number
    achievementPercent: number
  }>
  dataCompleteness: {
    productionTotal: number
    productionCompleted: number
    productionPercent: number
    workingDaysTotal: number
    workingDaysCovered: number
    workingHoursPercent: number
    unresolvedCount: number
    dashboardDataStatus: string
    unresolvedIssues: RowValidationIssue[]
  }
}

export async function fetchAxDashboard(
  startDate: string,
  endDate: string,
  snapshotId?: string,
): Promise<AxDashboardMetrics> {
  const params = new URLSearchParams()
  if (startDate) params.set('startDate', startDate)
  if (endDate) params.set('endDate', endDate)
  if (snapshotId) params.set('snapshotId', snapshotId)

  const res = await fetch(
    `/api/v1/analytics/ax-dashboard?${params.toString()}`,
    {
      credentials: 'include',
    },
  )
  if (!res.ok) {
    throw new Error(`Failed to load AX dashboard (${res.status})`)
  }
  return (await res.json()) as AxDashboardMetrics
}
