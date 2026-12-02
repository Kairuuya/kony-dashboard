import { Download } from 'lucide-react'
import { DashboardFilters } from '../dashboard/components/dashboard-filters'
import { getReportExportUrl } from '../production/api'
import { useProductionFilters } from '../production/use-production-filters'

export function ReportsPage() {
  const { filters, updateFilters, clearFilters } = useProductionFilters()
  const exportUrl = getReportExportUrl(filters)

  return (
    <div className="space-y-5">
      <div>
        <h1 className="text-lg font-semibold text-slate-900">
          Production Reports (.xlsx)
        </h1>
        <p className="mt-1 text-xs text-slate-500">
          Export filtered production orders in the 12-column AX source table
          format.
        </p>
      </div>

      <DashboardFilters
        filters={filters}
        maxScheduleDate={null}
        onChange={updateFilters}
        onReset={clearFilters}
      />

      <div className="rounded-lg border border-slate-200 bg-white p-6 space-y-4">
        <div className="text-xs text-slate-700 space-y-1">
          <p className="font-medium text-slate-900">Export Scope & Notice</p>
          <p>
            Exports rows matching the filters above from the latest applied
            snapshot (or selected snapshot). Identifiers remain text, and{' '}
            <span className="font-medium">
              Quantity carries no physical unit until confirmed
            </span>
            .
          </p>
        </div>

        <a
          href={exportUrl}
          className="inline-flex items-center gap-2 rounded-md bg-slate-900 px-4 py-2 text-sm font-medium text-white hover:bg-slate-800"
        >
          <Download className="h-4 w-4" />
          <span>Download Filtered Excel (.xlsx)</span>
        </a>
      </div>
    </div>
  )
}
