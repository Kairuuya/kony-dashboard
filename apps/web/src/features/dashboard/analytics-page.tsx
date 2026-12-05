import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import {
  EmptyState,
  ErrorBanner,
  TableSkeleton,
} from '../../components/ui/query-states'
import {
  fetchBatchDistribution,
  fetchDashboardSummary,
  fetchProductionTrend,
  fetchTopItems,
  fetchWorkCenterModuleMatrix,
} from '../production/api'
import type { TrendGranularity } from '../production/types'
import { useProductionFilters } from '../production/use-production-filters'
import { DashboardFilters } from './components/dashboard-filters'
import { EChartsBox } from './components/echarts-box'
import { SnapshotSwitcher } from './components/snapshot-switcher'

export function AnalyticsPage() {
  const { filters, updateFilters, clearFilters } = useProductionFilters()
  const [granularity, setGranularity] = useState<TrendGranularity>('month')

  const summaryQuery = useQuery({
    queryKey: ['dashboard', 'summary', filters],
    queryFn: () => fetchDashboardSummary(filters),
    placeholderData: keepPreviousData,
  })

  const trendQuery = useQuery({
    queryKey: ['analytics', 'trend', filters, granularity],
    queryFn: () => fetchProductionTrend(filters, granularity),
    placeholderData: keepPreviousData,
  })

  const topItemsQuery = useQuery({
    queryKey: ['analytics', 'top-items', filters],
    queryFn: () => fetchTopItems(filters, 20),
    placeholderData: keepPreviousData,
  })

  const batchesQuery = useQuery({
    queryKey: ['analytics', 'batches', filters],
    queryFn: () => fetchBatchDistribution(filters),
    placeholderData: keepPreviousData,
  })

  const matrixQuery = useQuery({
    queryKey: ['analytics', 'wc-module-matrix', filters],
    queryFn: () => fetchWorkCenterModuleMatrix(filters, 12),
    placeholderData: keepPreviousData,
  })

  const topItems = topItemsQuery.data?.data ?? []
  const batches = batchesQuery.data?.data ?? []
  const matrix = matrixQuery.data
  const wcIndex = new Map(
    (matrix?.workCenters ?? []).map((wc, idx) => [wc, idx]),
  )
  const modIndex = new Map(
    (matrix?.modules ?? []).map((mod, idx) => [mod, idx]),
  )
  const heatmapData = (matrix?.cells ?? []).flatMap((cell) => {
    const x = modIndex.get(cell.moduleId)
    const y = wcIndex.get(cell.workCenter)
    if (x === undefined || y === undefined) return []
    return [[x, y, cell.orderCount, Number(cell.quantitySum)]]
  })
  const maxMatrixOrders = (matrix?.cells ?? []).reduce(
    (max, cell) => (cell.orderCount > max ? cell.orderCount : max),
    1,
  )

  return (
    <div className="space-y-5">
      <div>
        <h1 className="text-xl font-semibold tracking-tight text-slate-900">
          Production Analytics
        </h1>
        <p className="mt-1 text-xs text-slate-500">
          Top items and production batch breakdown from the selected snapshot.
        </p>
      </div>

      <SnapshotSwitcher
        snapshotId={filters.snapshotId}
        compareWith={filters.compareWith}
        summary={summaryQuery.data}
        onChangeSnapshot={(snapshotId) => updateFilters({ snapshotId })}
        onChangeCompareWith={(compareWith) => updateFilters({ compareWith })}
      />

      <DashboardFilters
        filters={filters}
        maxScheduleDate={summaryQuery.data?.maxScheduleDate ?? null}
        onChange={updateFilters}
        onReset={clearFilters}
      />

      {(summaryQuery.isError ||
        topItemsQuery.isError ||
        batchesQuery.isError) && (
        <ErrorBanner
          message="Unable to load analytics data."
          onRetry={() => {
            void summaryQuery.refetch()
            void topItemsQuery.refetch()
            void batchesQuery.refetch()
          }}
        />
      )}

      <div className="grid grid-cols-1 gap-5 lg:grid-cols-3">
        <section className="rounded-xl border border-slate-200/90 bg-white p-5 shadow-[0_1px_2px_rgba(15,23,42,0.04)] lg:col-span-2">
          <h2 className="text-sm font-semibold text-slate-900">
            Top 20 Products / Items by Quantity
          </h2>
          <p className="mb-3 text-[11px] text-slate-500">
            Quantity (unit not supplied)
          </p>
          <div className="overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead className="border-b border-slate-200 text-slate-500">
                <tr>
                  <th className="py-2 pr-4 font-medium">Item number</th>
                  <th className="py-2 pr-4 font-medium">Item name</th>
                  <th className="py-2 pr-4 text-right font-medium">Orders</th>
                  <th className="py-2 text-right font-medium">Quantity</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {topItemsQuery.isLoading && (
                  <TableSkeleton rows={6} colSpan={4} />
                )}
                {!topItemsQuery.isLoading &&
                  !topItemsQuery.isError &&
                  topItems.length === 0 && (
                    <tr>
                      <td
                        colSpan={4}
                        className="py-8 text-center text-slate-500"
                      >
                        No item breakdown available for the active filters.
                      </td>
                    </tr>
                  )}
                {topItems.map((item) => (
                  <tr key={item.itemNumber} className="hover:bg-slate-50/70">
                    <td className="py-2 pr-4 font-mono text-slate-900">
                      {item.itemNumber}
                    </td>
                    <td className="py-2 pr-4 text-slate-700">
                      {item.itemName}
                    </td>
                    <td className="py-2 pr-4 text-right tabular-nums">
                      {item.orderCount.toLocaleString()}
                    </td>
                    <td className="py-2 text-right tabular-nums font-medium">
                      {Number(item.quantitySum).toLocaleString()}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>

        <section className="rounded-xl border border-slate-200/90 bg-white p-5 shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
          <h2 className="text-sm font-semibold text-slate-900">
            Records by Production Batch
          </h2>
          <p className="mb-3 text-[11px] text-slate-500">
            Batch codes stored as text
          </p>
          {batchesQuery.isLoading ? (
            <div className="space-y-2 animate-pulse">
              {Array.from({ length: 5 }, (_, i) => `b-sk-${i}`).map((k) => (
                <div key={k} className="h-9 rounded-lg bg-slate-100" />
              ))}
            </div>
          ) : batches.length === 0 ? (
            <EmptyState
              title="No batches found"
              description="Adjust filters or import a snapshot to view batch distribution."
              action={{ label: 'Clear filters', onClick: clearFilters }}
            />
          ) : (
            <div className="space-y-2">
              {batches.map((b) => (
                <div
                  key={b.label}
                  className="flex items-center justify-between rounded-lg border border-slate-100 bg-slate-50 px-3 py-2 text-xs"
                >
                  <span className="font-mono font-medium text-slate-900">
                    Batch {b.label}
                  </span>
                  <span className="tabular-nums text-slate-600">
                    {b.orderCount.toLocaleString()} orders ·{' '}
                    {Number(b.quantitySum).toLocaleString()}
                  </span>
                </div>
              ))}
            </div>
          )}
        </section>
      </div>

      <section className="rounded-xl border border-slate-200/90 bg-white p-5 shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
        <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2 className="text-sm font-semibold text-slate-900">
              Orders Trend by Schedule Date (Ended vs Open)
            </h2>
            <p className="text-[11px] text-slate-500">
              Calculated from active Excel data · Left axis: Ended orders ·
              Right axis: Open orders
            </p>
          </div>
          <div className="inline-flex rounded-lg border border-slate-200 bg-slate-100/70 p-0.5 text-xs">
            {(['day', 'week', 'month'] as const).map((g) => (
              <button
                key={g}
                type="button"
                onClick={() => setGranularity(g)}
                className={[
                  'rounded-md px-2.5 py-1 font-medium capitalize transition',
                  granularity === g
                    ? 'bg-[#0F172A] text-white shadow-xs'
                    : 'text-slate-600 hover:text-slate-900',
                ].join(' ')}
              >
                {g}
              </button>
            ))}
          </div>
        </div>
        {trendQuery.isLoading ? (
          <div className="h-[300px] w-full animate-pulse rounded-lg bg-slate-100/80" />
        ) : trendQuery.isError ? (
          <ErrorBanner
            message="Failed to load orders trend."
            onRetry={() => void trendQuery.refetch()}
          />
        ) : !trendQuery.data || trendQuery.data.data.length === 0 ? (
          <EmptyState
            title="No trend data"
            description="Adjust filters or import a snapshot to view order completion trend."
            action={{ label: 'Clear filters', onClick: clearFilters }}
          />
        ) : (
          <EChartsBox
            height={300}
            option={{
              tooltip: { trigger: 'axis' },
              legend: { bottom: 0, textStyle: { fontSize: 11 } },
              grid: {
                left: 12,
                right: 16,
                top: 24,
                bottom: 36,
                containLabel: true,
              },
              xAxis: {
                type: 'category',
                data: trendQuery.data.data.map((d) => d.period),
              },
              yAxis: [
                {
                  type: 'value',
                  name: 'Ended',
                  minInterval: 1,
                },
                {
                  type: 'value',
                  name: 'Open',
                  minInterval: 1,
                  splitLine: { show: false },
                },
              ],
              series: [
                {
                  name: 'Ended Orders',
                  type: 'bar',
                  yAxisIndex: 0,
                  data: trendQuery.data.data.map((d) => d.endedCount),
                  itemStyle: {
                    color: '#10b981',
                    borderRadius: [4, 4, 0, 0],
                  },
                },
                {
                  name: 'Open Orders',
                  type: 'line',
                  yAxisIndex: 1,
                  smooth: 0.2,
                  symbolSize: 7,
                  data: trendQuery.data.data.map((d) => d.openCount),
                  itemStyle: { color: '#f59e0b' },
                  lineStyle: { width: 2.5, color: '#f59e0b' },
                },
              ],
            }}
          />
        )}
      </section>

      <section className="rounded-xl border border-slate-200/90 bg-white p-5 shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
        <h2 className="text-sm font-semibold text-slate-900">
          Work Center × ModuleID Matrix
        </h2>
        <p className="mb-3 text-[11px] text-slate-500">
          Order count concentration across Top 12 Work Centers and ModuleIDs
        </p>
        {matrixQuery.isLoading ? (
          <div className="h-[340px] w-full animate-pulse rounded-lg bg-slate-100/80" />
        ) : matrixQuery.isError ? (
          <ErrorBanner
            message="Failed to load Work Center × ModuleID matrix."
            onRetry={() => void matrixQuery.refetch()}
          />
        ) : !matrix || matrix.cells.length === 0 ? (
          <EmptyState
            title="No matrix data"
            description="Adjust filters or import a snapshot to view work-center module concentration."
            action={{ label: 'Clear filters', onClick: clearFilters }}
          />
        ) : (
          <EChartsBox
            height={360}
            option={{
              tooltip: {
                position: 'top',
                formatter: (params: {
                  data?: [number, number, number, number]
                }) => {
                  const d = params.data
                  if (!d) return ''
                  const mod = matrix.modules[d[0]] ?? ''
                  const wc = matrix.workCenters[d[1]] ?? ''
                  return `<strong>${wc}</strong> × ${mod}<br/>${d[2].toLocaleString()} orders · ${d[3].toLocaleString()} qty`
                },
              },
              grid: {
                left: 12,
                right: 16,
                top: 12,
                bottom: 54,
                containLabel: true,
              },
              xAxis: {
                type: 'category',
                data: matrix.modules,
                splitArea: { show: true },
                axisLabel: { fontSize: 11, rotate: 20 },
              },
              yAxis: {
                type: 'category',
                inverse: true,
                data: matrix.workCenters,
                splitArea: { show: true },
                axisLabel: { fontSize: 11 },
              },
              visualMap: {
                min: 0,
                max: maxMatrixOrders,
                calculable: true,
                orient: 'horizontal',
                left: 'center',
                bottom: 0,
                inRange: {
                  color: ['#f1f5f9', '#7dd3fc', '#0284c7', '#0f172a'],
                },
              },
              series: [
                {
                  name: 'Orders',
                  type: 'heatmap',
                  data: heatmapData,
                  label: {
                    show: true,
                    fontSize: 10,
                    formatter: (params: {
                      data?: [number, number, number, number]
                    }) =>
                      params.data && params.data[2] > 0
                        ? params.data[2].toLocaleString()
                        : '',
                  },
                },
              ],
            }}
          />
        )}
      </section>
    </div>
  )
}
