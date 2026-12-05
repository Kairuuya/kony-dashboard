import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import {
  AutocompleteInput,
  type AutocompleteOption,
} from '../../components/ui/autocomplete-input'
import { PaginationBar } from '../../components/ui/pagination-bar'
import { ErrorBanner, TableSkeleton } from '../../components/ui/query-states'
import { useDebouncedValue } from '../../hooks/use-debounced-value'
import { fetchItems } from '../production/api'
import { useProductionFilters } from '../production/use-production-filters'

export function ItemsPage() {
  const { filters, updateFilters } = useProductionFilters()
  const [page, setPage] = useState(1)
  const [numDraft, setNumDraft] = useState(filters.itemNumber)
  const [nameDraft, setNameDraft] = useState(filters.itemName)

  const debouncedNum = useDebouncedValue(numDraft.trim(), 180)
  const debouncedName = useDebouncedValue(nameDraft.trim(), 180)

  const numSuggestQuery = useQuery({
    queryKey: ['items', 'suggest', 'num', filters.snapshotId, debouncedNum],
    queryFn: () =>
      fetchItems({ ...filters, itemNumber: debouncedNum, itemName: '' }, 1, 8),
    enabled: debouncedNum.length >= 2,
    staleTime: 15_000,
  })

  const nameSuggestQuery = useQuery({
    queryKey: ['items', 'suggest', 'name', filters.snapshotId, debouncedName],
    queryFn: () =>
      fetchItems({ ...filters, itemName: debouncedName, itemNumber: '' }, 1, 8),
    enabled: debouncedName.length >= 2,
    staleTime: 15_000,
  })

  const numOptions: AutocompleteOption[] = useMemo(() => {
    if (debouncedNum.length < 2) return []
    return (numSuggestQuery.data?.data ?? []).map((i) => ({
      value: i.itemNumber,
      subtitle: i.itemName,
      badge: `${i.orderCount} orders`,
    }))
  }, [debouncedNum, numSuggestQuery.data])

  const nameOptions: AutocompleteOption[] = useMemo(() => {
    if (debouncedName.length < 2) return []
    const seen = new Set<string>()
    const out: AutocompleteOption[] = []
    for (const i of nameSuggestQuery.data?.data ?? []) {
      if (!seen.has(i.itemName)) {
        seen.add(i.itemName)
        out.push({
          value: i.itemName,
          subtitle: i.itemNumber,
          badge: `${i.orderCount} orders`,
        })
      }
    }
    return out
  }, [debouncedName, nameSuggestQuery.data])

  const query = useQuery({
    queryKey: ['items', filters, page],
    queryFn: () => fetchItems(filters, page, 25),
    placeholderData: keepPreviousData,
  })

  const items = query.data?.data ?? []
  const pagination = query.data?.meta.pagination

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight text-slate-900">
            Products & Items
          </h1>
          <p className="mt-0.5 text-xs text-slate-500">
            Grouped by Item number preserving Item name separately from order
            Text.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <AutocompleteInput
            type="search"
            ariaLabel="Search Item number"
            value={filters.itemNumber}
            placeholder="Search Item number..."
            options={numOptions}
            isLoading={numSuggestQuery.isFetching}
            dropdownClassName="w-72"
            onDraftChange={setNumDraft}
            onCommit={(val) => {
              setPage(1)
              updateFilters({ itemNumber: val })
            }}
          />
          <AutocompleteInput
            type="search"
            ariaLabel="Search Item name"
            value={filters.itemName}
            placeholder="Search Item name..."
            options={nameOptions}
            isLoading={nameSuggestQuery.isFetching}
            dropdownClassName="w-80"
            onDraftChange={setNameDraft}
            onCommit={(val) => {
              setPage(1)
              updateFilters({ itemName: val })
            }}
          />
          {(filters.itemNumber || filters.itemName) && (
            <button
              type="button"
              onClick={() => {
                setNumDraft('')
                setNameDraft('')
                setPage(1)
                updateFilters({ itemNumber: '', itemName: '' })
              }}
              className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
            >
              Clear
            </button>
          )}
        </div>
      </div>

      {query.isError && (
        <ErrorBanner
          message="Failed to load items."
          onRetry={() => void query.refetch()}
        />
      )}

      <div className="overflow-x-auto rounded-xl border border-slate-200/90 bg-white shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
        <table className="w-full text-left text-xs">
          <thead className="border-b border-slate-200 bg-slate-50/90 text-slate-500">
            <tr>
              <th className="px-4 py-3 font-semibold">Item number</th>
              <th className="px-4 py-3 font-semibold">Item name</th>
              <th className="px-4 py-3 text-right font-semibold">Orders</th>
              <th className="px-4 py-3 text-right font-semibold">Quantity</th>
              <th className="px-4 py-3 text-right font-semibold">Actions</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {query.isLoading && <TableSkeleton rows={6} colSpan={5} />}
            {!query.isLoading && !query.isError && items.length === 0 && (
              <tr>
                <td
                  colSpan={5}
                  className="px-4 py-10 text-center text-slate-500"
                >
                  <p>No items match the active filters.</p>
                  <button
                    type="button"
                    onClick={() => {
                      setNumDraft('')
                      setNameDraft('')
                      setPage(1)
                      updateFilters({ itemNumber: '', itemName: '' })
                    }}
                    className="mt-3 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 transition hover:bg-slate-50"
                  >
                    Clear search
                  </button>
                </td>
              </tr>
            )}
            {items.map((item) => (
              <tr
                key={item.itemNumber}
                className="transition-colors hover:bg-slate-50/80"
              >
                <td className="px-4 py-2.5 font-mono font-medium text-slate-900">
                  {item.itemNumber}
                </td>
                <td className="px-4 py-2.5 text-slate-700">{item.itemName}</td>
                <td className="px-4 py-2.5 text-right tabular-nums">
                  {item.orderCount.toLocaleString()}
                </td>
                <td className="px-4 py-2.5 text-right tabular-nums font-medium">
                  {Number(item.quantitySum).toLocaleString()}
                </td>
                <td className="px-4 py-2.5 text-right">
                  <Link
                    to={`/orders?itemNumber=${encodeURIComponent(item.itemNumber)}`}
                    className="font-medium text-blue-600 hover:text-blue-800 hover:underline"
                  >
                    Filter orders
                  </Link>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {pagination && pagination.totalPages > 1 && (
        <PaginationBar
          page={page}
          totalPages={pagination.totalPages}
          totalItems={pagination.totalItems}
          isFetching={query.isFetching}
          onPageChange={setPage}
        />
      )}
    </div>
  )
}
