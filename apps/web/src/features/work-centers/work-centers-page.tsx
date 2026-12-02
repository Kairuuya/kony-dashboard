import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { ErrorBanner, TableSkeleton } from '../../components/ui/query-states'
import { fetchWorkCenters } from '../production/api'
import { useProductionFilters } from '../production/use-production-filters'

export function WorkCentersPage() {
  const { filters } = useProductionFilters()
  const query = useQuery({
    queryKey: ['work-centers', filters],
    queryFn: () => fetchWorkCenters(filters),
  })

  const items = query.data?.data ?? []
  const casefoldGroups = new Map<string, string[]>()
  for (const wc of items) {
    const list = casefoldGroups.get(wc.casefoldKey) ?? []
    list.push(wc.workCenterKey)
    casefoldGroups.set(wc.casefoldKey, list)
  }
  const collisions = Array.from(casefoldGroups.entries()).filter(
    ([, keys]) => keys.length > 1,
  )

  return (
    <div className="space-y-5">
      <div>
        <h1 className="text-lg font-semibold text-slate-900">Work Centers</h1>
        <p className="mt-1 text-xs text-slate-500">
          Case-preserving work-center groupings from the active snapshot. Quantity (unit not supplied).
        </p>
      </div>

      {collisions.length > 0 && (
        <div className="rounded-lg border border-amber-300 bg-amber-50 p-4 text-xs text-amber-900">
          <p className="font-semibold">
            Data-quality notice: {collisions.length} case-only work-center pair(s)
            detected
          </p>
          <p className="mt-1">
            Labels are kept separate until canonical aliases are configured in{' '}
            <Link to="/admin/settings" className="underline">
              Admin Settings
            </Link>
            :{' '}
            {collisions
              .map(([, keys]) => keys.join(' / '))
              .join(', ')}
          </p>
        </div>
      )}

      {query.isError && (
        <ErrorBanner
          message="Failed to load work centers."
          onRetry={() => void query.refetch()}
        />
      )}

      <div className="overflow-x-auto rounded-xl border border-slate-200/90 bg-white shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
        <table className="w-full text-left text-xs">
          <thead className="border-b border-slate-200 bg-slate-50/90 text-slate-500">
            <tr>
              <th className="px-4 py-3 font-semibold">Work Center Key</th>
              <th className="px-4 py-3 font-semibold">Raw Labels</th>
              <th className="px-4 py-3 text-right font-semibold">Orders</th>
              <th className="px-4 py-3 text-right font-semibold">Quantity</th>
              <th className="px-4 py-3 text-right font-semibold">Filter</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {query.isLoading && <TableSkeleton rows={5} colSpan={5} />}
            {!query.isLoading && !query.isError && items.length === 0 && (
              <tr>
                <td
                  colSpan={5}
                  className="px-4 py-10 text-center text-slate-500"
                >
                  No work centers found for the active snapshot.
                </td>
              </tr>
            )}
            {items.map((wc) => (
              <tr key={wc.workCenterKey} className="hover:bg-slate-50">
                <td className="px-4 py-2.5 font-medium text-slate-900">
                  {wc.workCenterKey}
                </td>
                <td className="px-4 py-2.5 text-slate-600">
                  {wc.rawVariants.join(', ')}
                </td>
                <td className="px-4 py-2.5 text-right tabular-nums">
                  {wc.orderCount.toLocaleString()}
                </td>
                <td className="px-4 py-2.5 text-right tabular-nums">
                  {Number(wc.quantitySum).toLocaleString()}
                </td>
                <td className="px-4 py-2.5 text-right">
                  <Link
                    to={`/orders?workCenter=${encodeURIComponent(wc.workCenterKey)}`}
                    className="underline"
                  >
                    View Orders
                  </Link>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  )
}
