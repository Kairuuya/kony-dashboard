import { useCallback, useMemo } from 'react'
import { useSearchParams } from 'react-router-dom'
import type { ProductionFilterState, SnapshotScope } from './types'

export function useProductionFilters() {
  const [searchParams, setSearchParams] = useSearchParams()

  const filters: ProductionFilterState = useMemo(() => {
    const rawScope = searchParams.get('snapshotScope')
    const snapshotScope: SnapshotScope =
      rawScope === 'missing' || rawScope === 'all' ? rawScope : 'latest'

    return {
      snapshotId: searchParams.get('snapshotId') ?? '',
      compareWith: searchParams.get('compareWith') ?? '',
      snapshotScope,
      from: searchParams.get('from') ?? '',
      to: searchParams.get('to') ?? '',
      status: searchParams.get('status') ?? '',
      remainStatus: searchParams.get('remainStatus') ?? '',
      workCenter: searchParams.get('workCenter') ?? '',
      moduleId: searchParams.get('moduleId') ?? '',
      batch: searchParams.get('batch') ?? '',
      itemNumber: searchParams.get('itemNumber') ?? '',
      itemName: searchParams.get('itemName') ?? '',
      production: searchParams.get('production') ?? '',
      activeOnly: searchParams.get('activeOnly') === 'true',
    }
  }, [searchParams])

  const updateFilters = useCallback(
    (patch: Partial<ProductionFilterState>) => {
      setSearchParams(
        (prev) => {
          const next = new URLSearchParams(prev)
          const merged: ProductionFilterState = {
            ...filters,
            ...patch,
          }
          const entries: Array<[string, string]> = [
            ['snapshotId', merged.snapshotId],
            ['compareWith', merged.compareWith],
            [
              'snapshotScope',
              merged.snapshotScope === 'latest' ? '' : merged.snapshotScope,
            ],
            ['from', merged.from],
            ['to', merged.to],
            ['status', merged.status],
            ['remainStatus', merged.remainStatus],
            ['workCenter', merged.workCenter],
            ['moduleId', merged.moduleId],
            ['batch', merged.batch],
            ['itemNumber', merged.itemNumber],
            ['itemName', merged.itemName],
            ['production', merged.production],
            ['activeOnly', merged.activeOnly ? 'true' : ''],
          ]

          for (const [k, v] of entries) {
            if (v) {
              next.set(k, v)
            } else {
              next.delete(k)
            }
          }
          next.delete('page')
          return next
        },
        { replace: true },
      )
    },
    [filters, setSearchParams],
  )

  const clearFilters = useCallback(() => {
    setSearchParams({}, { replace: true })
  }, [setSearchParams])

  return { filters, updateFilters, clearFilters }
}
