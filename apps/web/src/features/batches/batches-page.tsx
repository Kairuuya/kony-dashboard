import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { EmptyState, ErrorBanner } from '../../components/ui/query-states'
import { fetchBatches } from '../production/api'
import { useProductionFilters } from '../production/use-production-filters'

export function BatchesPage() {
  const { filters } = useProductionFilters()
  const query = useQuery({
    queryKey: ['batches', filters],
    queryFn: () => fetchBatches(filters),
  })

  const batches = query.data?.data ?? []

  return (
    <div className="space-y-5">
      <div>
        <h1 className="text-xl font-semibold tracking-tight text-slate-900">
          Batch Tracking
        </h1>
        <p className="mt-0.5 text-xs text-slate-500">
          Production Batch groupings from the active snapshot. Quantity (unit
          not supplied).
        </p>
      </div>

      {query.isError && (
        <ErrorBanner
          message="Failed to load batch summaries."
          onRetry={() => void query.refetch()}
        />
      )}

      {query.isLoading && (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {['b-1', 'b-2', 'b-3', 'b-4'].map((k) => (
            <div
              key={k}
              className="h-32 animate-pulse rounded-xl border border-slate-200/90 bg-white p-4"
            />
          ))}
        </div>
      )}

      {!query.isLoading && !query.isError && batches.length === 0 && (
        <EmptyState
          title="No production batches found"
          description="Upload and apply a workbook snapshot or clear active filters."
        />
      )}

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {batches.map((b) => (
          <div
            key={b.productionBatch}
            className="rounded-xl border border-slate-200/90 bg-white p-4.5 shadow-[0_1px_2px_rgba(15,23,42,0.04)]"
          >
            <p className="text-xs font-medium text-slate-500">
              Production Batch
            </p>
            <p className="mt-1 font-mono text-2xl font-semibold text-slate-900">
              {b.productionBatch}
            </p>
            <p className="mt-2 text-xs tabular-nums text-slate-600">
              {b.orderCount.toLocaleString()} orders ·{' '}
              {Number(b.quantitySum).toLocaleString()} qty
            </p>
            <Link
              to={`/orders?batch=${encodeURIComponent(b.productionBatch)}`}
              className="mt-3 inline-block text-xs font-medium text-blue-600 hover:text-blue-800 hover:underline"
            >
              Inspect orders
            </Link>
          </div>
        ))}
      </div>
    </div>
  )
}
