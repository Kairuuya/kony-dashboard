import { useMutation, useQuery } from '@tanstack/react-query'
import type { FormEvent } from 'react'
import {
  fetchWorkCentersMaster,
  upsertCycleTimeMaster,
  upsertWorkCenterMaster,
} from './api'
import type { RepackingOrderView } from './types'

const fieldClass =
  'mt-1 block w-full rounded-md border border-slate-200 px-3 py-1.5 text-sm'
const saveClass =
  'rounded-md bg-slate-900 px-3 py-1.5 text-xs font-medium text-white disabled:opacity-50'

export function RepackingOrderMasterPanel({
  order,
  refresh,
  openActual,
}: {
  order: RepackingOrderView
  refresh: () => Promise<void>
  openActual: () => void
}) {
  const missingCenter = order.missingMasters.includes('MISSING_WORK_CENTER')
  const missingCycleTime = order.missingMasters.includes(
    'MISSING_MASTER_CYCLETIME',
  )
  const centers = useQuery({
    queryKey: ['repacking', 'masters', 'work-centers'],
    queryFn: fetchWorkCentersMaster,
    enabled: missingCenter,
  })
  const key = (name: string) => name.toUpperCase().replace(/[-\s]+/g, '')
  const existingCenter =
    centers.data?.find((center) => center.workCenter === order.workCenter) ??
    centers.data?.find(
      (center) => key(center.workCenter) === key(order.workCenter),
    )
  const workCenter = useMutation({
    mutationFn: upsertWorkCenterMaster,
    onSuccess: refresh,
  })
  const cycleTime = useMutation({
    mutationFn: upsertCycleTimeMaster,
    onSuccess: refresh,
  })
  const error = workCenter.error ?? cycleTime.error ?? centers.error

  function saveWorkCenter(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    workCenter.mutate({
      workCenter: existingCenter?.workCenter ?? order.workCenter.trim(),
      machineType: 'packing',
      pairingWorkCenter: '',
      status: 'active',
    })
  }

  function saveCycleTime(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const fields = new FormData(event.currentTarget)
    cycleTime.mutate({
      itemNumber: order.itemNumber,
      workCenter: order.workCenter.trim(),
      cycleTimeSec: Number(fields.get('ct')),
      mp: Number(fields.get('mp')),
      beratPerKemasan: Number(fields.get('weight')),
    })
  }

  return (
    <div className="space-y-4">
      {error && (
        <p role="alert" className="text-sm text-red-700">
          {error.message}
        </p>
      )}
      {missingCenter && (
        <form
          onSubmit={saveWorkCenter}
          className="space-y-3 rounded-lg border border-slate-200 p-4"
        >
          <h3 className="text-sm font-semibold">
            Work Center · {order.workCenter}
          </h3>
          <p className="text-xs text-slate-600">
            Tambahkan atau aktifkan Work Center Packing ini di master.
          </p>
          <button
            type="submit"
            className={saveClass}
            disabled={
              centers.isPending ||
              centers.isError ||
              existingCenter?.machineType === 'proses' ||
              workCenter.isPending ||
              !order.workCenter.trim()
            }
          >
            Simpan Work Center
          </button>
        </form>
      )}
      {missingCycleTime && (
        <form
          onSubmit={saveCycleTime}
          className="space-y-3 rounded-lg border border-slate-200 p-4"
        >
          <h3 className="text-sm font-semibold">
            CT Standard · {order.itemNumber}
          </h3>
          <p className="text-xs text-slate-600">
            Item Packing: {order.itemName} · {order.workCenter}
          </p>
          <div className="grid gap-3 sm:grid-cols-3">
            {[
              ['ct', 'CT Standard (s)'],
              ['mp', 'MP minimum'],
              ['weight', 'Berat/Kms (Kg)'],
            ].map(([name, label]) => (
              <label key={name} className="text-xs font-medium">
                {label}
                <input
                  name={name}
                  type="number"
                  step="any"
                  min="0.000001"
                  required
                  className={fieldClass}
                />
              </label>
            ))}
          </div>
          <button
            type="submit"
            className={saveClass}
            disabled={
              cycleTime.isPending ||
              !order.itemNumber ||
              !order.workCenter.trim()
            }
          >
            Simpan CT Standard
          </button>
        </form>
      )}
      {!missingCenter && !missingCycleTime && (
        <div className="space-y-3">
          <p className="text-sm text-slate-700">
            Master Work Center dan CT Standard sudah tersedia.
          </p>
          <button type="button" className={saveClass} onClick={openActual}>
            Buka input aktual
          </button>
        </div>
      )}
    </div>
  )
}
