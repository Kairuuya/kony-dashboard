import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { fetchDashboardSummary } from '../production/api'
import { useProductionFilters } from '../production/use-production-filters'
import { AxDashboardSection } from './components/ax-dashboard-section'
import { SnapshotSwitcher } from './components/snapshot-switcher'

export function DashboardPage() {
  const { filters, updateFilters } = useProductionFilters()

  const summaryQuery = useQuery({
    queryKey: ['dashboard-summary', filters.snapshotId ?? ''],
    queryFn: () => fetchDashboardSummary(filters),
    placeholderData: keepPreviousData,
  })

  const summary = summaryQuery.data

  return (
    <div className="space-y-6">
      <SnapshotSwitcher
        snapshotId={filters.snapshotId}
        compareWith={filters.compareWith}
        summary={summary}
        onChangeSnapshot={(snapshotId) => updateFilters({ snapshotId })}
        onChangeCompareWith={(compareWith) => updateFilters({ compareWith })}
      />

      <AxDashboardSection snapshotId={filters.snapshotId} />
    </div>
  )
}
