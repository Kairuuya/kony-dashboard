import { useState, type ReactNode } from 'react'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { EmptyState, ErrorBanner } from '../../components/ui/query-states'
import {
  fetchBatchDistribution,
  fetchDashboardSummary,
  fetchModuleDistribution,
  fetchModuleTrend,
  fetchOpenBacklogByWorkCenter,
  fetchProductionTrend,
  fetchSnapshotComparison,
  fetchStatusDistribution,
  fetchWorkCenterDistribution,
} from '../production/api'
import type { TrendGranularity } from '../production/types'
import { useProductionFilters } from '../production/use-production-filters'
import { DashboardFilters } from './components/dashboard-filters'
import { EChartsBox } from './components/echarts-box'
import { KpiGrid } from './components/kpi-grid'
import { SnapshotComparePanel } from './components/snapshot-compare-panel'
import { SnapshotSwitcher } from './components/snapshot-switcher'

function ChartFrame({
  isLoading,
  isError,
  isEmpty,
  emptyText,
  onRetry,
  children,
}: {
  isLoading: boolean
  isError: boolean
  isEmpty: boolean
  emptyText: string
  onRetry: () => void
  children: ReactNode
}) {
  if (isLoading) {
    return (
      <div className="h-[280px] w-full animate-pulse rounded-lg bg-slate-100/80" />
    )
  }
  if (isError) {
    return (
      <div className="flex h-[280px] items-center justify-center">
        <ErrorBanner message="Failed to load chart data." onRetry={onRetry} />
      </div>
    )
  }
  if (isEmpty) {
    return (
      <p className="flex h-[280px] items-center justify-center text-xs text-slate-500">
        {emptyText}
      </p>
    )
  }
  return <>{children}</>
}

function formatCompactQty(value: number): string {
  if (Math.abs(value) >= 1_000_000) {
    return `${(value / 1_000_000).toFixed(2).replace(/\.00$/, '')}M`
  }
  if (Math.abs(value) >= 1_000) {
    return `${(value / 1_000).toFixed(1).replace(/\.0$/, '')}K`
  }
  return value.toLocaleString(undefined, { maximumFractionDigits: 1 })
}

function computeMovingAverage(values: number[], windowSize = 3): number[] {
  return values.map((_, idx) => {
    const start = Math.max(0, idx - windowSize + 1)
    const slice = values.slice(start, idx + 1)
    const sum = slice.reduce((acc, v) => acc + v, 0)
    return Math.round(sum / slice.length)
  })
}

export function DashboardPage() {
  const { filters, updateFilters, clearFilters } = useProductionFilters()
  const [granularity, setGranularity] = useState<TrendGranularity>('month')
  const [moduleGranularity, setModuleGranularity] =
    useState<TrendGranularity>('month')
  const [moduleScale, setModuleScale] = useState<'linear' | 'log'>('linear')
  const [chartMetric, setChartMetric] = useState<'quantity' | 'orders'>(
    'quantity',
  )

  const summaryQuery = useQuery({
    queryKey: ['dashboard', 'summary', filters],
    queryFn: () => fetchDashboardSummary(filters),
    placeholderData: keepPreviousData,
  })

  const trendQuery = useQuery({
    queryKey: ['dashboard', 'trend', filters, granularity],
    queryFn: () => fetchProductionTrend(filters, granularity),
    placeholderData: keepPreviousData,
  })

  const statusQuery = useQuery({
    queryKey: ['dashboard', 'status', filters],
    queryFn: () => fetchStatusDistribution(filters),
    placeholderData: keepPreviousData,
  })

  const wcQuery = useQuery({
    queryKey: ['dashboard', 'wc', filters],
    queryFn: () => fetchWorkCenterDistribution(filters, 12),
    placeholderData: keepPreviousData,
  })

  const moduleQuery = useQuery({
    queryKey: ['dashboard', 'module', filters],
    queryFn: () => fetchModuleDistribution(filters),
    placeholderData: keepPreviousData,
  })

  const backlogWcQuery = useQuery({
    queryKey: ['dashboard', 'open-backlog-wc', filters],
    queryFn: () => fetchOpenBacklogByWorkCenter(filters, 12),
    placeholderData: keepPreviousData,
  })

  const moduleTrendQuery = useQuery({
    queryKey: ['dashboard', 'module-trend', filters, moduleGranularity],
    queryFn: () => fetchModuleTrend(filters, moduleGranularity),
    placeholderData: keepPreviousData,
  })

  const batchesQuery = useQuery({
    queryKey: ['dashboard', 'batches', filters],
    queryFn: () => fetchBatchDistribution(filters),
    placeholderData: keepPreviousData,
  })

  const baseCompareId =
    filters.snapshotId || summaryQuery.data?.latestImportBatchId || ''
  const compareQuery = useQuery({
    queryKey: [
      'dashboard',
      'compare',
      baseCompareId,
      filters.compareWith,
      filters,
    ],
    queryFn: () =>
      fetchSnapshotComparison(baseCompareId, filters.compareWith, filters),
    enabled: Boolean(baseCompareId && filters.compareWith),
  })

  const summary = summaryQuery.data

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div>
          <h1 className="text-xl font-semibold tracking-tight text-slate-900">
            Production Dashboard
          </h1>
          <p className="mt-0.5 text-xs text-slate-500">
            Source-faithful overview from imported AX full-export snapshots
            (schedule-date records, not live machine telemetry).
          </p>
        </div>
      </div>

      <SnapshotSwitcher
        snapshotId={filters.snapshotId}
        compareWith={filters.compareWith}
        summary={summary}
        onChangeSnapshot={(snapshotId) => updateFilters({ snapshotId })}
        onChangeCompareWith={(compareWith) => updateFilters({ compareWith })}
      />

      <DashboardFilters
        filters={filters}
        maxScheduleDate={summary?.maxScheduleDate ?? null}
        onChange={updateFilters}
        onReset={clearFilters}
      />

      {summaryQuery.isLoading && (
        <div
          aria-label="Loading dashboard summary"
          className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-5"
        >
          {['kpi-1', 'kpi-2', 'kpi-3', 'kpi-4', 'kpi-5'].map((k) => (
            <div
              key={k}
              className="h-28 animate-pulse rounded-xl border border-slate-200/90 bg-white p-4.5"
            >
              <div className="h-3 w-24 rounded bg-slate-200" />
              <div className="mt-4 h-7 w-20 rounded bg-slate-200" />
              <div className="mt-3 h-2.5 w-28 rounded bg-slate-100" />
            </div>
          ))}
        </div>
      )}

      {summaryQuery.isError && (
        <ErrorBanner
          message="Failed to load dashboard metrics."
          onRetry={() => void summaryQuery.refetch()}
        />
      )}

      {summary && (
        <>
          <KpiGrid
            summary={summary}
            statusDistribution={statusQuery.data?.data}
            activeStatus={filters.status}
            onSelectOpenOrders={() =>
              updateFilters({ activeOnly: !filters.activeOnly })
            }
            onSelectStatus={(status) =>
              updateFilters({
                status: filters.status === status ? '' : status,
              })
            }
          />

          {summary.productionOrderCount === 0 && (
            <EmptyState
              title="No production orders match the selected snapshot and filters."
              description="Try clearing active filters or switching to another snapshot."
              action={{ label: 'Clear filters', onClick: clearFilters }}
            />
          )}
        </>
      )}

      {compareQuery.data && (
        <SnapshotComparePanel comparison={compareQuery.data} />
      )}

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-3">
        <section className="rounded-xl border border-slate-200/90 bg-white p-4 shadow-[0_1px_2px_rgba(15,23,42,0.04)] lg:col-span-2">
          <div className="mb-2.5 flex items-center justify-between gap-2">
            <h2 className="text-xs font-semibold text-slate-800">
              All AX Statuses (Orders &amp; Quantity)
            </h2>
            <span className="text-[11px] text-slate-400">
              Click any status to filter
            </span>
          </div>
          <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
            {(statusQuery.data?.data ?? []).map((st) => {
              const totalOrders = (statusQuery.data?.data ?? []).reduce(
                (acc, item) => acc + item.orderCount,
                0,
              )
              const pct =
                totalOrders > 0 ? (st.orderCount / totalOrders) * 100 : 0
              const isSelected = filters.status === st.label
              const dotColor =
                st.label === 'Ended'
                  ? 'bg-emerald-500'
                  : st.label === 'Estimated'
                    ? 'bg-sky-600'
                    : st.label === 'Created'
                      ? 'bg-amber-500'
                      : 'bg-indigo-500'
              return (
                <button
                  key={st.label}
                  type="button"
                  onClick={() =>
                    updateFilters({
                      status: isSelected ? '' : st.label,
                    })
                  }
                  className={[
                    'cursor-pointer rounded-lg border px-3 py-2 text-left transition',
                    isSelected
                      ? 'border-slate-900 bg-slate-900 text-white'
                      : 'border-slate-200/80 bg-slate-50/70 hover:border-slate-300 hover:bg-slate-100/70',
                  ].join(' ')}
                >
                  <div className="flex items-center gap-1.5 text-[11px] font-medium">
                    <span
                      className={[
                        'h-2 w-2 shrink-0 rounded-full',
                        isSelected ? 'bg-white' : dotColor,
                      ].join(' ')}
                    />
                    <span className="truncate">{st.label}</span>
                  </div>
                  <div className="mt-1 flex items-baseline justify-between gap-1 tabular-nums">
                    <span className="text-sm font-semibold">
                      {st.orderCount.toLocaleString()}
                    </span>
                    <span
                      className={[
                        'text-[10px]',
                        isSelected ? 'text-slate-300' : 'text-slate-500',
                      ].join(' ')}
                    >
                      {pct > 0 && pct < 0.1 ? '<0.1%' : `${pct.toFixed(1)}%`}
                    </span>
                  </div>
                  <p
                    className={[
                      'mt-0.5 text-[10px] tabular-nums',
                      isSelected ? 'text-slate-300' : 'text-slate-500',
                    ].join(' ')}
                  >
                    {formatCompactQty(Number(st.quantitySum))} qty
                  </p>
                </button>
              )
            })}
          </div>
        </section>

        <section className="rounded-xl border border-slate-200/90 bg-white p-4 shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
          <div className="mb-2.5 flex items-center justify-between gap-2">
            <h2 className="text-xs font-semibold text-slate-800">
              Production Batches
            </h2>
            <span className="text-[11px] text-slate-400">
              Click batch to filter
            </span>
          </div>
          <div className="grid grid-cols-2 gap-2">
            {(batchesQuery.data?.data ?? []).map((b) => {
              const isSelected = filters.batch === b.label
              return (
                <button
                  key={b.label}
                  type="button"
                  onClick={() =>
                    updateFilters({
                      batch: isSelected ? '' : b.label,
                    })
                  }
                  className={[
                    'cursor-pointer rounded-lg border px-2.5 py-2 text-left transition',
                    isSelected
                      ? 'border-slate-900 bg-slate-900 text-white'
                      : 'border-slate-200/80 bg-slate-50/70 hover:border-slate-300 hover:bg-slate-100/70',
                  ].join(' ')}
                >
                  <div className="flex items-center justify-between text-[11px] font-medium">
                    <span className="font-mono">Batch {b.label}</span>
                    <span className="tabular-nums font-semibold">
                      {b.orderCount.toLocaleString()}
                    </span>
                  </div>
                  <p
                    className={[
                      'mt-0.5 text-[10px] tabular-nums',
                      isSelected ? 'text-slate-300' : 'text-slate-500',
                    ].join(' ')}
                  >
                    {formatCompactQty(Number(b.quantitySum))} qty
                  </p>
                </button>
              )
            })}
          </div>
        </section>
      </div>

      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="text-xs font-medium text-slate-600">
          Distribution &amp; Trend Charts
        </p>
        <div className="inline-flex items-center gap-2">
          <span className="text-[11px] text-slate-500">Chart metric:</span>
          <div className="inline-flex rounded-lg border border-slate-200 bg-white p-0.5 text-xs shadow-xs">
            {(
              [
                { key: 'quantity', label: 'Quantity' },
                { key: 'orders', label: 'Order Count' },
              ] as const
            ).map((m) => (
              <button
                key={m.key}
                type="button"
                onClick={() => setChartMetric(m.key)}
                className={[
                  'cursor-pointer rounded-md px-2.5 py-1 font-medium transition',
                  chartMetric === m.key
                    ? 'bg-[#0F172A] text-white shadow-xs'
                    : 'text-slate-600 hover:text-slate-900',
                ].join(' ')}
              >
                {m.label}
              </button>
            ))}
          </div>
        </div>
      </div>

      <div className="grid grid-cols-1 gap-5 lg:grid-cols-2">
        <section className="rounded-xl border border-slate-200/90 bg-white p-5 shadow-[0_1px_2px_rgba(15,23,42,0.04)] lg:col-span-2">
          <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
            <div>
              <h2 className="text-sm font-semibold text-slate-900">
                {chartMetric === 'quantity' ? 'Quantity' : 'Orders'} by Schedule
                Date
              </h2>
              <p className="text-[11px] text-slate-500">
                Area trend with 3-period Moving Average (MA-3 dashed) ·{' '}
                {chartMetric === 'quantity'
                  ? 'Quantity (unit not supplied)'
                  : 'Production order count'}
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

          <ChartFrame
            isLoading={trendQuery.isLoading}
            isError={trendQuery.isError}
            isEmpty={!trendQuery.data || trendQuery.data.data.length === 0}
            emptyText="No schedule-date records for active filters."
            onRetry={() => void trendQuery.refetch()}
          >
            {(() => {
              const pts = trendQuery.data?.data ?? []
              const metricValues = pts.map((d) =>
                chartMetric === 'quantity'
                  ? Number(d.quantitySum)
                  : d.orderCount,
              )
              const maValues = computeMovingAverage(metricValues, 3)
              const metricLabel =
                chartMetric === 'quantity' ? 'Quantity' : 'Orders'
              return (
                <EChartsBox
                  option={{
                    tooltip: { trigger: 'axis' },
                    legend: { bottom: 0, textStyle: { fontSize: 11 } },
                    grid: {
                      left: 12,
                      right: 16,
                      top: 20,
                      bottom: 34,
                      containLabel: true,
                    },
                    xAxis: {
                      type: 'category',
                      boundaryGap: false,
                      axisLine: { lineStyle: { color: '#e2e8f0' } },
                      axisLabel: { color: '#64748b', fontSize: 11 },
                      data: pts.map((d) => d.period),
                    },
                    yAxis: {
                      type: 'value',
                      name: metricLabel,
                      nameTextStyle: { color: '#64748b', fontSize: 11 },
                      axisLabel: {
                        color: '#64748b',
                        fontSize: 11,
                        formatter: (v: number) => formatCompactQty(v),
                      },
                      splitLine: { lineStyle: { color: '#f1f5f9' } },
                    },
                    series: [
                      {
                        name: metricLabel,
                        type: 'line',
                        smooth: 0.2,
                        showSymbol: false,
                        symbolSize: 6,
                        lineStyle: { width: 2.25, color: '#0f766e' },
                        itemStyle: { color: '#0f766e' },
                        areaStyle: {
                          color: {
                            type: 'linear',
                            x: 0,
                            y: 0,
                            x2: 0,
                            y2: 1,
                            colorStops: [
                              { offset: 0, color: 'rgba(15, 118, 110, 0.22)' },
                              { offset: 1, color: 'rgba(15, 118, 110, 0.01)' },
                            ],
                          },
                        },
                        data: metricValues,
                      },
                      {
                        name: 'MA-3',
                        type: 'line',
                        smooth: 0.3,
                        showSymbol: false,
                        lineStyle: {
                          width: 1.75,
                          type: 'dashed',
                          color: '#d97706',
                        },
                        itemStyle: { color: '#d97706' },
                        data: maValues,
                      },
                    ],
                  }}
                />
              )
            })()}
          </ChartFrame>
        </section>

        <section className="rounded-xl border border-slate-200/90 bg-white p-5 shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
          <h2 className="text-sm font-semibold text-slate-900">
            {chartMetric === 'quantity' ? 'Quantity' : 'Orders'} by Work Center
          </h2>
          <p className="mb-3 text-[11px] text-slate-500">
            Top 12 work centers · Cleveland dot plot with Average line · Click
            to filter
          </p>
          <ChartFrame
            isLoading={wcQuery.isLoading}
            isError={wcQuery.isError}
            isEmpty={!wcQuery.data || wcQuery.data.data.length === 0}
            emptyText="No work-center data for active filters."
            onRetry={() => void wcQuery.refetch()}
          >
            {(() => {
              const items = wcQuery.data?.data ?? []
              const values = items.map((w) =>
                chartMetric === 'quantity'
                  ? Number(w.quantitySum)
                  : w.orderCount,
              )
              const avg =
                values.length > 0
                  ? values.reduce((a, b) => a + b, 0) / values.length
                  : 0
              return (
                <EChartsBox
                  onDataClick={(name) =>
                    updateFilters({
                      workCenter: filters.workCenter === name ? '' : name,
                    })
                  }
                  option={{
                    tooltip: {
                      trigger: 'axis',
                      axisPointer: { type: 'shadow' },
                      formatter: (
                        params: Array<{
                          name?: string
                          value?: number
                          dataIndex?: number
                        }>,
                      ) => {
                        const first = params[0]
                        if (!first) return ''
                        const row = items[first.dataIndex ?? 0]
                        if (!row) return ''
                        const val = Number(row.quantitySum)
                        return `<strong>${row.label}</strong><br/>Quantity: ${val.toLocaleString()}<br/>Orders: ${row.orderCount.toLocaleString()}`
                      },
                    },
                    grid: {
                      left: 12,
                      right: 28,
                      top: 22,
                      bottom: 12,
                      containLabel: true,
                    },
                    xAxis: {
                      type: 'value',
                      axisLabel: {
                        color: '#64748b',
                        fontSize: 11,
                        formatter: (v: number) => formatCompactQty(v),
                      },
                      splitLine: { lineStyle: { color: '#f1f5f9' } },
                    },
                    yAxis: {
                      type: 'category',
                      inverse: true,
                      axisLine: { lineStyle: { color: '#e2e8f0' } },
                      axisLabel: { color: '#334155', fontSize: 11 },
                      data: items.map((w) => w.label),
                    },
                    series: [
                      {
                        name: 'Stem',
                        type: 'bar',
                        barWidth: 2,
                        silent: true,
                        itemStyle: { color: '#cbd5e1' },
                        data: values,
                      },
                      {
                        name: chartMetric === 'quantity' ? 'Quantity' : 'Orders',
                        type: 'scatter',
                        symbolSize: 9,
                        itemStyle: { color: '#334155' },
                        data: values,
                        markLine: {
                          symbol: 'none',
                          silent: true,
                          lineStyle: {
                            type: 'dashed',
                            color: '#d97706',
                            width: 1.5,
                          },
                          label: {
                            position: 'end',
                            formatter: `Avg: ${formatCompactQty(avg)}`,
                            color: '#b45309',
                            fontSize: 10,
                            fontWeight: 600,
                          },
                          data: [{ xAxis: avg }],
                        },
                      },
                    ],
                  }}
                />
              )
            })()}
          </ChartFrame>
        </section>

        <section className="rounded-xl border border-slate-200/90 bg-white p-5 shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
          <h2 className="text-sm font-semibold text-slate-900">
            {chartMetric === 'quantity' ? 'Quantity' : 'Orders'} by ModuleID
          </h2>
          <p className="mb-3 text-[11px] text-slate-500">
            Lollipop view with share % · Blank ModuleID grouped as (missing) ·
            Click to filter
          </p>
          <ChartFrame
            isLoading={moduleQuery.isLoading}
            isError={moduleQuery.isError}
            isEmpty={!moduleQuery.data || moduleQuery.data.data.length === 0}
            emptyText="No module records for active filters."
            onRetry={() => void moduleQuery.refetch()}
          >
            {(() => {
              const items = moduleQuery.data?.data ?? []
              const getVal = (m: (typeof items)[number]) =>
                chartMetric === 'quantity'
                  ? Number(m.quantitySum)
                  : m.orderCount
              const totalVal = items.reduce((acc, m) => acc + getVal(m), 0)
              const values = items.map(getVal)
              return (
                <EChartsBox
                  onDataClick={(name) => {
                    const target = name === '(missing)' ? '__MISSING__' : name
                    updateFilters({
                      moduleId: filters.moduleId === target ? '' : target,
                    })
                  }}
                  option={{
                    tooltip: {
                      trigger: 'axis',
                      axisPointer: { type: 'shadow' },
                      formatter: (
                        params: Array<{ dataIndex?: number }>,
                      ) => {
                        const first = params[0]
                        if (!first) return ''
                        const row = items[first.dataIndex ?? 0]
                        if (!row) return ''
                        const val = getVal(row)
                        const pct = totalVal > 0 ? (val / totalVal) * 100 : 0
                        return `<strong>${row.label}</strong><br/>Quantity: ${Number(row.quantitySum).toLocaleString()}<br/>Orders: ${row.orderCount.toLocaleString()}<br/>Share: ${pct.toFixed(2)}%`
                      },
                    },
                    grid: {
                      left: 12,
                      right: 108,
                      top: 10,
                      bottom: 12,
                      containLabel: true,
                    },
                    xAxis: {
                      type: 'value',
                      axisLabel: {
                        color: '#64748b',
                        fontSize: 11,
                        formatter: (v: number) => formatCompactQty(v),
                      },
                      splitLine: { lineStyle: { color: '#f1f5f9' } },
                    },
                    yAxis: {
                      type: 'category',
                      inverse: true,
                      axisLine: { lineStyle: { color: '#e2e8f0' } },
                      axisLabel: { color: '#334155', fontSize: 11 },
                      data: items.map((m) => m.label),
                    },
                    series: [
                      {
                        name: 'Stem',
                        type: 'bar',
                        barWidth: 2,
                        silent: true,
                        data: items.map((m) => ({
                          value: getVal(m),
                          itemStyle: {
                            color: m.isMissing ? '#fcd34d' : '#cbd5e1',
                          },
                        })),
                      },
                      {
                        name: chartMetric === 'quantity' ? 'Quantity' : 'Orders',
                        type: 'scatter',
                        symbolSize: 9,
                        label: {
                          show: true,
                          position: 'right',
                          distance: 8,
                          fontSize: 10,
                          color: '#475569',
                          formatter: (params: { dataIndex?: number }) => {
                            const row = items[params.dataIndex ?? 0]
                            if (!row) return ''
                            const val = getVal(row)
                            const pct =
                              totalVal > 0 ? (val / totalVal) * 100 : 0
                            const pctStr =
                              pct > 0 && pct < 0.1
                                ? '<0.1%'
                                : `${pct.toFixed(1)}%`
                            return `${formatCompactQty(val)} (${pctStr})`
                          },
                        },
                        data: values.map((val, idx) => {
                          const row = items[idx]
                          return {
                            value: val,
                            itemStyle: {
                              color: row?.isMissing ? '#d97706' : '#0f766e',
                            },
                          }
                        }),
                      },
                    ],
                  }}
                />
              )
            })()}
          </ChartFrame>
        </section>

        <section className="rounded-xl border border-slate-200/90 bg-white p-5 shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
          <h2 className="text-sm font-semibold text-slate-900">
            Open Order Backlog by Work Center
          </h2>
          <p className="mb-3 text-[11px] text-slate-500">
            Heatmap of non-Ended orders · Click a cell to filter work center &amp;
            status
          </p>
          <ChartFrame
            isLoading={backlogWcQuery.isLoading}
            isError={backlogWcQuery.isError}
            isEmpty={!backlogWcQuery.data || backlogWcQuery.data.data.length === 0}
            emptyText="No open orders for active filters."
            onRetry={() => void backlogWcQuery.refetch()}
          >
            {(() => {
              const rows = backlogWcQuery.data?.data ?? []
              const statuses = [
                'Created',
                'Estimated',
                'Reported as finished',
              ] as const
              const workCenters = rows.map((r) => r.workCenter)
              const cells = rows.flatMap((r, yIdx) => [
                [0, yIdx, r.createdCount],
                [1, yIdx, r.estimatedCount],
                [2, yIdx, r.reportedCount],
              ])
              const maxCount = rows.reduce(
                (max, r) =>
                  Math.max(
                    max,
                    r.createdCount,
                    r.estimatedCount,
                    r.reportedCount,
                  ),
                1,
              )
              return (
                <EChartsBox
                  onChartClick={(params) => {
                    if (!Array.isArray(params.data)) return
                    const [xIdx, yIdx] = params.data as [number, number, number]
                    const wc = workCenters[yIdx]
                    const st = statuses[xIdx]
                    if (!wc || !st) return
                    const sameSelection =
                      filters.workCenter === wc && filters.status === st
                    updateFilters({
                      workCenter: sameSelection ? '' : wc,
                      status: sameSelection ? '' : st,
                    })
                  }}
                  option={{
                    tooltip: {
                      position: 'top',
                      formatter: (params: {
                        data?: [number, number, number]
                      }) => {
                        const d = params.data
                        if (!d) return ''
                        const st = statuses[d[0]] ?? ''
                        const wc = workCenters[d[1]] ?? ''
                        const row = rows[d[1]]
                        const qty = row
                          ? Number(row.openQuantitySum).toLocaleString()
                          : '0'
                        return `<strong>${wc}</strong> · ${st}<br/>Open Orders: ${d[2].toLocaleString()}<br/>Total WC Open Qty: ${qty}`
                      },
                    },
                    grid: {
                      left: 12,
                      right: 16,
                      top: 10,
                      bottom: 42,
                      containLabel: true,
                    },
                    xAxis: {
                      type: 'category',
                      data: ['Created', 'Estimated', 'RAF'],
                      splitArea: { show: true },
                      axisLine: { lineStyle: { color: '#e2e8f0' } },
                      axisLabel: { color: '#334155', fontSize: 11 },
                    },
                    yAxis: {
                      type: 'category',
                      inverse: true,
                      data: workCenters,
                      splitArea: { show: true },
                      axisLine: { lineStyle: { color: '#e2e8f0' } },
                      axisLabel: { color: '#334155', fontSize: 11 },
                    },
                    visualMap: {
                      min: 0,
                      max: maxCount,
                      calculable: false,
                      orient: 'horizontal',
                      left: 'center',
                      bottom: 0,
                      itemWidth: 12,
                      itemHeight: 80,
                      textStyle: { fontSize: 10, color: '#64748b' },
                      inRange: {
                        color: ['#f8fafc', '#fde68a', '#f59e0b', '#b45309'],
                      },
                    },
                    series: [
                      {
                        name: 'Open Orders',
                        type: 'heatmap',
                        data: cells,
                        label: {
                          show: true,
                          fontSize: 10,
                          color: '#1e293b',
                          formatter: (params: {
                            data?: [number, number, number]
                          }) =>
                            params.data && params.data[2] > 0
                              ? params.data[2].toLocaleString()
                              : '·',
                        },
                      },
                    ],
                  }}
                />
              )
            })()}
          </ChartFrame>
        </section>

        <section className="rounded-xl border border-slate-200/90 bg-white p-5 shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
          <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
            <div>
              <h2 className="text-sm font-semibold text-slate-900">
                Quantity Trend by ModuleID
              </h2>
              <p className="text-[11px] text-slate-500">
                Top 6 ModuleIDs + Others · (missing) isolated as dashed accent
              </p>
            </div>
            <div className="flex flex-wrap items-center gap-1.5">
              <div className="inline-flex rounded-lg border border-slate-200 bg-slate-100/70 p-0.5 text-xs">
                {(['linear', 'log'] as const).map((mode) => (
                  <button
                    key={mode}
                    type="button"
                    onClick={() => setModuleScale(mode)}
                    className={[
                      'rounded-md px-2 py-1 font-medium capitalize transition',
                      moduleScale === mode
                        ? 'bg-[#0F172A] text-white shadow-xs'
                        : 'text-slate-600 hover:text-slate-900',
                    ].join(' ')}
                  >
                    {mode}
                  </button>
                ))}
              </div>
              <div className="inline-flex rounded-lg border border-slate-200 bg-slate-100/70 p-0.5 text-xs">
                {(['day', 'week', 'month'] as const).map((g) => (
                  <button
                    key={g}
                    type="button"
                    onClick={() => setModuleGranularity(g)}
                    className={[
                      'rounded-md px-2.5 py-1 font-medium capitalize transition',
                      moduleGranularity === g
                        ? 'bg-[#0F172A] text-white shadow-xs'
                        : 'text-slate-600 hover:text-slate-900',
                    ].join(' ')}
                  >
                    {g}
                  </button>
                ))}
              </div>
            </div>
          </div>
          <ChartFrame
            isLoading={moduleTrendQuery.isLoading}
            isError={moduleTrendQuery.isError}
            isEmpty={
              !moduleTrendQuery.data ||
              moduleTrendQuery.data.periods.length === 0 ||
              moduleTrendQuery.data.series.length === 0
            }
            emptyText="No module trend records for active filters."
            onRetry={() => void moduleTrendQuery.refetch()}
          >
            <EChartsBox
              option={{
                color: [
                  '#0f766e',
                  '#334155',
                  '#0284c7',
                  '#4f46e5',
                  '#0d9488',
                  '#64748b',
                  '#94a3b8',
                ],
                tooltip: {
                  trigger: 'axis',
                  formatter: (
                    params: Array<{
                      seriesName?: string
                      value?: number | null
                      axisValueLabel?: string
                      marker?: string
                    }>,
                  ) => {
                    if (!params.length) return ''
                    const header = `<strong>${params[0]?.axisValueLabel ?? ''}</strong>`
                    const rows = params.map((p) => {
                      const val =
                        p.value === null || p.value === undefined
                          ? 0
                          : Number(p.value)
                      return `${p.marker ?? ''} ${p.seriesName ?? ''}: <strong>${val.toLocaleString()}</strong>`
                    })
                    return [header, ...rows].join('<br/>')
                  },
                },
                legend: { bottom: 0, textStyle: { fontSize: 11 } },
                grid: {
                  left: 12,
                  right: 16,
                  top: 20,
                  bottom: 38,
                  containLabel: true,
                },
                xAxis: {
                  type: 'category',
                  boundaryGap: false,
                  axisLine: { lineStyle: { color: '#e2e8f0' } },
                  axisLabel: { color: '#64748b', fontSize: 11 },
                  data: moduleTrendQuery.data?.periods ?? [],
                },
                yAxis: {
                  type: moduleScale === 'log' ? 'log' : 'value',
                  min: moduleScale === 'log' ? 1 : undefined,
                  name: moduleScale === 'log' ? 'Qty (log)' : 'Quantity',
                  nameTextStyle: { color: '#64748b', fontSize: 11 },
                  axisLabel: {
                    color: '#64748b',
                    fontSize: 11,
                    formatter: (v: number) => formatCompactQty(v),
                  },
                  splitLine: { lineStyle: { color: '#f1f5f9' } },
                },
                series:
                  moduleTrendQuery.data?.series.map((s) => ({
                    name: s.moduleId,
                    type: 'line',
                    smooth: 0.25,
                    showSymbol: false,
                    symbolSize: 6,
                    lineStyle: s.isMissing
                      ? { width: 2, type: 'dashed', color: '#d97706' }
                      : { width: 1.75 },
                    itemStyle: s.isMissing ? { color: '#d97706' } : undefined,
                    data: s.data.map((v) => {
                      const n = Number(v)
                      if (moduleScale === 'log' && n <= 0) return null
                      return n
                    }),
                  })) ?? [],
              }}
            />
          </ChartFrame>
        </section>
      </div>
    </div>
  )
}
