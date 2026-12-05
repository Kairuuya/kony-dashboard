import { useQuery } from '@tanstack/react-query'
import { AlertTriangle, Calendar, CheckCircle2, X } from 'lucide-react'
import { useState } from 'react'
import { type AxDashboardMetrics, fetchAxDashboard } from '../ax-dashboard-api'
import { EChartsBox } from './echarts-box'

const fmtNum = (n: number, digits = 2) =>
  n.toLocaleString(undefined, {
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  })

const fmtInt = (n: number) =>
  n.toLocaleString(undefined, { maximumFractionDigits: 0 })

const EMPTY_METRICS: AxDashboardMetrics = {
  periodStatus: 'NO DATA',
  startDate: '',
  endDate: '',
  minAvailableDate: '',
  maxAvailableDate: '',
  whePercent: 0,
  productivityIndexKgPerMh: 0,
  planningProductivityIndex: 0,
  productionLossKg: 0,
  productionLossPercent: 0,
  planningTonnageKg: 0,
  actualMaterialInputKg: 0,
  actualOutputKg: 0,
  productionAchievementPercent: 0,
  loadingBreakdown: {
    production: 0,
    packing: 0,
    prepare: 0,
    dailyActivity: 0,
    pouring: 0,
    spray: 0,
    additional: 0,
    supporting: 0,
  },
  loadingDonut: {
    utilizedHours: 0,
    remainingHours: 0,
    overloadHours: 0,
    totalLoading: 0,
    availableWorking: 0,
  },
  trends: [],
  machinePerformance: [],
  dataCompleteness: {
    productionTotal: 0,
    productionCompleted: 0,
    productionPercent: 0,
    workingDaysTotal: 0,
    workingDaysCovered: 0,
    workingHoursPercent: 0,
    unresolvedCount: 0,
    dashboardDataStatus: 'NO SCHEDULE',
    unresolvedIssues: [],
  },
}

export function AxDashboardSection({ snapshotId }: { snapshotId?: string }) {
  const [startDate, setStartDate] = useState('')
  const [endDate, setEndDate] = useState('')
  const [showIssuesModal, setShowIssuesModal] = useState(false)

  const localRangeInvalid =
    Boolean(startDate) && Boolean(endDate) && startDate > endDate

  const query = useQuery({
    queryKey: ['ax-dashboard', startDate, endDate, snapshotId ?? ''],
    queryFn: () => fetchAxDashboard(startDate, endDate, snapshotId),
  })

  const data: AxDashboardMetrics = query.data ?? EMPTY_METRICS
  const effectiveStartDate = startDate || data.minAvailableDate || ''
  const effectiveEndDate = endDate || data.maxAvailableDate || ''
  const trends = data?.trends ?? []
  const machinePerformance = data?.machinePerformance ?? []
  const unresolvedIssues = data?.dataCompleteness?.unresolvedIssues ?? []
  const maxMachineLoad = Math.max(
    ...machinePerformance.map((m) => m.loadingHoursMh),
    1,
  )

  return (
    <section className="space-y-6 rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
      {/* 1. Header + Start/End Date Picker & Validation */}
      <div className="flex flex-col gap-4 border-b border-slate-200 pb-4 md:flex-row md:items-center md:justify-between">
        <div>
          <h2 className="text-base font-semibold text-slate-900">
            KONY Production Performance (AX Data Engine)
          </h2>
          <p className="text-xs text-slate-500">
            Kalkulasi modular dari ax_data, master &amp; operational inputs
            {data?.minAvailableDate && data?.maxAvailableDate
              ? ` • Data tersedia: ${data.minAvailableDate} s/d ${data.maxAvailableDate}`
              : ''}
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-3">
          <label className="flex items-center gap-1.5 text-xs font-medium text-slate-700">
            <Calendar className="h-3.5 w-3.5 text-slate-400" />
            <span>Start</span>
            <input
              type="date"
              aria-label="Start Date"
              min={data.minAvailableDate || undefined}
              max={data.maxAvailableDate || undefined}
              value={effectiveStartDate}
              onChange={(e) => {
                setStartDate(e.target.value)
                if (!endDate && data.maxAvailableDate) {
                  setEndDate(data.maxAvailableDate)
                }
              }}
              className="rounded-md border border-slate-300 px-2.5 py-1.5 text-xs text-slate-900"
            />
          </label>
          <label className="flex items-center gap-1.5 text-xs font-medium text-slate-700">
            <span>End</span>
            <input
              type="date"
              aria-label="End Date"
              min={data.minAvailableDate || undefined}
              max={data.maxAvailableDate || undefined}
              value={effectiveEndDate}
              onChange={(e) => {
                setEndDate(e.target.value)
                if (!startDate && data.minAvailableDate) {
                  setStartDate(data.minAvailableDate)
                }
              }}
              className="rounded-md border border-slate-300 px-2.5 py-1.5 text-xs text-slate-900"
            />
          </label>
          {localRangeInvalid ? (
            <span className="rounded-full bg-red-100 px-2.5 py-1 text-xs font-semibold text-red-700">
              INVALID DATE RANGE
            </span>
          ) : (
            <span
              className={`rounded-full px-2.5 py-1 text-xs font-semibold ${
                data.periodStatus === 'VALID PERIOD'
                  ? 'bg-emerald-100 text-emerald-700'
                  : 'bg-amber-100 text-amber-800'
              }`}
            >
              {data.periodStatus}
            </span>
          )}
        </div>
      </div>

      {query.isLoading && (
        <div className="h-40 animate-pulse rounded-lg bg-slate-100" />
      )}

      {!query.isLoading && (
        <>
          {/* 2-7. 6 KPI Cards */}
          <div className="grid grid-cols-2 gap-3 lg:grid-cols-6">
            <KpiCard
              title="WHE (%)"
              value={`${fmtNum(data.whePercent)}%`}
              subtitle={`Load ${fmtNum(data.loadingDonut.totalLoading)} / ${fmtNum(data.loadingDonut.availableWorking)} MH`}
              accent={data.whePercent > 100 ? 'amber' : 'emerald'}
            />
            <KpiCard
              title="Productivity Index"
              value={`${fmtNum(data.productivityIndexKgPerMh)} kg/MH`}
              subtitle={`Plan: ${fmtNum(data.planningProductivityIndex)} kg/MH`}
            />
            <KpiCard
              title="Production Loss"
              value={`${fmtNum(data.productionLossPercent)}%`}
              subtitle={`${fmtInt(data.productionLossKg)} Kg`}
              accent={data.productionLossPercent > 2 ? 'red' : 'slate'}
            />
            <KpiCard
              title="Planning Tonnage"
              value={`${fmtInt(data.planningTonnageKg)} Kg`}
              subtitle="PROSES Work Centers"
            />
            <KpiCard
              title="Actual Material Input"
              value={`${fmtInt(data.actualMaterialInputKg)} Kg`}
              subtitle={`Output: ${fmtInt(data.actualOutputKg)} Kg`}
            />
            <KpiCard
              title="Achievement"
              value={`${fmtNum(data.productionAchievementPercent)}%`}
              subtitle="Actual vs Planning"
              accent={
                data.productionAchievementPercent >= 95 ? 'emerald' : 'amber'
              }
            />
          </div>

          {/* 8 & 9. Loading Breakdown Bar + Loading Hours Donut */}
          <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
            <div className="rounded-lg border border-slate-200 p-4 lg:col-span-2">
              <h3 className="mb-3 text-sm font-semibold text-slate-800">
                Loading Hours Breakdown (MH)
              </h3>
              <div className="h-[260px]">
                <EChartsBox
                  option={{
                    tooltip: {
                      trigger: 'axis',
                      axisPointer: { type: 'shadow' },
                    },
                    grid: { left: 110, right: 24, top: 12, bottom: 24 },
                    xAxis: { type: 'value', name: 'MH' },
                    yAxis: {
                      type: 'category',
                      inverse: true,
                      data: [
                        'Production',
                        'Packing',
                        'Prepare',
                        'Daily Activity',
                        'Pouring',
                        'Spray',
                        'Additional',
                        'Supporting',
                      ],
                    },
                    series: [
                      {
                        type: 'bar',
                        data: [
                          data.loadingBreakdown.production,
                          data.loadingBreakdown.packing,
                          data.loadingBreakdown.prepare,
                          data.loadingBreakdown.dailyActivity,
                          data.loadingBreakdown.pouring,
                          data.loadingBreakdown.spray,
                          data.loadingBreakdown.additional,
                          data.loadingBreakdown.supporting,
                        ].map((v) => Number(v.toFixed(2))),
                        itemStyle: {
                          color: '#2563eb',
                          borderRadius: [0, 4, 4, 0],
                        },
                      },
                    ],
                  }}
                />
              </div>
            </div>

            <div className="rounded-lg border border-slate-200 p-4">
              <h3 className="mb-3 text-sm font-semibold text-slate-800">
                Loading Hours Capacity (MH)
              </h3>
              <div className="h-[260px]">
                <EChartsBox
                  option={{
                    tooltip: {
                      trigger: 'item',
                      formatter: '{b}: {c} MH ({d}%)',
                    },
                    legend: { bottom: 0, textStyle: { fontSize: 11 } },
                    series: [
                      {
                        type: 'pie',
                        radius: ['48%', '72%'],
                        center: ['50%', '44%'],
                        label: { show: false },
                        data: [
                          {
                            name: 'Loading Hours',
                            value: Number(
                              data.loadingDonut.utilizedHours.toFixed(2),
                            ),
                            itemStyle: { color: '#2563eb' },
                          },
                          {
                            name: 'Remaining Capacity',
                            value: Number(
                              data.loadingDonut.remainingHours.toFixed(2),
                            ),
                            itemStyle: { color: '#10b981' },
                          },
                          {
                            name: 'Overload',
                            value: Number(
                              data.loadingDonut.overloadHours.toFixed(2),
                            ),
                            itemStyle: { color: '#ef4444' },
                          },
                        ],
                      },
                    ],
                  }}
                />
              </div>
            </div>
          </div>

          {/* 10 & 11. Productivity Index Trend & Loss Trend */}
          <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
            <div className="rounded-lg border border-slate-200 p-4">
              <h3 className="mb-3 text-sm font-semibold text-slate-800">
                Productivity Index Trend (Kg/MH)
              </h3>
              <div className="h-[240px]">
                <EChartsBox
                  option={{
                    tooltip: { trigger: 'axis' },
                    legend: { bottom: 0, textStyle: { fontSize: 11 } },
                    grid: { left: 48, right: 16, top: 16, bottom: 36 },
                    xAxis: {
                      type: 'category',
                      data: trends.map((t) => t.date),
                    },
                    yAxis: { type: 'value' },
                    series: [
                      {
                        name: 'Planning',
                        type: 'line',
                        smooth: true,
                        data: trends.map((t) =>
                          Number(t.planningProductivityIndex.toFixed(2)),
                        ),
                        itemStyle: { color: '#64748b' },
                      },
                      {
                        name: 'Actual',
                        type: 'line',
                        smooth: true,
                        data: trends.map((t) =>
                          Number(t.actualProductivityIndex.toFixed(2)),
                        ),
                        itemStyle: { color: '#2563eb' },
                      },
                    ],
                  }}
                />
              </div>
            </div>

            <div className="rounded-lg border border-slate-200 p-4">
              <h3 className="mb-3 text-sm font-semibold text-slate-800">
                Loss Trend (%)
              </h3>
              <div className="h-[240px]">
                <EChartsBox
                  option={{
                    tooltip: { trigger: 'axis' },
                    grid: { left: 48, right: 16, top: 16, bottom: 28 },
                    xAxis: {
                      type: 'category',
                      data: trends.map((t) => t.date),
                    },
                    yAxis: {
                      type: 'value',
                      axisLabel: { formatter: '{value}%' },
                    },
                    series: [
                      {
                        name: 'Loss (%)',
                        type: 'line',
                        smooth: true,
                        areaStyle: { color: 'rgba(239, 68, 68, 0.12)' },
                        itemStyle: { color: '#ef4444' },
                        data: trends.map((t) =>
                          Number(t.lossPercent.toFixed(2)),
                        ),
                      },
                    ],
                  }}
                />
              </div>
            </div>
          </div>

          {/* 12. Machine Performance Analyst */}
          <div className="rounded-lg border border-slate-200 p-4">
            <h3 className="mb-3 text-sm font-semibold text-slate-800">
              Machine Performance Analyst
            </h3>
            <div className="overflow-x-auto">
              <table className="w-full text-left text-xs">
                <thead className="border-b border-slate-200 bg-slate-50 text-slate-600">
                  <tr>
                    <th className="px-3 py-2 font-semibold">WORK CENTER</th>
                    <th className="px-3 py-2 font-semibold">LOADING (MH)</th>
                    <th className="px-3 py-2 text-right font-semibold">
                      PLAN (KG)
                    </th>
                    <th className="px-3 py-2 text-right font-semibold">
                      ACTUAL (KG)
                    </th>
                    <th className="px-3 py-2 text-right font-semibold">
                      LOSS (%)
                    </th>
                    <th className="px-3 py-2 text-right font-semibold">
                      ACHIEVEMENT (%)
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100">
                  {machinePerformance.map((row) => {
                    const barPct = Math.min(
                      100,
                      (row.loadingHoursMh / maxMachineLoad) * 100,
                    )
                    return (
                      <tr key={row.workCenter} className="hover:bg-slate-50">
                        <td className="px-3 py-2 font-medium text-slate-900">
                          {row.workCenter}
                        </td>
                        <td className="px-3 py-2">
                          <div className="flex items-center gap-2">
                            <div className="h-3 w-28 overflow-hidden rounded bg-slate-100">
                              <div
                                className="h-full bg-sky-500"
                                style={{ width: `${barPct}%` }}
                              />
                            </div>
                            <span className="tabular-nums text-slate-700">
                              {fmtNum(row.loadingHoursMh)}
                            </span>
                          </div>
                        </td>
                        <td className="px-3 py-2 text-right tabular-nums">
                          {fmtNum(row.planKg)}
                        </td>
                        <td className="px-3 py-2 text-right tabular-nums">
                          {fmtNum(row.actualKg)}
                        </td>
                        <td className="px-3 py-2 text-right tabular-nums">
                          {row.actualKg > 0
                            ? `${fmtNum(row.lossPercent)}%`
                            : '—'}
                        </td>
                        <td className="px-3 py-2 text-right tabular-nums font-medium">
                          {row.planKg > 0
                            ? `${fmtNum(row.achievementPercent)}%`
                            : '—'}
                        </td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
          </div>

          {/* 13. Data Completeness and Validation */}
          <div className="rounded-lg border border-slate-200 p-4">
            <div className="mb-3 flex items-center justify-between">
              <h3 className="text-sm font-semibold text-slate-800">
                Data Completeness and Validation
              </h3>
              <span
                className={`inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-xs font-semibold ${
                  data.dataCompleteness.dashboardDataStatus === 'DATA COMPLETE'
                    ? 'bg-emerald-100 text-emerald-700'
                    : 'bg-amber-100 text-amber-800'
                }`}
              >
                {data.dataCompleteness.dashboardDataStatus ===
                'DATA COMPLETE' ? (
                  <CheckCircle2 className="h-3.5 w-3.5" />
                ) : (
                  <AlertTriangle className="h-3.5 w-3.5" />
                )}
                {data.dataCompleteness.dashboardDataStatus}
              </span>
            </div>

            <div className="grid grid-cols-1 gap-4 md:grid-cols-3">
              <div className="rounded-lg border border-amber-200 bg-amber-50 p-4 text-center">
                <p className="text-xs font-semibold uppercase tracking-wide text-slate-600">
                  Production Records
                </p>
                <p className="mt-1 text-2xl font-bold text-amber-700">
                  {fmtNum(data.dataCompleteness.productionPercent)}%
                </p>
                <p className="mt-1 text-xs text-slate-600">
                  {data.dataCompleteness.productionCompleted} of{' '}
                  {data.dataCompleteness.productionTotal} Completed
                </p>
              </div>

              <div className="rounded-lg border border-emerald-200 bg-emerald-50 p-4 text-center">
                <p className="text-xs font-semibold uppercase tracking-wide text-slate-600">
                  Working Hours
                </p>
                <p className="mt-1 text-2xl font-bold text-emerald-700">
                  {fmtNum(data.dataCompleteness.workingHoursPercent)}%
                </p>
                <p className="mt-1 text-xs text-slate-600">
                  {data.dataCompleteness.workingDaysCovered} of{' '}
                  {data.dataCompleteness.workingDaysTotal} Days Covered
                </p>
              </div>

              <button
                type="button"
                onClick={() => setShowIssuesModal(true)}
                className="rounded-lg border border-red-200 bg-red-50 p-4 text-center transition hover:bg-red-100"
              >
                <p className="text-xs font-semibold uppercase tracking-wide text-slate-600">
                  Unresolved Records
                </p>
                <p className="mt-1 text-2xl font-bold text-red-700">
                  {data.dataCompleteness.unresolvedCount}
                </p>
                <p className="mt-1 text-xs text-red-700 underline">
                  Records Require Action (Lihat Detail)
                </p>
              </button>
            </div>
          </div>
        </>
      )}

      {showIssuesModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4">
          <div className="max-h-[80vh] w-full max-w-3xl overflow-hidden rounded-xl bg-white shadow-xl">
            <div className="flex items-center justify-between border-b border-slate-200 px-5 py-3">
              <h4 className="text-sm font-semibold text-slate-900">
                Unresolved Records ({data.dataCompleteness.unresolvedCount})
              </h4>
              <button
                type="button"
                onClick={() => setShowIssuesModal(false)}
                className="rounded p-1 text-slate-500 hover:bg-slate-100"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
            <div className="max-h-[65vh] overflow-y-auto p-4">
              {unresolvedIssues.length === 0 ? (
                <p className="text-xs text-slate-500">
                  Tidak ada error validasi.
                </p>
              ) : (
                <table className="w-full text-left text-xs">
                  <thead className="border-b border-slate-200 bg-slate-50 text-slate-600">
                    <tr>
                      <th className="px-2 py-1.5">Order / Batch</th>
                      <th className="px-2 py-1.5">Work Center</th>
                      <th className="px-2 py-1.5">Field</th>
                      <th className="px-2 py-1.5">Code</th>
                      <th className="px-2 py-1.5">Message</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-100">
                    {unresolvedIssues.map((iss) => (
                      <tr
                        key={`${iss.productionOrder}-${iss.productionBatch}-${iss.workCenter}-${iss.field}-${iss.code}-${iss.scheduleDate}`}
                      >
                        <td className="px-2 py-1.5 font-medium">
                          {iss.productionOrder || '—'} /{' '}
                          {iss.productionBatch || '—'}
                        </td>
                        <td className="px-2 py-1.5">{iss.workCenter || '—'}</td>
                        <td className="px-2 py-1.5">{iss.field}</td>
                        <td className="px-2 py-1.5">
                          <span className="rounded bg-red-100 px-1.5 py-0.5 font-semibold text-red-700">
                            {iss.code}
                          </span>
                        </td>
                        <td className="px-2 py-1.5 text-slate-600">
                          {iss.message}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
            </div>
          </div>
        </div>
      )}
    </section>
  )
}

function KpiCard({
  title,
  value,
  subtitle,
  accent = 'slate',
}: {
  title: string
  value: string
  subtitle: string
  accent?: 'slate' | 'emerald' | 'amber' | 'red'
}) {
  const accentMap = {
    slate: 'border-slate-200 bg-slate-50/70',
    emerald: 'border-emerald-200 bg-emerald-50/60',
    amber: 'border-amber-200 bg-amber-50/60',
    red: 'border-red-200 bg-red-50/60',
  }
  return (
    <div className={`rounded-lg border p-3.5 ${accentMap[accent]}`}>
      <p className="text-[11px] font-semibold uppercase tracking-wide text-slate-500">
        {title}
      </p>
      <p className="mt-1 text-lg font-bold text-slate-900">{value}</p>
      <p className="mt-0.5 text-[11px] text-slate-500">{subtitle}</p>
    </div>
  )
}
