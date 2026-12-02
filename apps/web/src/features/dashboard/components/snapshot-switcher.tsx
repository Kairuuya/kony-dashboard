import { useQuery } from '@tanstack/react-query'
import { Calendar, Database, GitCompareArrows } from 'lucide-react'
import { InfoTooltip } from '../../../components/ui/info-tooltip'
import { listImportBatches } from '../../imports/api'
import type { DashboardSummary } from '../../production/types'

interface SnapshotSwitcherProps {
  snapshotId: string
  compareWith: string
  summary?: DashboardSummary
  onChangeSnapshot: (snapshotId: string) => void
  onChangeCompareWith: (compareWith: string) => void
}

export function SnapshotSwitcher({
  snapshotId,
  compareWith,
  summary,
  onChangeSnapshot,
  onChangeCompareWith,
}: SnapshotSwitcherProps) {
  const batchesQuery = useQuery({
    queryKey: ['imports', 'switcher'],
    queryFn: () => listImportBatches(1, 50),
    staleTime: 30_000,
  })

  const viewableBatches =
    batchesQuery.data?.items.filter((b) =>
      ['applied', 'ready_for_review', 'superseded'].includes(b.state),
    ) ?? []

  return (
    <div className="rounded-xl border border-slate-200/90 bg-white p-4 shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div className="flex flex-wrap items-center gap-4">
          <div>
            <label
              htmlFor="snapshot-select"
              className="flex items-center gap-1.5 text-xs font-medium text-slate-600"
            >
              <Database className="h-3.5 w-3.5 text-blue-600" />
              <span>Active Snapshot / File</span>
              <InfoTooltip
                label="About Active Snapshot"
                text="Switch between the synced latest snapshot or preview any uploaded Excel batch without changing live data."
              />
            </label>
            <select
              id="snapshot-select"
              value={snapshotId}
              onChange={(e) => onChangeSnapshot(e.target.value)}
              className="mt-1.5 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-900 transition focus:border-blue-600 focus:outline-none"
            >
              <option value="">Latest Applied Snapshot (Synced)</option>
              {viewableBatches.map((b) => (
                <option key={b.id} value={b.id}>
                  {b.originalFilename} ({b.state} ·{' '}
                  {new Date(b.uploadedAt).toLocaleDateString()})
                </option>
              ))}
            </select>
          </div>

          <div>
            <label
              htmlFor="compare-select"
              className="flex items-center gap-1.5 text-xs font-medium text-slate-600"
            >
              <GitCompareArrows className="h-3.5 w-3.5 text-slate-500" />
              <span>Compare With File</span>
              <InfoTooltip
                label="About Compare Mode"
                text="Compare order counts, total quantity, and added/removed orders between two different Excel snapshots."
              />
            </label>
            <select
              id="compare-select"
              value={compareWith}
              onChange={(e) => onChangeCompareWith(e.target.value)}
              className="mt-1.5 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs text-slate-800 transition focus:border-blue-600 focus:outline-none"
            >
              <option value="">Off (Single Snapshot View)</option>
              {viewableBatches.map((b) => (
                <option key={b.id} value={b.id}>
                  {b.originalFilename} ({b.state} ·{' '}
                  {new Date(b.uploadedAt).toLocaleDateString()})
                </option>
              ))}
            </select>
          </div>
        </div>

        <div className="space-y-1 text-left text-xs text-slate-500 sm:text-right">
          <p>
            Latest applied:{' '}
            <span className="font-medium text-slate-800">
              {summary?.latestAppliedAt
                ? new Date(summary.latestAppliedAt).toLocaleString()
                : 'No snapshot applied yet'}
            </span>
          </p>
          {summary?.minScheduleDate && summary?.maxScheduleDate && (
            <p className="inline-flex items-center gap-1.5 tabular-nums text-slate-500 sm:justify-end">
              <Calendar className="h-3.5 w-3.5 text-slate-400" />
              <span>
                {summary.minScheduleDate} → {summary.maxScheduleDate}
              </span>
            </p>
          )}
        </div>
      </div>

      {summary?.activeSnapshotState === 'ready_for_review' && (
        <div className="mt-3.5 rounded-lg border border-amber-300/80 bg-amber-50 px-3.5 py-2 text-xs text-amber-900">
          Previewing unapplied file{' '}
          <span className="font-semibold">
            {summary.activeSnapshotFilename}
          </span>
          . Production records have not been updated yet.
        </div>
      )}
    </div>
  )
}
