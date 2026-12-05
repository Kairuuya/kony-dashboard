import { useQuery } from '@tanstack/react-query'
import { Link, useParams } from 'react-router-dom'
import { ErrorBanner, PageSkeleton } from '../../components/ui/query-states'
import {
  fetchProductionOrder,
  fetchProductionOrderHistory,
} from '../production/api'

export function OrderDetailPage() {
  const { productionCode = '' } = useParams<{ productionCode: string }>()

  const orderQuery = useQuery({
    queryKey: ['orders', 'detail', productionCode],
    queryFn: () => fetchProductionOrder(productionCode),
    enabled: Boolean(productionCode),
  })

  const historyQuery = useQuery({
    queryKey: ['orders', 'history', productionCode],
    queryFn: () => fetchProductionOrderHistory(productionCode, 1, 25),
    enabled: Boolean(productionCode),
  })

  if (orderQuery.isLoading) {
    return <PageSkeleton rows={6} />
  }

  if (orderQuery.isError || !orderQuery.data) {
    return (
      <div className="space-y-4">
        <Link to="/orders" className="text-xs text-slate-500 underline">
          ← Back to Production Orders
        </Link>
        <ErrorBanner
          message="Production order not found or unable to load."
          onRetry={() => {
            void orderQuery.refetch()
          }}
        />
      </div>
    )
  }

  const o = orderQuery.data
  const fields: Array<[string, string]> = [
    ['Production', o.productionCode],
    ['Item number', o.itemNumber],
    ['Item name', o.itemName],
    ['Text', o.textDescription],
    ['Quantity (unit not supplied)', Number(o.quantity).toLocaleString()],
    ['Status', o.status],
    ['Remain status', o.remainStatus ?? '—'],
    ['Pool', o.pool],
    ['Work center (raw)', o.workCenterRaw],
    ['Work center (effective)', o.effectiveWorkCenter],
    ['Production Batch', o.productionBatch],
    ['Schedule date', o.scheduleDate],
    ['ModuleID', o.moduleId ?? '—'],
    [
      'Present in latest snapshot',
      o.presentInLatestSnapshot ? 'Yes' : 'No (marked missing)',
    ],
  ]

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <Link to="/orders" className="text-xs text-slate-500 underline">
            ← Back to Production Orders
          </Link>
          <h1 className="mt-1 font-mono text-lg font-semibold text-slate-900">
            Order {o.productionCode}
          </h1>
        </div>
        <Link
          to={`/imports/${o.lastSeenImportBatchId}`}
          className="rounded-md border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-800 hover:bg-slate-50"
        >
          Last Seen Import Batch
        </Link>
      </div>

      <div className="grid grid-cols-1 gap-3 rounded-lg border border-slate-200 bg-white p-5 sm:grid-cols-2 lg:grid-cols-3">
        {fields.map(([label, val]) => (
          <div key={label} className="border-b border-slate-100 pb-2">
            <p className="text-[11px] font-medium text-slate-500">{label}</p>
            <p className="mt-0.5 text-sm font-medium text-slate-900">{val}</p>
          </div>
        ))}
      </div>

      <section className="rounded-lg border border-slate-200 bg-white p-5">
        <h2 className="text-sm font-semibold text-slate-900">
          Order Change History
        </h2>
        <p className="mt-0.5 text-xs text-slate-500">
          Append-only record of snapshot insertions, updates, and
          missing-from-export transitions.
        </p>
        <div className="mt-3 space-y-2">
          {historyQuery.data?.data.length === 0 && (
            <p className="text-xs text-slate-500">No history entries yet.</p>
          )}
          {historyQuery.data?.data.map((entry) => (
            <div
              key={entry.id}
              className="rounded-md border border-slate-200 bg-slate-50 p-3 text-xs"
            >
              <div className="flex flex-wrap items-center justify-between gap-2">
                <span className="rounded bg-slate-200 px-2 py-0.5 font-medium text-slate-900">
                  {entry.action}
                </span>
                <span className="text-slate-500">
                  {new Date(entry.recordedAt).toLocaleString()} · Batch{' '}
                  <Link
                    to={`/imports/${entry.importBatchId}`}
                    className="font-mono underline"
                  >
                    {entry.importBatchId.slice(0, 8)}
                  </Link>
                </span>
              </div>
            </div>
          ))}
        </div>
      </section>
    </div>
  )
}
