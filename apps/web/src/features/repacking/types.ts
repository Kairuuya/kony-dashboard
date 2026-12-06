export type MachineType = 'proses' | 'packing'
export type MasterStatus = 'active' | 'non'

export interface Employee {
  id: string
  name: string
  position: string
  status: MasterStatus
  updatedAt: string
}

export interface WorkCenterMaster {
  id: number
  workCenter: string
  machineType: MachineType
  pairingWorkCenter: string
  status: MasterStatus
  updatedAt: string
}

export interface MasterCycleTime {
  itemName?: string
  id: number
  itemNumber: string
  workCenter: string
  cycleTimeSec: number
  mp: number
  beratPerKemasan: number
  updatedAt: string
}

export interface CalculatedMetrics {
  effectiveCycleTimeSec?: number
  loadingHours: number
  workingHours: number
  whePercent: number
  planningKemasanKg: number
  aktualBeratKg: number
  lossPacking: number
  overPlanningKg?: number
}

export interface RepackingOrderView {
  actualWeightKg?: number
  rawAxId?: number
  entryId?: string
  production: string
  itemNumber: string
  text: string
  quantity: number
  status: string
  remainStatus: string
  pool: string
  workCenter: string
  productionBatch: string
  machineType?: MachineType
  scheduleDate?: string
  dailyMetrics?: {
    loadingHours: number
    workingHours: number
    whePercent: number
  }
  extendedDailyMetrics?: RepackingOrderView['dailyMetrics']
  moduleId: string
  itemName: string
  employeeId: string
  employeeIds?: string[]
  employeeName: string
  cycleTimeSec: number
  manPower: number
  actualEmployeeCount: number
  workHoursPerPerson: number
  beratPerKemasan: number
  aktualQtyKemasan?: number
  lossKemasan?: number
  missingMasters: string[]
  metrics?: CalculatedMetrics
}

export interface WorkCenterWHE {
  workCenter: string
  orderCount: number
  loadingHours: number
  activityLoadingHours?: number
  workingHours: number
  whePercent: number
  planningKemasanKg: number
  aktualBeratKg: number
  lossPackingKg: number
  lossOrders?: number
  planningOrders: number
  actualOrders: number
}

export interface DailyPackingMetrics {
  date: string
  loadingHours: number
  activityLoadingHours?: number
  workingHours: number
  whePercent: number
  planningKemasanKg: number
  aktualBeratKg: number
  lossPackingKg: number
  planningOrders: number
  actualOrders: number
}

export interface RepackingDashboardSummary {
  totalOrders: number
  resolvedOrders: number
  unresolvedMasterOrders: number
  totalLoadingHours: number
  totalActivityLoadingHours?: number
  totalWorkingHours: number
  averageWhePercent: number
  totalPlanningKemasanKg: number
  totalAktualBeratKg: number
  totalLossPackingKg: number
  lossOrders?: number
  lossActualWeightKg?: number
  lossPlanningWeightKg?: number
  totalOverPlanningKg?: number
  planningOrders: number
  daily: DailyPackingMetrics[]
  byWorkCenter: WorkCenterWHE[]
}

export interface PackingActivityStandard {
  id: number
  name: string
  workCenter?: string
  durationSec: number
  mp: number
}

export interface PackingActivityLog {
  id: number
  date: string
  workCenter: string
  mode: MachineType
  standardId: number
  name: string
  durationSec: number
  mp: number
  occurrences: number
  employeeNames: string[]
  rawAxId?: number
  production?: string
  loadingHours: number
}

export interface RepackingImportSummary {
  rejectedCycleTimes?: number
  rawAxCount: number
  employeesCount: number
  cycleTimesCount: number
  workCentersCount: number
  skippedOrEmptyCount: number
}

export interface CycleReviewChoices {
  workCenters?: Record<number, string>
  useRows?: number[]
}

export interface RepackingImportPreview {
  activeWorkCenters?: string[]
  sourceRows: number
  candidateRows: number
  outsideScopeRows: number
  invalidRows: number
  readyRows: number
  optionalRows: number
  employees: number
  cycleTimes: number
  rejectedCycleTimes?: {
    row: number
    itemNumber: string
    workCenter: string
    reason: string
    cycleTimeSec: number
    mp: number
    beratPerKemasan: number
  }[]
  packingCenters: number
  ignoredCenters: number
  skippedRows: number
  issues: {
    code: string
    workCenter: string
    itemNumber?: string
    itemName?: string
    count: number
    examples: { production: string; row: number }[]
    suggestions?: {
      legacyName: string
      score: number
      cycleTimeSec: number
      mp: number
      beratPerKemasan: number
    }[]
    otherWorkCenters?: string[]
    otherCenterStandards?: {
      workCenter: string
      legacyName: string
      score: number
      cycleTimeSec: number
      mp: number
      beratPerKemasan: number
    }[]
  }[]
}

export interface CreateRepackingOrderInput {
  actualWeightKg?: number
  confirmWeightVariance?: boolean
  rawAxId: number
  employeeId: string
  employeeIds?: string[]
  workHoursPerPerson?: number
  aktualQtyKemasan?: number
  lossKemasan?: number
}

export interface UpdateRepackingOrderInput {
  actualWeightKg?: number
  confirmWeightVariance?: boolean
  clearAktualQtyKemasan?: boolean
  clearActualWeightKg?: boolean
  clearLossKemasan?: boolean
  employeeId?: string
  employeeIds?: string[]
  cycleTimeSec?: number
  manPower?: number
  actualEmployeeCount?: number
  workHoursPerPerson?: number
  beratPerKemasan?: number
  aktualQtyKemasan?: number
  lossKemasan?: number
}

export function effectiveCycleTime(
  seconds: number,
  standardMP: number,
  crew: number,
): number {
  return crew > 0 ? (seconds * standardMP) / crew : 0
}

export function packingQuantityVariance(
  planned: number,
  actual: number,
): number {
  const difference = planned - actual
  return Math.abs(difference) < 1e-8 ? 0 : difference
}

export function computeRepackingPreview(input: {
  actualWeightKg?: number
  quantity: number
  cycleTimeSec: number
  manPower: number
  actualEmployeeCount?: number
  workHoursPerPerson: number
  beratPerKemasan: number
  aktualQtyKemasan: number
  lossKemasan?: number
}): CalculatedMetrics {
  const hoursPerPerson =
    input.workHoursPerPerson > 0 ? input.workHoursPerPerson : 8
  const headcount = input.actualEmployeeCount ?? input.manPower
  const loadingHours =
    (input.cycleTimeSec * input.manPower * input.quantity) / 3600
  const workingHours = headcount * hoursPerPerson
  const whePercent = workingHours > 0 ? (loadingHours / workingHours) * 100 : 0
  const plannedWeight = input.quantity * input.beratPerKemasan
  const actualWeight =
    input.actualWeightKg ?? input.aktualQtyKemasan * input.beratPerKemasan
  const varianceKg = packingQuantityVariance(plannedWeight, actualWeight)
  return {
    overPlanningKg: Math.max(-varianceKg, 0),
    effectiveCycleTimeSec: effectiveCycleTime(
      input.cycleTimeSec,
      input.manPower,
      headcount,
    ),
    loadingHours,
    workingHours,
    whePercent,
    planningKemasanKg: input.beratPerKemasan * input.quantity,
    aktualBeratKg: actualWeight,
    lossPacking: Math.max(varianceKg, 0),
  }
}
