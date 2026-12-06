import type {
  CreateRepackingOrderInput,
  Employee,
  MasterCycleTime,
  PackingActivityLog,
  PackingActivityStandard,
  RepackingDashboardSummary,
  RepackingImportSummary,
  CycleReviewChoices,
  RepackingImportPreview,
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

export async function deleteRepackingRecord(input: {
  type:
    | 'orders'
    | 'source-orders'
    | 'masters/employees'
    | 'masters/work-centers'
    | 'masters/cycle-times'
    | 'activities'
    | 'activities/standards'
  id: string | number
}): Promise<void> {
  const res = await fetch(
    '/api/v1/repacking/' + input.type + '/' + encodeURIComponent(input.id),
    {
      method: 'DELETE',
      credentials: 'same-origin',
    },
  )
  if (!res.ok) await handleJson(res)
}

export async function fetchPackingActivities(): Promise<PackingActivityLog[]> {
  const res = await fetch('/api/v1/repacking/activities', {
    credentials: 'same-origin',
  })
  return (await handleJson<{ items: PackingActivityLog[] }>(res)).items
}

export async function fetchPackingActivityStandards(): Promise<
  PackingActivityStandard[]
> {
  const res = await fetch('/api/v1/repacking/activities/standards', {
    credentials: 'same-origin',
  })
  return (await handleJson<{ items: PackingActivityStandard[] }>(res)).items
}

export async function savePackingActivity(
  input: Pick<
    PackingActivityLog,
    | 'id'
    | 'date'
    | 'workCenter'
    | 'mode'
    | 'standardId'
    | 'occurrences'
    | 'employeeNames'
    | 'rawAxId'
  >,
): Promise<PackingActivityLog> {
  const res = await fetch('/api/v1/repacking/activities', {
    method: 'POST',
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
  return handleJson<PackingActivityLog>(res)
}

export async function savePackingActivityStandard(
  input: PackingActivityStandard,
): Promise<PackingActivityStandard> {
  const res = await fetch('/api/v1/repacking/activities/standards', {
    method: 'POST',
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
  return handleJson<PackingActivityStandard>(res)
}

export async function fetchRepackingDashboard(
  includeOptional = false,
  range?: { from: string; to: string },
  workCenter?: string,
): Promise<RepackingDashboardSummary> {
  const params = new URLSearchParams()
  if (includeOptional) params.set('includeOptional', 'true')
  if (range?.from) params.set('from', range.from)
  if (range?.to) params.set('to', range.to)
  if (workCenter) params.set('workCenter', workCenter)
  const query = params.toString()
  const path = '/api/v1/repacking/dashboard' + (query ? '?' + query : '')
  const res = await fetch(path, {
    credentials: 'same-origin',
  })
  return handleJson<RepackingDashboardSummary>(res)
}

export async function fetchRepackingOrders(): Promise<RepackingOrderView[]> {
  const res = await fetch('/api/v1/repacking/orders', {
    credentials: 'same-origin',
  })
  const data = await handleJson<{
    items: (Omit<RepackingOrderView, 'missingMasters'> & {
      missingMasters?: string[] | null
    })[]
  }>(res)
  return data.items.map((item) => ({
    ...item,
    missingMasters: item.missingMasters ?? [],
  }))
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

type WorkbookInput = { file: File; cycleReviewChoices?: CycleReviewChoices }

function workbookForm(input: WorkbookInput): FormData {
  const form = new FormData()
  form.append('file', input.file)
  if (input.cycleReviewChoices) {
    form.append('cycleReviewChoices', JSON.stringify(input.cycleReviewChoices))
  }
  return form
}

export async function importRepackingWorkbook(
  input: WorkbookInput,
): Promise<RepackingImportSummary> {
  const formData = workbookForm(input)
  const res = await fetch('/api/v1/repacking/import', {
    method: 'POST',
    credentials: 'same-origin',
    body: formData,
  })
  return handleJson<RepackingImportSummary>(res)
}

export async function previewRepackingWorkbook(
  input: WorkbookInput,
): Promise<RepackingImportPreview> {
  const formData = workbookForm(input)
  const res = await fetch('/api/v1/repacking/import/preview', {
    method: 'POST',
    credentials: 'same-origin',
    body: formData,
  })
  return handleJson<RepackingImportPreview>(res)
}

export async function confirmRepackingImportAlias(
  input: WorkbookInput & {
    itemNumber: string
    workCenter: string
    legacyName: string
    sourceWorkCenter?: string
  },
): Promise<RepackingImportPreview> {
  const formData = workbookForm(input)
  formData.append('itemNumber', input.itemNumber)
  formData.append('workCenter', input.workCenter)
  formData.append('legacyName', input.legacyName)
  if (input.sourceWorkCenter) {
    formData.append('sourceWorkCenter', input.sourceWorkCenter)
  }
  const res = await fetch('/api/v1/repacking/import/preview/alias', {
    method: 'POST',
    credentials: 'same-origin',
    body: formData,
  })
  return handleJson<RepackingImportPreview>(res)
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
