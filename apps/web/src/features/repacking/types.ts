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
  id: number
  itemNumber: string
  workCenter: string
  cycleTimeSec: number
  mp: number
  beratPerKemasan: number
  updatedAt: string
}

export interface CalculatedMetrics {
  loadingHours: number
  workingHours: number
  whePercent: number
  planningKemasanKg: number
  aktualBeratKg: number
  lossPacking: number
}

export interface RepackingOrderView {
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
  scheduleDate?: string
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
  lossKemasan: number
  missingMasters: string[]
  metrics?: CalculatedMetrics
}

export interface WorkCenterWHE {
  workCenter: string
  orderCount: number
  loadingHours: number
  workingHours: number
  whePercent: number
  planningKemasanKg: number
  aktualBeratKg: number
}

export interface RepackingDashboardSummary {
  totalOrders: number
  resolvedOrders: number
  unresolvedMasterOrders: number
  totalLoadingHours: number
  totalWorkingHours: number
  averageWhePercent: number
  totalPlanningKemasanKg: number
  totalAktualBeratKg: number
  byWorkCenter: WorkCenterWHE[]
}

export interface RepackingImportSummary {
  rawAxCount: number
  employeesCount: number
  cycleTimesCount: number
  workCentersCount: number
  skippedOrEmptyCount: number
}

export interface CreateRepackingOrderInput {
  rawAxId?: number
  production: string
  itemNumber: string
  itemName: string
  workCenter: string
  quantity: number
  employeeId: string
  employeeIds?: string[]
  cycleTimeSec?: number
  manPower: number
  actualEmployeeCount?: number
  workHoursPerPerson?: number
  beratPerKemasan?: number
  aktualQtyKemasan: number
  lossKemasan?: number
}

export interface UpdateRepackingOrderInput {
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

export function computeRepackingPreview(input: {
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
  const headcount =
    input.actualEmployeeCount && input.actualEmployeeCount > 0
      ? input.actualEmployeeCount
      : input.manPower
  const loadingHours =
    (input.cycleTimeSec * input.manPower * input.quantity) / 3600
  const workingHours = headcount * hoursPerPerson
  const whePercent = workingHours > 0 ? (loadingHours / workingHours) * 100 : 0
  return {
    loadingHours,
    workingHours,
    whePercent,
    planningKemasanKg: input.beratPerKemasan * input.quantity,
    aktualBeratKg: input.beratPerKemasan * input.aktualQtyKemasan,
    lossPacking: input.aktualQtyKemasan * (input.lossKemasan ?? 0),
  }
}
