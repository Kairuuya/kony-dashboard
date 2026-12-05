import type {
  CreateRepackingOrderInput,
  Employee,
  MasterCycleTime,
  RepackingDashboardSummary,
  RepackingImportSummary,
  RepackingOrderView,
  UpdateRepackingOrderInput,
  WorkCenterMaster,
} from './types'

async function handleJson<T>(res: Response): Promise<T> {
  if (!res.ok) {
    let message = `Request failed (${res.status})`
    try {
      const errBody = (await res.json()) as {
        error?: { message?: string }
      }
      if (errBody.error?.message) {
        message = errBody.error.message
      }
    } catch {
      // ignore non-json
    }
    throw new Error(message)
  }
  return (await res.json()) as T
}

export async function fetchRepackingDashboard(): Promise<RepackingDashboardSummary> {
  const res = await fetch('/api/v1/repacking/dashboard', {
    credentials: 'same-origin',
  })
  return handleJson<RepackingDashboardSummary>(res)
}

export async function fetchRepackingOrders(): Promise<RepackingOrderView[]> {
  const res = await fetch('/api/v1/repacking/orders', {
    credentials: 'same-origin',
  })
  const data = await handleJson<{ items: RepackingOrderView[] }>(res)
  return data.items
}

export async function createRepackingOrder(
  payload: CreateRepackingOrderInput,
): Promise<unknown> {
  const res = await fetch('/api/v1/repacking/orders', {
    method: 'POST',
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
  return handleJson<unknown>(res)
}

export async function updateRepackingOrder(
  id: string,
  payload: UpdateRepackingOrderInput,
): Promise<unknown> {
  const res = await fetch(
    `/api/v1/repacking/orders/${encodeURIComponent(id)}`,
    {
      method: 'PATCH',
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    },
  )
  return handleJson<unknown>(res)
}

export async function importRepackingWorkbook(
  file: File,
): Promise<RepackingImportSummary> {
  const formData = new FormData()
  formData.append('file', file)
  const res = await fetch('/api/v1/repacking/import', {
    method: 'POST',
    credentials: 'same-origin',
    body: formData,
  })
  return handleJson<RepackingImportSummary>(res)
}

export async function fetchEmployees(): Promise<Employee[]> {
  const res = await fetch('/api/v1/repacking/masters/employees', {
    credentials: 'same-origin',
  })
  const data = await handleJson<{ items: Employee[] }>(res)
  return data.items
}

export async function upsertEmployee(payload: {
  id: string
  name: string
  position: string
  status: 'active' | 'non'
}): Promise<Employee> {
  const res = await fetch('/api/v1/repacking/masters/employees', {
    method: 'POST',
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
  return handleJson<Employee>(res)
}

export async function fetchWorkCentersMaster(): Promise<WorkCenterMaster[]> {
  const res = await fetch('/api/v1/repacking/masters/work-centers', {
    credentials: 'same-origin',
  })
  const data = await handleJson<{ items: WorkCenterMaster[] }>(res)
  return data.items
}

export async function upsertWorkCenterMaster(payload: {
  workCenter: string
  machineType: 'proses' | 'packing'
  pairingWorkCenter: string
  status: 'active' | 'non'
}): Promise<WorkCenterMaster> {
  const res = await fetch('/api/v1/repacking/masters/work-centers', {
    method: 'POST',
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
  return handleJson<WorkCenterMaster>(res)
}

export async function fetchCycleTimesMaster(): Promise<MasterCycleTime[]> {
  const res = await fetch('/api/v1/repacking/masters/cycle-times', {
    credentials: 'same-origin',
  })
  const data = await handleJson<{ items: MasterCycleTime[] }>(res)
  return data.items
}

export async function upsertCycleTimeMaster(payload: {
  itemNumber: string
  workCenter: string
  cycleTimeSec: number
  mp: number
  beratPerKemasan: number
}): Promise<MasterCycleTime> {
  const res = await fetch('/api/v1/repacking/masters/cycle-times', {
    method: 'POST',
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  })
  return handleJson<MasterCycleTime>(res)
}
