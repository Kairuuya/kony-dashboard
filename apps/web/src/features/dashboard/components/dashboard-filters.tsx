import { useQuery } from '@tanstack/react-query'
import { ChevronDown, RotateCcw, SlidersHorizontal, X } from 'lucide-react'
import { useMemo, useState } from 'react'
import {
  AutocompleteInput,
  type AutocompleteOption,
} from '../../../components/ui/autocomplete-input'
import { InfoTooltip } from '../../../components/ui/info-tooltip'
import { useDebouncedValue } from '../../../hooks/use-debounced-value'
import {
  fetchBatchDistribution,
  fetchItems,
  fetchModuleDistribution,
  fetchWorkCenterDistribution,
} from '../../production/api'
import type { ProductionFilterState } from '../../production/types'

interface DashboardFiltersProps {
  filters: ProductionFilterState
  maxScheduleDate: string | null
  onChange: (patch: Partial<ProductionFilterState>) => void
  onReset: () => void
}

function shiftDays(isoDate: string, days: number): string {
  const date = new Date(`${isoDate}T00:00:00Z`)
  if (Number.isNaN(date.getTime())) {
    return ''
  }
  date.setUTCDate(date.getUTCDate() + days)
  return date.toISOString().slice(0, 10)
}

export function DashboardFilters({
  filters,
  maxScheduleDate,
  onChange,
  onReset,
}: DashboardFiltersProps) {
  const hasAdvancedActive = Boolean(
    filters.workCenter ||
      filters.remainStatus ||
      filters.moduleId ||
      filters.batch ||
      filters.from ||
      filters.to,
  )
  const [showAdvanced, setShowAdvanced] = useState(hasAdvancedActive)
  const [itemNameDraft, setItemNameDraft] = useState(filters.itemName)
  const [itemNumDraft, setItemNumDraft] = useState(filters.itemNumber)
  const [wcDraft, setWcDraft] = useState(filters.workCenter)
  const [modDraft, setModDraft] = useState(filters.moduleId)
  const [batchDraft, setBatchDraft] = useState(filters.batch)

  const debouncedItemName = useDebouncedValue(itemNameDraft.trim(), 180)
  const debouncedItemNum = useDebouncedValue(itemNumDraft.trim(), 180)

  const itemNameSuggestQuery = useQuery({
    queryKey: ['suggest', 'itemName', filters.snapshotId, debouncedItemName],
    queryFn: () =>
      fetchItems(
        { ...filters, itemName: debouncedItemName, itemNumber: '' },
        1,
        8,
      ),
    enabled: debouncedItemName.length >= 2,
    staleTime: 15_000,
  })

  const itemNumSuggestQuery = useQuery({
    queryKey: ['suggest', 'itemNumber', filters.snapshotId, debouncedItemNum],
    queryFn: () =>
      fetchItems(
        { ...filters, itemNumber: debouncedItemNum, itemName: '' },
        1,
        8,
      ),
    enabled: debouncedItemNum.length >= 2,
    staleTime: 15_000,
  })

  const wcSuggestQuery = useQuery({
    queryKey: [
      'suggest',
      'workCenters',
      filters.snapshotId,
      filters.snapshotScope,
    ],
    queryFn: () =>
      fetchWorkCenterDistribution({ ...filters, workCenter: '' }, 100),
    enabled: showAdvanced,
    staleTime: 60_000,
  })

  const modSuggestQuery = useQuery({
    queryKey: ['suggest', 'modules', filters.snapshotId, filters.snapshotScope],
    queryFn: () => fetchModuleDistribution({ ...filters, moduleId: '' }),
    enabled: showAdvanced,
    staleTime: 60_000,
  })

  const batchSuggestQuery = useQuery({
    queryKey: ['suggest', 'batches', filters.snapshotId, filters.snapshotScope],
    queryFn: () => fetchBatchDistribution({ ...filters, batch: '' }),
    enabled: showAdvanced,
    staleTime: 60_000,
  })

  const itemNameOptions: AutocompleteOption[] = useMemo(() => {
    if (debouncedItemName.length < 2) return []
    const seen = new Set<string>()
    const out: AutocompleteOption[] = []
    for (const item of itemNameSuggestQuery.data?.data ?? []) {
      if (!seen.has(item.itemName)) {
        seen.add(item.itemName)
        out.push({
          value: item.itemName,
          subtitle: item.itemNumber,
          badge: `${item.orderCount} orders`,
        })
      }
    }
    return out
  }, [debouncedItemName, itemNameSuggestQuery.data])

  const itemNumOptions: AutocompleteOption[] = useMemo(() => {
    if (debouncedItemNum.length < 2) return []
    return (itemNumSuggestQuery.data?.data ?? []).map((item) => ({
      value: item.itemNumber,
      subtitle: item.itemName,
      badge: `${item.orderCount} orders`,
    }))
  }, [debouncedItemNum, itemNumSuggestQuery.data])

  const wcOptions: AutocompleteOption[] = useMemo(() => {
    const q = wcDraft.trim().toLowerCase()
    if (q.length < 2) return []
    return (wcSuggestQuery.data?.data ?? [])
      .filter((c) => c.label.toLowerCase().includes(q))
      .slice(0, 8)
      .map((c) => ({
        value: c.label,
        badge: `${c.orderCount} orders`,
      }))
  }, [wcDraft, wcSuggestQuery.data])

  const modOptions: AutocompleteOption[] = useMemo(() => {
    const q = modDraft.trim().toLowerCase()
    if (q.length < 2) return []
    return (modSuggestQuery.data?.data ?? [])
      .filter((c) => c.label.toLowerCase().includes(q))
      .slice(0, 8)
      .map((c) => ({
        value: c.label,
        badge: `${c.orderCount} orders`,
      }))
  }, [modDraft, modSuggestQuery.data])

  const batchOptions: AutocompleteOption[] = useMemo(() => {
    const q = batchDraft.trim().toLowerCase()
    if (q.length < 2) return []
    return (batchSuggestQuery.data?.data ?? [])
      .filter((c) => c.label.toLowerCase().includes(q))
      .slice(0, 8)
      .map((c) => ({
        value: c.label,
        badge: `${c.orderCount} orders`,
      }))
  }, [batchDraft, batchSuggestQuery.data])

  function handleResetAll() {
    setItemNameDraft('')
    setItemNumDraft('')
    setWcDraft('')
    setModDraft('')
    setBatchDraft('')
    onReset()
  }

  function applyRecentWindow(days: number) {
    if (!maxScheduleDate) {
      return
    }
    onChange({
      from: shiftDays(maxScheduleDate, -days),
      to: maxScheduleDate,
    })
  }

  const advancedCount = [
    filters.workCenter,
    filters.remainStatus,
    filters.moduleId,
    filters.batch,
    filters.from,
    filters.to,
  ].filter(Boolean).length

  const activeChips: Array<{
    key: string
    label: string
    fieldKey?: string
    clear: () => void
  }> = []
  if (filters.activeOnly) {
    activeChips.push({
      key: 'activeOnly',
      label: 'Open / Active Only',
      clear: () => onChange({ activeOnly: false }),
    })
  }
  if (filters.production) {
    activeChips.push({
      key: 'production',
      label: `Production: ${filters.production}`,
      clear: () => onChange({ production: '' }),
    })
  }
  if (filters.itemName) {
    activeChips.push({
      key: 'itemName',
      fieldKey: 'itemName',
      label: `Item Name: ${filters.itemName}`,
      clear: () => onChange({ itemName: '' }),
    })
  }
  if (filters.itemNumber) {
    activeChips.push({
      key: 'itemNumber',
      fieldKey: 'itemNumber',
      label: `Item #: ${filters.itemNumber}`,
      clear: () => onChange({ itemNumber: '' }),
    })
  }
  if (filters.status) {
    activeChips.push({
      key: 'status',
      label: `Status: ${filters.status}`,
      clear: () => onChange({ status: '' }),
    })
  }
  if (filters.workCenter) {
    activeChips.push({
      key: 'workCenter',
      fieldKey: 'workCenter',
      label: `Work Center: ${filters.workCenter}`,
      clear: () => onChange({ workCenter: '' }),
    })
  }
  if (filters.remainStatus) {
    activeChips.push({
      key: 'remainStatus',
      label: `Remain: ${filters.remainStatus === '__MISSING__' ? 'Blank' : filters.remainStatus}`,
      clear: () => onChange({ remainStatus: '' }),
    })
  }
  if (filters.moduleId) {
    activeChips.push({
      key: 'moduleId',
      fieldKey: 'moduleId',
      label: `Module: ${filters.moduleId}`,
      clear: () => onChange({ moduleId: '' }),
    })
  }
  if (filters.batch) {
    activeChips.push({
      key: 'batch',
      fieldKey: 'batch',
      label: `Batch: ${filters.batch}`,
      clear: () => onChange({ batch: '' }),
    })
  }
  if (filters.from || filters.to) {
    activeChips.push({
      key: 'dateRange',
      label: `Date: ${filters.from || '…'} → ${filters.to || '…'}`,
      clear: () => onChange({ from: '', to: '' }),
    })
  }

  const isAllDates = !filters.from && !filters.to
  const is90d =
    Boolean(maxScheduleDate) &&
    filters.to === maxScheduleDate &&
    filters.from === shiftDays(maxScheduleDate ?? '', -90)
  const is1y =
    Boolean(maxScheduleDate) &&
    filters.to === maxScheduleDate &&
    filters.from === shiftDays(maxScheduleDate ?? '', -365)

  return (
    <div className="rounded-xl border border-slate-200/90 bg-white p-3.5 shadow-[0_1px_2px_rgba(15,23,42,0.04)] space-y-3">
      {/* Primary Single-Row Control Bar */}
      <div className="flex flex-wrap items-center gap-2.5">
        <AutocompleteInput
          id="filter-item-name"
          ariaLabel="Search Item name"
          type="search"
          value={filters.itemName}
          placeholder="Search item name..."
          showSearchIcon
          options={itemNameOptions}
          isLoading={itemNameSuggestQuery.isFetching}
          wrapperClassName="relative min-w-[200px] flex-1"
          inputClassName="w-full rounded-lg border border-slate-300 bg-white py-1.5 pl-8 pr-3 text-xs text-slate-900 placeholder:text-slate-400 transition focus:border-blue-600 focus:outline-none"
          dropdownClassName="w-80"
          onDraftChange={setItemNameDraft}
          onCommit={(val) => onChange({ itemName: val })}
        />

        <AutocompleteInput
          id="filter-item-number"
          ariaLabel="Filter Item number"
          type="search"
          value={filters.itemNumber}
          placeholder="Item number..."
          options={itemNumOptions}
          isLoading={itemNumSuggestQuery.isFetching}
          inputClassName="w-36 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs text-slate-900 placeholder:text-slate-400 transition focus:border-blue-600 focus:outline-none"
          dropdownClassName="w-72"
          onDraftChange={setItemNumDraft}
          onCommit={(val) => onChange({ itemNumber: val })}
        />

        <select
          id="filter-status"
          aria-label="Filter by Status"
          value={filters.status}
          onChange={(e) => onChange({ status: e.target.value })}
          className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 transition focus:border-blue-600 focus:outline-none"
        >
          <option value="">All statuses</option>
          <option value="Created">Created</option>
          <option value="Estimated">Estimated</option>
          <option value="Reported as finished">Reported as finished</option>
          <option value="Ended">Ended</option>
        </select>

        <button
          type="button"
          onClick={() => onChange({ activeOnly: !filters.activeOnly })}
          className={[
            'rounded-lg border px-3 py-1.5 text-xs font-medium transition active:scale-[0.98]',
            filters.activeOnly
              ? 'border-blue-600 bg-blue-600 text-white shadow-xs'
              : 'border-slate-300 bg-white text-slate-700 hover:bg-slate-50',
          ].join(' ')}
        >
          Open / Active Orders Only
        </button>

        {maxScheduleDate && (
          <div className="inline-flex rounded-lg border border-slate-200 bg-slate-100/70 p-0.5 text-xs">
            <button
              type="button"
              onClick={() => applyRecentWindow(90)}
              className={[
                'rounded-md px-2 py-1 font-medium transition',
                is90d
                  ? 'bg-[#0F172A] text-white shadow-xs'
                  : 'text-slate-600 hover:text-slate-900',
              ].join(' ')}
            >
              90d
            </button>
            <button
              type="button"
              onClick={() => applyRecentWindow(365)}
              className={[
                'rounded-md px-2 py-1 font-medium transition',
                is1y
                  ? 'bg-[#0F172A] text-white shadow-xs'
                  : 'text-slate-600 hover:text-slate-900',
              ].join(' ')}
            >
              1y
            </button>
            <button
              type="button"
              onClick={() => onChange({ from: '', to: '' })}
              className={[
                'rounded-md px-2 py-1 font-medium transition',
                isAllDates
                  ? 'bg-[#0F172A] text-white shadow-xs'
                  : 'text-slate-600 hover:text-slate-900',
              ].join(' ')}
            >
              All Dates
            </button>
          </div>
        )}

        <button
          type="button"
          onClick={() => setShowAdvanced((v) => !v)}
          aria-expanded={showAdvanced}
          className={[
            'inline-flex items-center gap-1.5 rounded-lg border px-3 py-1.5 text-xs font-medium transition',
            showAdvanced || advancedCount > 0
              ? 'border-slate-800 bg-slate-900 text-white'
              : 'border-slate-300 bg-white text-slate-700 hover:bg-slate-50',
          ].join(' ')}
        >
          <SlidersHorizontal className="h-3.5 w-3.5" />
          <span>More Filters</span>
          {advancedCount > 0 && (
            <span className="rounded-full bg-blue-500 px-1.5 py-0.2 text-[10px] font-semibold text-white">
              {advancedCount}
            </span>
          )}
          <ChevronDown
            className={[
              'h-3.5 w-3.5 transition-transform duration-150',
              showAdvanced ? 'rotate-180' : '',
            ].join(' ')}
          />
        </button>

        {activeChips.length > 0 && (
          <button
            type="button"
            onClick={handleResetAll}
            className="inline-flex items-center gap-1 rounded-lg px-2 py-1.5 text-xs font-medium text-slate-500 transition hover:bg-slate-100 hover:text-slate-900"
          >
            <RotateCcw className="h-3 w-3" />
            <span>Reset all</span>
          </button>
        )}
      </div>

      {/* Collapsible Advanced Filters */}
      {showAdvanced && (
        <div className="grid grid-cols-1 gap-3 border-t border-slate-100 pt-3 sm:grid-cols-2 lg:grid-cols-6">
          <div>
            <label
              htmlFor="filter-work-center"
              className="block text-[11px] font-medium text-slate-600"
            >
              Work Center
            </label>
            <AutocompleteInput
              id="filter-work-center"
              ariaLabel="Work Center"
              value={filters.workCenter}
              placeholder="e.g. Kony-41"
              options={wcOptions}
              isLoading={wcSuggestQuery.isFetching}
              wrapperClassName="relative mt-1"
              inputClassName="w-full rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs text-slate-900 placeholder:text-slate-400 transition focus:border-blue-600 focus:outline-none"
              dropdownClassName="w-64"
              onDraftChange={setWcDraft}
              onCommit={(val) => onChange({ workCenter: val })}
            />
          </div>

          <div>
            <label
              htmlFor="filter-remain-status"
              className="flex items-center gap-1 text-[11px] font-medium text-slate-600"
            >
              <span>Remain Status</span>
              <InfoTooltip
                label="About Remain Status"
                text="Remaining material consumption state from AX. Select (Missing / Blank) to filter orders with empty Remain status."
              />
            </label>
            <select
              id="filter-remain-status"
              value={filters.remainStatus}
              onChange={(e) => onChange({ remainStatus: e.target.value })}
              className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs text-slate-900 transition focus:border-blue-600 focus:outline-none"
            >
              <option value="">All remain statuses</option>
              <option value="Material consumption">Material consumption</option>
              <option value="__MISSING__">(Missing / Blank)</option>
            </select>
          </div>

          <div>
            <label
              htmlFor="filter-module"
              className="flex items-center gap-1 text-[11px] font-medium text-slate-600"
            >
              <span>ModuleID</span>
              <InfoTooltip
                label="About ModuleID"
                text="AX module identifier. Type __MISSING__ to view orders whose ModuleID cell was blank."
              />
            </label>
            <AutocompleteInput
              id="filter-module"
              ariaLabel="ModuleID"
              value={filters.moduleId}
              placeholder="KONY or __MISSING__"
              options={modOptions}
              isLoading={modSuggestQuery.isFetching}
              wrapperClassName="relative mt-1"
              inputClassName="w-full rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs text-slate-900 placeholder:text-slate-400 transition focus:border-blue-600 focus:outline-none"
              dropdownClassName="w-64"
              onDraftChange={setModDraft}
              onCommit={(val) => onChange({ moduleId: val })}
            />
          </div>

          <div>
            <label
              htmlFor="filter-batch"
              className="block text-[11px] font-medium text-slate-600"
            >
              Production Batch
            </label>
            <AutocompleteInput
              id="filter-batch"
              ariaLabel="Production Batch"
              value={filters.batch}
              placeholder="1, 2, 3, 4"
              options={batchOptions}
              isLoading={batchSuggestQuery.isFetching}
              wrapperClassName="relative mt-1"
              inputClassName="w-full rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs text-slate-900 placeholder:text-slate-400 transition focus:border-blue-600 focus:outline-none"
              dropdownClassName="w-64"
              onDraftChange={setBatchDraft}
              onCommit={(val) => onChange({ batch: val })}
            />
          </div>

          <div>
            <label
              htmlFor="filter-from"
              className="block text-[11px] font-medium text-slate-600"
            >
              From Date
            </label>
            <input
              id="filter-from"
              type="date"
              value={filters.from}
              onChange={(e) => onChange({ from: e.target.value })}
              className="mt-1 w-full rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs text-slate-900 transition focus:border-blue-600 focus:outline-none"
            />
          </div>

          <div>
            <label
              htmlFor="filter-to"
              className="block text-[11px] font-medium text-slate-600"
            >
              To Date
            </label>
            <input
              id="filter-to"
              type="date"
              value={filters.to}
              onChange={(e) => onChange({ to: e.target.value })}
              className="mt-1 w-full rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs text-slate-900 transition focus:border-blue-600 focus:outline-none"
            />
          </div>
        </div>
      )}

      {/* Active Filter Chips */}
      {activeChips.length > 0 && (
        <div className="flex flex-wrap items-center gap-1.5 border-t border-slate-100 pt-2.5">
          <span className="mr-1 text-[11px] font-medium text-slate-400">
            Active:
          </span>
          {activeChips.map((chip) => (
            <button
              key={chip.key}
              type="button"
              onClick={() => {
                chip.clear()
              }}
              className="inline-flex items-center gap-1 rounded-full border border-blue-200 bg-blue-50/80 px-2.5 py-0.5 text-[11px] font-medium text-blue-800 transition hover:bg-blue-100"
            >
              <span>{chip.label}</span>
              <X className="h-3 w-3 text-blue-600" />
            </button>
          ))}
        </div>
      )}
    </div>
  )
}
