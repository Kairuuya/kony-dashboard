import type { SnapshotComparison } from '../../production/types'

interface SnapshotComparePanelProps {
  comparison: SnapshotComparison
}

function deltaToneClass(delta: number): string {
  if (delta > 0) {
    return 'text-emerald-700'
  }
  if (delta < 0) {
    return 'text-rose-700'
  }
  return 'text-slate-500'
}

export function SnapshotComparePanel({
  comparison,
}: SnapshotComparePanelProps) {
  const { baseSummary, targetSummary, baseStatus, targetStatus } = comparison

  const orderDelta =
    targetSummary.productionOrderCount - baseSummary.productionOrderCount
  const openDelta = targetSummary.openOrderCount - baseSummary.openOrderCount
  const qtyDelta =
    Number(targetSummary.quantitySum) - Number(baseSummary.quantitySum)

  const targetStatusMap = new Map(
    targetStatus.map((item) => [item.label, item.orderCount]),
  )
  const baseStatusMap = new Map(
    baseStatus.map((item) => [item.label, item.orderCount]),
  )
  const allStatuses = Array.from(
    new Set([...baseStatusMap.keys(), ...targetStatusMap.keys()]),
  ).sort()

  return (
    <div className="rounded-xl border border-slate-200/90 bg-white p-5 shadow-[0_1px_2px_rgba(15,23,42,0.04)] space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 pb-3">
        <div>
          <h2 className="text-sm font-semibold text-slate-900">
            Snapshot Comparison
          </h2>
          <p className="text-xs text-slate-600">
            Base:{' '}
            <span className="font-medium text-slate-900">
              {baseSummary.activeSnapshotFilename ?? 'Base'}
            </span>{' '}
            vs Target:{' '}
            <span className="font-medium text-slate-900">
              {targetSummary.activeSnapshotFilename ?? 'Target'}
            </span>
          </p>
        </div>
      </div>

      <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-3.5">
          <p className="text-[11px] font-medium text-slate-500">
            Orders Delta
          </p>
          <p
            className={`mt-1 text-lg font-semibold tabular-nums ${deltaToneClass(orderDelta)}`}
          >
            {orderDelta > 0 ? `+${orderDelta}` : orderDelta}
          </p>
        </div>
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-3.5">
          <p className="text-[11px] font-medium text-slate-500">
            Open / Active Orders Delta
          </p>
          <p
            className={`mt-1 text-lg font-semibold tabular-nums ${deltaToneClass(openDelta)}`}
          >
            {openDelta > 0 ? `+${openDelta}` : openDelta}
          </p>
        </div>
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-3.5">
          <p className="text-[11px] font-medium text-slate-500">
            Quantity Delta (unit not supplied)
          </p>
          <p
            className={`mt-1 text-lg font-semibold tabular-nums ${deltaToneClass(qtyDelta)}`}
          >
            {qtyDelta > 0
              ? `+${qtyDelta.toLocaleString()}`
              : qtyDelta.toLocaleString()}
          </p>
        </div>
      </div>

      <div className="overflow-x-auto">
        <table className="w-full text-left text-xs">
          <thead className="border-b border-slate-200 text-slate-500">
            <tr>
              <th className="py-2 pr-4 font-semibold">Status</th>
              <th className="py-2 pr-4 text-right font-semibold">Base</th>
              <th className="py-2 pr-4 text-right font-semibold">Target</th>
              <th className="py-2 text-right font-semibold">Delta</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {allStatuses.map((status) => {
              const baseVal = baseStatusMap.get(status) ?? 0
              const targetVal = targetStatusMap.get(status) ?? 0
              const delta = targetVal - baseVal
              return (
                <tr key={status} className="hover:bg-slate-50/70">
                  <td className="py-2 pr-4 font-medium text-slate-900">
                    {status}
                  </td>
                  <td className="py-2 pr-4 text-right tabular-nums text-slate-700">
                    {baseVal.toLocaleString()}
                  </td>
                  <td className="py-2 pr-4 text-right tabular-nums text-slate-700">
                    {targetVal.toLocaleString()}
                  </td>
                  <td
                    className={`py-2 text-right tabular-nums font-semibold ${deltaToneClass(delta)}`}
                  >
                    {delta > 0 ? `+${delta}` : delta}
                  </td>
                </tr>
              )
            })}
          </tbody>
        </table>
      </div>
    </div>
  )
}
