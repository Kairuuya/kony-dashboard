import { useDebouncedValue } from '../../hooks/use-debounced-value'
import { SortableTableHeaders } from '../../components/ui/sortable-table-headers'
import { type SortColumn, useTableSort } from '../../hooks/use-table-sort'
import type { WorkCenterWHE } from './types'
import { useQuery } from '@tanstack/react-query'
import type { EChartsOption, SeriesOption } from 'echarts'
import {
  AlertTriangle,
  ArrowUpRight,
  CalendarDays,
  Factory,
  Gauge,
  Layers,
  PackageCheck,
  Scale,
  Upload,
} from 'lucide-react'
import { type ComponentType, type ReactNode, useState } from 'react'
import { Link } from 'react-router-dom'
import { ErrorBanner } from '../../components/ui/query-states'
import { EChartsBox } from '../dashboard/components/echarts-box'
import { fetchRepackingDashboard, fetchWorkCentersMaster } from './api'

const palette = {
  whe: {
    chart: '#4f46e5',
    card: 'border-indigo-200 bg-indigo-50',
    ink: 'text-indigo-950',
    icon: 'bg-indigo-600 text-white',
  },
  plan: {
    chart: '#2563eb',
    card: 'border-blue-200 bg-blue-50',
    ink: 'text-blue-950',
    icon: 'bg-blue-600 text-white',
  },
  actual: {
    chart: '#0f766e',
    card: 'border-teal-200 bg-teal-50',
    ink: 'text-teal-950',
    icon: 'bg-teal-700 text-white',
  },
  loss: {
    chart: '#c2410c',
    card: 'border-orange-200 bg-orange-50',
    ink: 'text-orange-950',
    icon: 'bg-orange-700 text-white',
  },
}
type MetricTone = keyof typeof palette
const number = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 2 })
const dateLabel = new Intl.DateTimeFormat('id-ID', {
  day: 'numeric',
  month: 'short',
  timeZone: 'UTC',
})
const dateRangeLabel = new Intl.DateTimeFormat('id-ID', {
  day: 'numeric',
  month: 'short',
  year: 'numeric',
  timeZone: 'UTC',
})
type DateRange = { from: string; to: string }
const dateInputClass =
  'w-full rounded-md border border-slate-300 bg-white px-2.5 py-1.5 text-sm text-slate-900 sm:w-auto'
const formatDate = (value: string) =>
  dateLabel.format(new Date(value + 'T00:00:00Z'))

function dailyChart(
  dates: string[],
  unit: string,
  series: SeriesOption[],
): EChartsOption {
  return {
    animationDuration: 300,
    grid: {
      left: 12,
      right: 18,
      top: series.length > 1 ? 48 : 23,
      bottom: dates.length > 21 ? 54 : 22,
      containLabel: true,
    },
    legend:
      series.length > 1
        ? { top: 5, left: 10, textStyle: { color: '#475569' } }
        : undefined,
    tooltip: {
      trigger: 'axis',
      valueFormatter: (value) =>
        typeof value === 'number' ? number.format(value) + ' ' + unit : '—',
    },
    xAxis: {
      type: 'category',
      data: dates,
      axisLine: { lineStyle: { color: '#cbd5e1' } },
      axisTick: { show: false },
      axisLabel: { color: '#475569', hideOverlap: true, formatter: formatDate },
    },
    yAxis: {
      type: 'value',
      min: 0,
      axisLabel: {
        color: '#475569',
        formatter: (value: number) => number.format(value) + ' ' + unit,
      },
      splitLine: { lineStyle: { color: '#e2e8f0', type: 'dashed' } },
    },
    dataZoom:
      dates.length > 21
        ? [
            {
              type: 'slider',
              start: 0,
              end: 100,
              height: 14,
              bottom: 8,
              showDetail: false,
              brushSelect: false,
              borderColor: '#cbd5e1',
              fillerColor: 'rgba(14,109,129,0.15)',
            },
          ]
        : undefined,
    aria: { enabled: true },
    series,
  }
}

function MetricCard({
  label,
  value,
  detail,
  icon: Icon,
  tone,
}: {
  label: string
  value: string
  detail: string
  icon: ComponentType<{ className?: string }>
  tone: MetricTone
}) {
  return (
    <section
      className={
        'min-w-0 rounded-lg border p-4 shadow-sm sm:p-5 ' + palette[tone].card
      }
    >
      <div className="flex items-center justify-between gap-2">
        <h2 className={'text-sm font-semibold ' + palette[tone].ink}>
          {label}
        </h2>
        <span className={'rounded-md p-2 shadow-sm ' + palette[tone].icon}>
          <Icon className="h-4 w-4" />
        </span>
      </div>
      <p
        className={
          'mt-3 break-words text-2xl font-semibold tracking-tight tabular-nums xl:text-[1.75rem] ' +
          palette[tone].ink
        }
      >
        {value}
      </p>
      <p className="mt-1 text-xs text-slate-600">{detail}</p>
    </section>
  )
}

function ChartPanel({
  title,
  detail,
  headerTone,
  children,
}: {
  title: string
  detail: string
  headerTone: string
  children: ReactNode
}) {
  return (
    <section className="min-w-0 rounded-lg border border-slate-200 bg-white shadow-sm">
      <header
        className={'rounded-t-lg border-b px-4 py-3.5 sm:px-5 ' + headerTone}
      >
        <h2 className="text-sm font-semibold text-slate-900">{title}</h2>
        <p className="mt-1 text-xs text-slate-600">{detail}</p>
      </header>
      <div className="p-3">{children}</div>
    </section>
  )
}

function NoChartData({ children }: { children: ReactNode }) {
  return (
    <p className="grid h-64 place-items-center px-4 text-center text-sm text-slate-500">
      {children}
    </p>
  )
}

export function RepackingDashboardPage() {
  const [workCenter, setWorkCenter] = useState('')
  const [dateInputs, setDateInputs] = useState<DateRange>({ from: '', to: '' })
  const debouncedDates = useDebouncedValue(dateInputs, 250)
  const invalidDates = Boolean(
    dateInputs.from && dateInputs.to && dateInputs.from > dateInputs.to,
  )
  const [range, setRange] = useState(dateInputs)
  if (
    range !== debouncedDates &&
    (!debouncedDates.from ||
      !debouncedDates.to ||
      debouncedDates.from <= debouncedDates.to)
  ) {
    setRange(debouncedDates)
  }
  const { data: workCenters = [] } = useQuery({
    queryKey: ['repacking', 'masters', 'work-centers'],
    queryFn: fetchWorkCentersMaster,
  })
  const packingWorkCenters = workCenters
    .filter(
      (center) =>
        center.machineType === 'packing' && center.status === 'active',
    )
    .sort((a, b) => a.workCenter.localeCompare(b.workCenter))
  const { data, isLoading, isPlaceholderData, error, refetch } = useQuery({
    queryKey: ['repacking', 'dashboard', range, workCenter],
    queryFn: () => fetchRepackingDashboard(true, range, workCenter),
    placeholderData: (previous) => previous,
  })
  const days = data?.daily ?? []
  const dates = days.map((day) => day.date)
  const plan = days.map((day) =>
    day.planningOrders > 0 ? day.planningKemasanKg : null,
  )
  const actual = days.map((day) =>
    day.actualOrders > 0 ? day.aktualBeratKg : null,
  )
  const whe = days.map((day) => (day.workingHours > 0 ? day.whePercent : null))
  const display = (value?: string) => (isLoading ? 'Memuat…' : (value ?? '—'))
  const reported = data?.resolvedOrders ?? 0
  const lossOrders = data?.lossOrders ?? reported
  const lossBaseKg =
    data?.lossPlanningWeightKg ?? data?.totalPlanningKemasanKg ?? 0
  const availablePlan = data?.planningOrders ?? 0
  const total = data?.totalOrders ?? 0
  const shownRange = {
    from: range.from || dates[0] || '',
    to: range.to || dates.at(-1) || '',
  }

  const summaryColumns: SortColumn<WorkCenterWHE>[] = [
    { label: 'Work Center', value: (row) => row.workCenter },
    {
      label: 'Production Order',
      value: (row) => row.orderCount,
      numeric: true,
    },
    {
      label: 'WHE (%)',
      value: (row) => (row.workingHours > 0 ? row.whePercent : undefined),
      numeric: true,
    },
    {
      label: 'Plan (Kg)',
      value: (row) =>
        row.planningOrders > 0 ? row.planningKemasanKg : undefined,
      numeric: true,
    },
    {
      label: 'Aktual (Kg)',
      value: (row) => (row.actualOrders > 0 ? row.aktualBeratKg : undefined),
      numeric: true,
    },
    {
      label: 'Loss Packing (Kg)',
      value: (row) =>
        (row.lossOrders ?? row.actualOrders) > 0
          ? row.lossPackingKg
          : undefined,
      numeric: true,
    },
  ]
  const summarySort = useTableSort(data?.byWorkCenter ?? [], summaryColumns)

  return (
    <div className="space-y-5">
      <header className="relative overflow-hidden rounded-xl border border-slate-800 bg-linear-to-r from-slate-950 via-slate-900 to-indigo-950 text-white shadow-sm">
        <div
          aria-hidden="true"
          className="absolute inset-x-0 top-0 h-1 bg-amber-400"
        />
        <div className="flex flex-wrap items-center justify-between gap-5 px-5 py-6 sm:px-7">
          <div className="flex items-start gap-3">
            <span className="rounded-md border border-slate-600 bg-slate-800 p-2.5 text-amber-300">
              <Factory className="h-6 w-6" aria-hidden="true" />
            </span>
            <div>
              <h1 className="text-2xl font-semibold tracking-tight">
                Dashboard Packing
              </h1>
              {!isPlaceholderData &&
                shownRange.from &&
                shownRange.to &&
                shownRange.from <= shownRange.to && (
                  <p className="mt-1 text-xs text-slate-300">
                    {dateRangeLabel.formatRange(
                      new Date(shownRange.from + 'T00:00:00Z'),
                      new Date(shownRange.to + 'T00:00:00Z'),
                    )}
                    {data && (
                      <>
                        <span className="mx-2 text-slate-500">·</span>
                        {number.format(total)} order ERP
                      </>
                    )}
                  </p>
                )}
            </div>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <Link
              to="/repacking/orders"
              className="inline-flex items-center gap-1.5 rounded-md border border-slate-700 px-3 py-2 text-xs font-medium text-white hover:bg-slate-800"
            >
              Repacking Orders <ArrowUpRight className="h-3.5 w-3.5" />
            </Link>
            <Link
              to="/repacking/import"
              className="inline-flex items-center gap-1.5 rounded-md bg-amber-400 px-3 py-2 text-xs font-semibold text-slate-950 hover:bg-amber-300"
            >
              <Upload className="h-3.5 w-3.5" /> Impor Workbook
            </Link>
          </div>
        </div>
      </header>

      <section
        aria-label="Filter Dashboard Packing"
        className="flex flex-wrap items-end gap-3 rounded-lg border border-slate-200 bg-white p-4 shadow-sm"
      >
        <div className="flex w-full items-center gap-2 self-center text-sm font-semibold text-slate-800 lg:w-auto lg:pr-3">
          <CalendarDays className="h-4 w-4 text-slate-500" aria-hidden="true" />
          Tanggal Packing
        </div>
        <label className="grid min-w-0 flex-1 gap-1 text-xs font-medium text-slate-600 sm:flex-none">
          Tanggal awal
          <input
            className={dateInputClass}
            type="date"
            value={dateInputs.from}
            max={dateInputs.to || undefined}
            onChange={(event) =>
              setDateInputs({ ...dateInputs, from: event.target.value })
            }
          />
        </label>
        <label className="grid min-w-0 flex-1 gap-1 text-xs font-medium text-slate-600 sm:flex-none">
          Tanggal akhir
          <input
            className={dateInputClass}
            type="date"
            value={dateInputs.to}
            min={dateInputs.from || undefined}
            onChange={(event) =>
              setDateInputs({ ...dateInputs, to: event.target.value })
            }
          />
        </label>
        <label className="grid min-w-0 gap-1 text-xs font-medium text-slate-600">
          Work Center
          <select
            className={dateInputClass}
            value={workCenter}
            onChange={(event) => setWorkCenter(event.target.value)}
          >
            <option value="">Semua Work Center</option>
            {packingWorkCenters.map((center) => (
              <option key={center.id} value={center.workCenter}>
                {center.workCenter}
              </option>
            ))}
          </select>
        </label>
        <div className="flex w-full items-center gap-2 sm:w-auto">
          <button
            type="button"
            className="rounded-md px-3 py-2 text-xs font-medium text-slate-700 hover:bg-slate-100"
            onClick={() => setDateInputs({ from: '', to: '' })}
          >
            Semua tanggal
          </button>
        </div>
        {invalidDates && (
          <p role="alert" className="w-full text-xs text-red-700">
            Tanggal awal harus sebelum atau sama dengan tanggal akhir.
          </p>
        )}
        {isPlaceholderData && (
          <p role="status" className="text-xs text-slate-600">
            Memperbarui hasil filter…
          </p>
        )}
      </section>

      {error && (
        <ErrorBanner
          message={
            error instanceof Error
              ? error.message
              : 'Gagal memuat Dashboard Packing.'
          }
          onRetry={() => void refetch()}
        />
      )}

      <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <MetricCard
          label="WHE (%)"
          icon={Gauge}
          tone="whe"
          value={display(
            data && data.totalWorkingHours > 0
              ? number.format(data.averageWhePercent) + '%'
              : undefined,
          )}
          detail={
            data && data.totalWorkingHours > 0
              ? number.format(data.totalWorkingHours) +
                ' jam-orang · Input aktual ' +
                reported +
                '/' +
                total +
                ' order'
              : 'Belum ada jam kerja tercatat'
          }
        />
        <MetricCard
          label="Plan (Kg)"
          icon={Layers}
          tone="plan"
          value={display(
            data && availablePlan > 0
              ? number.format(data.totalPlanningKemasanKg) + ' kg'
              : undefined,
          )}
          detail={
            data
              ? number.format(availablePlan) + ' order punya standar'
              : 'Order dengan CT Standard'
          }
        />
        <MetricCard
          label="Aktual (Kg)"
          icon={PackageCheck}
          tone="actual"
          value={display(
            data && reported > 0
              ? number.format(data.totalAktualBeratKg) + ' kg'
              : undefined,
          )}
          detail={
            data
              ? number.format(reported) +
                ' dari ' +
                number.format(total) +
                ' order sudah diisi'
              : 'Dari input aktual per order'
          }
        />
        <MetricCard
          label="Loss Packing (Kg)"
          icon={Scale}
          tone="loss"
          value={display(
            data && lossOrders > 0
              ? number.format(data.totalLossPackingKg) + ' kg'
              : undefined,
          )}
          detail={
            data && lossOrders > 0 && lossBaseKg > 0
              ? number.format((100 * data.totalLossPackingKg) / lossBaseKg) +
                '% dari rencana · ' +
                lossOrders +
                '/' +
                total +
                ' order dihitung'
              : 'Selisih Plan dan Aktual'
          }
        />
      </div>

      {!!data?.totalOverPlanningKg && (
        <p
          role="status"
          className="rounded-lg border border-blue-200 bg-blue-50 px-4 py-2 text-xs text-blue-950"
        >
          Kelebihan produksi {number.format(data.totalOverPlanningKg)} kg.
        </p>
      )}

      {!!data?.unresolvedMasterOrders && (
        <div
          role="status"
          className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-amber-200 bg-amber-50 px-4 py-2.5 text-xs text-amber-950"
        >
          <span className="flex items-center gap-2">
            <AlertTriangle className="h-4 w-4" />{' '}
            {number.format(data.unresolvedMasterOrders)} order masih perlu CT
            Standard.
          </span>
          <Link
            to="/repacking/orders"
            className="font-semibold underline underline-offset-2"
          >
            Lihat order
          </Link>
        </div>
      )}

      <ChartPanel
        title="Tren WHE Harian"
        headerTone="border-indigo-100 bg-indigo-50"
        detail="Loading ÷ jam kerja pada hari yang memiliki catatan jam kerja"
      >
        {whe.some((value) => value !== null) ? (
          <EChartsBox
            height={235}
            option={dailyChart(dates, '%', [
              {
                type: 'line',
                name: 'WHE',
                data: whe,
                symbol: 'circle',
                symbolSize: 7,
                label: {
                  show: true,
                  position: 'top',
                  color: palette.whe.chart,
                  formatter: (point) =>
                    typeof point.value === 'number'
                      ? number.format(point.value) + '%'
                      : '',
                },
                labelLayout: { hideOverlap: true },
                lineStyle: { color: palette.whe.chart, width: 3 },
                areaStyle: { color: 'rgba(79,70,229,0.14)' },
                itemStyle: { color: palette.whe.chart },
              },
            ])}
          />
        ) : (
          <NoChartData>WHE tersedia setelah jam kerja tercatat.</NoChartData>
        )}
      </ChartPanel>

      <div className="grid min-w-0 gap-4 xl:grid-cols-2">
        <ChartPanel
          title="Plan dan Aktual Harian (Kg)"
          headerTone="border-blue-100 bg-blue-50"
          detail="Plan dan Aktual per tanggal ERP dalam Kg"
        >
          {plan.some((value) => value !== null) ||
          actual.some((value) => value !== null) ? (
            <EChartsBox
              height={220}
              option={dailyChart(dates, 'kg', [
                {
                  type: 'bar',
                  name: 'Plan (Kg)',
                  data: plan,
                  barMaxWidth: 24,
                  itemStyle: {
                    color: palette.plan.chart,
                    borderRadius: [3, 3, 0, 0],
                  },
                },
                {
                  type: 'bar',
                  name: 'Aktual (Kg)',
                  data: actual,
                  barMaxWidth: 24,
                  itemStyle: {
                    color: palette.actual.chart,
                    borderRadius: [3, 3, 0, 0],
                  },
                },
              ])}
            />
          ) : (
            <NoChartData>
              Belum ada Plan atau Aktual (Kg) pada rentang tanggal ini.
            </NoChartData>
          )}
        </ChartPanel>
        <section className="min-w-0 rounded-lg border border-slate-200 bg-white shadow-sm">
          <header className="border-b border-slate-100 px-4 py-3.5 sm:px-5">
            <h2 className="text-sm font-semibold text-slate-900">
              Ringkasan per Work Center
            </h2>
          </header>
          {data?.byWorkCenter?.length ? (
            <div className="overflow-x-auto">
              <table className="w-full min-w-max text-left text-xs">
                <thead className="bg-slate-100 text-slate-600">
                  <tr>
                    <SortableTableHeaders
                      columns={summaryColumns}
                      sort={summarySort.sort}
                      onSort={summarySort.toggle}
                      className="px-2 py-2 sm:px-3"
                    />
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100 tabular-nums">
                  {summarySort.rows.map((wc) => (
                    <tr key={wc.workCenter} className="hover:bg-slate-50">
                      <th
                        scope="row"
                        className="px-3 py-2.5 font-semibold text-slate-900 sm:px-4"
                      >
                        {wc.workCenter}
                      </th>
                      <td className="px-3 py-2.5 text-right sm:px-4">
                        {number.format(wc.orderCount)}
                      </td>
                      <td className="px-3 py-2.5 text-right font-medium text-indigo-800 sm:px-4">
                        {wc.workingHours > 0
                          ? number.format(wc.whePercent) + '%'
                          : '—'}
                      </td>
                      <td className="px-3 py-2.5 text-right text-blue-800 sm:px-4">
                        {wc.planningOrders > 0
                          ? number.format(wc.planningKemasanKg)
                          : '—'}
                      </td>
                      <td className="px-3 py-2.5 text-right text-teal-800 sm:px-4">
                        {wc.actualOrders > 0
                          ? number.format(wc.aktualBeratKg)
                          : '—'}
                      </td>
                      <td className="px-3 py-2.5 text-right text-orange-800 sm:px-4">
                        {(wc.lossOrders ?? wc.actualOrders) > 0
                          ? number.format(wc.lossPackingKg)
                          : '—'}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : (
            <NoChartData>
              {isLoading
                ? 'Memuat ringkasan…'
                : 'Belum ada order di Work Center Packing aktif.'}
            </NoChartData>
          )}
        </section>
      </div>
    </div>
  )
}
