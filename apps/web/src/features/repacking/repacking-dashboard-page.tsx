import { useQuery } from '@tanstack/react-query'
import {
  AlertTriangle,
  Gauge,
  Layers,
  PackageCheck,
  Upload,
} from 'lucide-react'
import { Link } from 'react-router-dom'
import { ErrorBanner } from '../../components/ui/query-states'
import { fetchRepackingDashboard } from './api'

export function RepackingDashboardPage() {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ['repacking', 'dashboard'],
    queryFn: fetchRepackingDashboard,
  })

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight text-slate-900">
            Repacking Efficiency Dashboard
          </h1>
          <p className="mt-1 text-xs text-slate-500">
            Working Hours Efficiency (WHE %), Loading Hours, dan perbandingan
            Planning vs Aktual Kemasan (Kg).
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Link
            to="/repacking/orders"
            className="rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 transition hover:bg-slate-50"
          >
            Repacking Orders
          </Link>
          <Link
            to="/repacking/import"
            className="inline-flex items-center gap-1.5 rounded-lg bg-slate-900 px-3 py-1.5 text-xs font-medium text-white transition hover:bg-slate-800"
          >
            <Upload className="h-3.5 w-3.5" />
            Import File
          </Link>
        </div>
      </div>

      {error && (
        <ErrorBanner
          message={
            error instanceof Error
              ? error.message
              : 'Gagal memuat dashboard repacking.'
          }
          onRetry={() => void refetch()}
        />
      )}

      {data && data.unresolvedMasterOrders > 0 && (
        <div
          role="alert"
          className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-xs text-amber-900"
        >
          <div className="flex items-center gap-2.5">
            <AlertTriangle className="h-4 w-4 shrink-0 text-amber-600" />
            <span>
              Ada <strong>{data.unresolvedMasterOrders}</strong> order `raw_ax`
              yang master datanya belum lengkap (tanpa fallback). Lengkapi di
              Master Data agar masuk kalkulasi WHE.
            </span>
          </div>
          <div className="flex items-center gap-2">
            <Link
              to="/repacking/cycle-times"
              className="rounded-md border border-amber-300 bg-white px-2.5 py-1 font-medium text-amber-900 hover:bg-amber-100"
            >
              Edit Master Cycle Time
            </Link>
            <Link
              to="/repacking/work-centers"
              className="rounded-md border border-amber-300 bg-white px-2.5 py-1 font-medium text-amber-900 hover:bg-amber-100"
            >
              Edit Work Center
            </Link>
          </div>
        </div>
      )}

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div className="rounded-xl border border-slate-200 bg-white p-5">
          <div className="flex items-center justify-between text-xs font-medium text-slate-500">
            <span>Working Hours Efficiency (WHE)</span>
            <Gauge className="h-4 w-4 text-slate-400" />
          </div>
          <p className="mt-2 text-2xl font-semibold tabular-nums text-slate-900">
            {isLoading
              ? '...'
              : `${data?.averageWhePercent.toFixed(2) ?? '0.00'}%`}
          </p>
          <div className="mt-3 h-1.5 w-full overflow-hidden rounded-full bg-slate-100">
            <div
              className="h-full rounded-full bg-emerald-600 transition-all duration-300"
              style={{
                width: `${Math.min(100, data?.averageWhePercent ?? 0)}%`,
              }}
            />
          </div>
        </div>

        <div className="rounded-xl border border-slate-200 bg-white p-5">
          <div className="flex items-center justify-between text-xs font-medium text-slate-500">
            <span>Loading vs Working Hours</span>
            <Layers className="h-4 w-4 text-slate-400" />
          </div>
          <p className="mt-2 text-2xl font-semibold tabular-nums text-slate-900">
            {isLoading
              ? '...'
              : `${data?.totalLoadingHours.toFixed(2) ?? '0.00'} h`}
          </p>
          <p className="mt-1 text-xs text-slate-500 tabular-nums">
            dari {data?.totalWorkingHours.toFixed(2) ?? '0.00'} working hours
          </p>
        </div>

        <div className="rounded-xl border border-slate-200 bg-white p-5">
          <div className="flex items-center justify-between text-xs font-medium text-slate-500">
            <span>Planning vs Aktual Berat</span>
            <PackageCheck className="h-4 w-4 text-slate-400" />
          </div>
          <p className="mt-2 text-2xl font-semibold tabular-nums text-slate-900">
            {isLoading
              ? '...'
              : `${data?.totalAktualBeratKg.toFixed(1) ?? '0.0'} kg`}
          </p>
          <p className="mt-1 text-xs text-slate-500 tabular-nums">
            Planning: {data?.totalPlanningKemasanKg.toFixed(1) ?? '0.0'} kg
          </p>
        </div>

        <div className="rounded-xl border border-slate-200 bg-white p-5">
          <div className="flex items-center justify-between text-xs font-medium text-slate-500">
            <span>Orders Resolved</span>
          </div>
          <p className="mt-2 text-2xl font-semibold tabular-nums text-slate-900">
            {isLoading
              ? '...'
              : `${data?.resolvedOrders ?? 0} / ${data?.totalOrders ?? 0}`}
          </p>
          <p className="mt-1 text-xs text-slate-500">
            {data?.unresolvedMasterOrders ?? 0} menunggu master data / input
          </p>
        </div>
      </div>

      <div className="rounded-xl border border-slate-200 bg-white">
        <div className="border-b border-slate-200 px-5 py-3.5">
          <h2 className="text-sm font-semibold text-slate-900">
            Efficiency per Work Center
          </h2>
        </div>
        <div className="overflow-x-auto">
          <table className="w-full text-left text-xs">
            <thead className="border-b border-slate-200 bg-slate-50 text-[11px] uppercase tracking-wider text-slate-500">
              <tr>
                <th className="px-4 py-2.5">Work Center</th>
                <th className="px-4 py-2.5 text-right">Orders</th>
                <th className="px-4 py-2.5 text-right">Loading (h)</th>
                <th className="px-4 py-2.5 text-right">Working (h)</th>
                <th className="px-4 py-2.5 text-right">WHE (%)</th>
                <th className="px-4 py-2.5 text-right">Planning (Kg)</th>
                <th className="px-4 py-2.5 text-right">Aktual (Kg)</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {data?.byWorkCenter && data.byWorkCenter.length > 0 ? (
                data.byWorkCenter.map((wc) => (
                  <tr key={wc.workCenter} className="hover:bg-slate-50/70">
                    <td className="px-4 py-2.5 font-medium text-slate-900">
                      {wc.workCenter}
                    </td>
                    <td className="px-4 py-2.5 text-right tabular-nums">
                      {wc.orderCount}
                    </td>
                    <td className="px-4 py-2.5 text-right tabular-nums">
                      {wc.loadingHours.toFixed(2)}
                    </td>
                    <td className="px-4 py-2.5 text-right tabular-nums">
                      {wc.workingHours.toFixed(2)}
                    </td>
                    <td className="px-4 py-2.5 text-right font-semibold tabular-nums text-emerald-700">
                      {wc.whePercent.toFixed(2)}%
                    </td>
                    <td className="px-4 py-2.5 text-right tabular-nums">
                      {wc.planningKemasanKg.toFixed(1)}
                    </td>
                    <td className="px-4 py-2.5 text-right tabular-nums">
                      {wc.aktualBeratKg.toFixed(1)}
                    </td>
                  </tr>
                ))
              ) : (
                <tr>
                  <td
                    colSpan={7}
                    className="px-4 py-8 text-center text-slate-500"
                  >
                    Belum ada data repacking yang terhitung. Import file
                    `.xlsx`/`.xlsm` atau lengkapi input aktual di Repacking
                    Orders.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}
