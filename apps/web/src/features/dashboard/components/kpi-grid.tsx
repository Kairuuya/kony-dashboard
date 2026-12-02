import {
  Activity,
  Boxes,
  ClipboardList,
  Factory,
  Package,
} from 'lucide-react'
import { InfoTooltip } from '../../../components/ui/info-tooltip'
import type { CategoryValue, DashboardSummary } from '../../production/types'

interface KpiGridProps {
  summary: DashboardSummary
  statusDistribution?: CategoryValue[]
  activeStatus?: string
  onSelectOpenOrders?: () => void
  onSelectStatus?: (status: string) => void
}

const ACTIVE_STATUS_META = [
  {
    key: 'Created',
    shortLabel: 'Created',
    barClass: 'bg-amber-500',
    dotClass: 'bg-amber-500',
  },
  {
    key: 'Estimated',
    shortLabel: 'Est.',
    barClass: 'bg-sky-600',
    dotClass: 'bg-sky-600',
  },
  {
    key: 'Reported as finished',
    shortLabel: 'RAF',
    barClass: 'bg-indigo-500',
    dotClass: 'bg-indigo-500',
  },
] as const

export function KpiGrid({
  summary,
  statusDistribution = [],
  activeStatus = '',
  onSelectOpenOrders,
  onSelectStatus,
}: KpiGridProps) {
  const formattedQty = Number(summary.quantitySum).toLocaleString(undefined, {
    maximumFractionDigits: 3,
  })
  const statusCountMap = new Map(
    statusDistribution.map((s) => [s.label, s.orderCount]),
  )
  const activeBreakdown = ACTIVE_STATUS_META.map((item) => ({
    ...item,
    count: statusCountMap.get(item.key) ?? 0,
  }))
  const activeTotal = activeBreakdown.reduce((acc, s) => acc + s.count, 0)

  return (
    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-5">
      <div className="rounded-xl border border-slate-200/90 bg-white p-4.5 shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
        <div className="flex items-center justify-between">
          <p className="text-xs font-medium text-slate-500">
            Production Orders
          </p>
          <span className="rounded-lg bg-slate-100 p-1.5 text-slate-600">
            <ClipboardList className="h-3.5 w-3.5" />
          </span>
        </div>
        <p className="mt-2.5 text-2xl font-semibold tracking-tight tabular-nums text-slate-900">
          {summary.productionOrderCount.toLocaleString()}
        </p>
        <p className="mt-1 text-[11px] text-slate-400">
          Snapshot order records
        </p>
      </div>

      <div className="rounded-xl border border-amber-300/80 bg-amber-50/70 p-4.5 shadow-[0_1px_2px_rgba(217,119,6,0.06)] transition hover:border-amber-400">
        <button
          type="button"
          onClick={onSelectOpenOrders}
          className="group w-full cursor-pointer text-left"
        >
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-1.5">
              <p className="text-xs font-semibold text-amber-900">
                Open / Active Orders
              </p>
              <InfoTooltip
                label="About Open / Active Orders"
                text="Orders whose AX status is not 'Ended' or that still have Remain status set to 'Material consumption'. Click the count to filter active orders, or click a status below."
              />
            </div>
            <span className="rounded-lg bg-amber-100 p-1.5 text-amber-700 transition group-hover:bg-amber-200/70">
              <Activity className="h-3.5 w-3.5" />
            </span>
          </div>
          <div className="mt-2 flex items-baseline justify-between gap-2">
            <p className="text-2xl font-semibold tracking-tight tabular-nums text-amber-950">
              {summary.openOrderCount.toLocaleString()}
            </p>
            <span className="text-[11px] font-medium text-amber-900 opacity-75 transition group-hover:translate-x-0.5 group-hover:opacity-100">
              Filter →
            </span>
          </div>
        </button>

        <div
          className="mt-2.5 flex h-1.5 w-full overflow-hidden rounded-full bg-amber-200/60"
          role="group"
          aria-label="Open order status breakdown"
        >
          {activeBreakdown.map((item) => {
            const pct = activeTotal > 0 ? (item.count / activeTotal) * 100 : 0
            if (pct <= 0) return null
            return (
              <button
                key={item.key}
                type="button"
                title={`${item.key}: ${item.count.toLocaleString()} (${pct.toFixed(1)}%)`}
                onClick={() => onSelectStatus?.(item.key)}
                style={{ width: `${pct}%` }}
                className={[
                  item.barClass,
                  'h-full cursor-pointer transition-opacity hover:opacity-80',
                ].join(' ')}
              />
            )
          })}
        </div>

        <div className="mt-2 flex flex-wrap items-center gap-x-2.5 gap-y-1 text-[10px]">
          {activeBreakdown.map((item) => {
            const isSelected = activeStatus === item.key
            return (
              <button
                key={item.key}
                type="button"
                onClick={() => onSelectStatus?.(item.key)}
                title={`Filter status: ${item.key}`}
                className={[
                  'inline-flex cursor-pointer items-center gap-1 rounded px-1 py-0.5 tabular-nums transition',
                  isSelected
                    ? 'bg-amber-900 text-white'
                    : 'text-amber-900/90 hover:bg-amber-200/60',
                ].join(' ')}
              >
                <span
                  className={[
                    'h-1.5 w-1.5 rounded-full',
                    isSelected ? 'bg-white' : item.dotClass,
                  ].join(' ')}
                />
                <span>{item.shortLabel}:</span>
                <span className="font-semibold">
                  {item.count.toLocaleString()}
                </span>
              </button>
            )
          })}
        </div>
      </div>

      <div className="rounded-xl border border-slate-200/90 bg-white p-4.5 shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
        <div className="flex items-center justify-between">
          <p className="text-xs font-medium text-slate-500">Total Quantity</p>
          <span className="rounded-lg bg-blue-50 p-1.5 text-blue-600">
            <Boxes className="h-3.5 w-3.5" />
          </span>
        </div>
        <p className="mt-2.5 text-2xl font-semibold tracking-tight tabular-nums text-slate-900">
          {formattedQty}
        </p>
        <p className="mt-1 text-[11px] text-slate-400">
          Quantity (unit not supplied)
        </p>
      </div>

      <div className="rounded-xl border border-slate-200/90 bg-white p-4.5 shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
        <div className="flex items-center justify-between">
          <p className="text-xs font-medium text-slate-500">Distinct Items</p>
          <span className="rounded-lg bg-indigo-50 p-1.5 text-indigo-600">
            <Package className="h-3.5 w-3.5" />
          </span>
        </div>
        <p className="mt-2.5 text-2xl font-semibold tracking-tight tabular-nums text-slate-900">
          {summary.distinctItemCount.toLocaleString()}
        </p>
        <p className="mt-1 text-[11px] text-slate-400">
          Unique item numbers
        </p>
      </div>

      <div className="rounded-xl border border-slate-200/90 bg-white p-4.5 shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-1.5">
            <p className="text-xs font-medium text-slate-500">
              Work Centers in Dataset
            </p>
            <InfoTooltip
              label="About Work Centers in Dataset"
              text="Distinct Work Center keys in this snapshot. Case-only variants (e.g. Kony-41 vs KONY-41) are kept separate unless merged in Admin Settings."
            />
          </div>
          <span className="rounded-lg bg-teal-50 p-1.5 text-teal-600">
            <Factory className="h-3.5 w-3.5" />
          </span>
        </div>
        <p className="mt-2.5 text-2xl font-semibold tracking-tight tabular-nums text-slate-900">
          {summary.workCenterCount.toLocaleString()}
        </p>
        {summary.casefoldVariantGroups > 0 ? (
          <p className="mt-1 text-[11px] font-medium text-amber-700">
            {summary.casefoldVariantGroups} case-only variant pair(s)
          </p>
        ) : (
          <p className="mt-1 text-[11px] text-slate-400">
            Active work centers
          </p>
        )}
      </div>
    </div>
  )
}
