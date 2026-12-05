import { keepPreviousData, useQuery } from '@tanstack/react-query'
import {
  createColumnHelper,
  flexRender,
  getCoreRowModel,
  useReactTable,
} from '@tanstack/react-table'
import { ArrowDown, ArrowUp, ArrowUpDown } from 'lucide-react'
import { useMemo } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { InfoTooltip } from '../../components/ui/info-tooltip'
import { ErrorBanner, TableSkeleton } from '../../components/ui/query-states'
import { DashboardFilters } from '../dashboard/components/dashboard-filters'
import { fetchProductionOrders } from '../production/api'
import type { ProductionOrder, SnapshotScope } from '../production/types'
import { useProductionFilters } from '../production/use-production-filters'
import { ProductionAutocomplete } from './components/production-autocomplete'

const columnHelper = createColumnHelper<ProductionOrder>()

const STATUS_BADGE_CLASSES: Record<string, { bg: string; dot: string }> = {
  Ended: {
    bg: 'bg-emerald-50 text-emerald-800 border-emerald-200',
    dot: 'bg-emerald-500',
  },
  Estimated: {
    bg: 'bg-sky-50 text-sky-800 border-sky-200',
    dot: 'bg-sky-500',
  },
  Created: {
    bg: 'bg-amber-50 text-amber-800 border-amber-200',
    dot: 'bg-amber-500',
  },
  'Reported as finished': {
    bg: 'bg-indigo-50 text-indigo-800 border-indigo-200',
    dot: 'bg-indigo-500',
  },
}

const SORTABLE_COLUMN_MAP: Record<string, string> = {
  productionCode: 'productionCode',
  itemNumber: 'itemNumber',
  quantity: 'quantity',
  status: 'status',
  effectiveWorkCenter: 'workCenter',
  moduleId: 'moduleId',
  productionBatch: 'batch',
  scheduleDate: 'scheduleDate',
}

export function OrdersPage() {
  const navigate = useNavigate()
  const { filters, updateFilters, clearFilters } = useProductionFilters()
  const [searchParams, setSearchParams] = useSearchParams()

  const rawPage = Number(searchParams.get('page') ?? '1')
  const page = Number.isFinite(rawPage) && rawPage > 0 ? rawPage : 1
  const rawPageSize = Number(searchParams.get('pageSize') ?? '25')
  const pageSize = [25, 50, 100].includes(rawPageSize) ? rawPageSize : 25
  const sortBy = searchParams.get('sortBy') || 'scheduleDate'
  const sortDir: 'ASC' | 'DESC' =
    searchParams.get('sortDir') === 'ASC' ? 'ASC' : 'DESC'

  function setTableQuery(patch: {
    page?: number
    pageSize?: number
    sortBy?: string
    sortDir?: 'ASC' | 'DESC'
  }) {
    setSearchParams(
      (prev) => {
        const next = new URLSearchParams(prev)
        const nextPage = patch.page ?? page
        const nextSize = patch.pageSize ?? pageSize
        const nextSortBy = patch.sortBy ?? sortBy
        const nextSortDir = patch.sortDir ?? sortDir

        if (nextPage > 1) next.set('page', String(nextPage))
        else next.delete('page')

        if (nextSize !== 25) next.set('pageSize', String(nextSize))
        else next.delete('pageSize')

        if (nextSortBy !== 'scheduleDate') next.set('sortBy', nextSortBy)
        else next.delete('sortBy')

        if (nextSortDir !== 'DESC') next.set('sortDir', nextSortDir)
        else next.delete('sortDir')

        return next
      },
      { replace: true },
    )
  }

  const ordersQuery = useQuery({
    queryKey: ['orders', filters, page, pageSize, sortBy, sortDir],
    queryFn: () =>
      fetchProductionOrders(filters, page, pageSize, sortBy, sortDir),
    placeholderData: keepPreviousData,
  })

  function handleSort(backendSortKey: string) {
    if (sortBy === backendSortKey) {
      setTableQuery({
        page: 1,
        sortDir: sortDir === 'DESC' ? 'ASC' : 'DESC',
      })
    } else {
      setTableQuery({ page: 1, sortBy: backendSortKey, sortDir: 'DESC' })
    }
  }

  const columns = useMemo(
    () => [
      columnHelper.accessor('productionCode', {
        header: 'Production',
        cell: (info) => (
          <Link
            to={`/orders/${encodeURIComponent(info.getValue())}`}
            onClick={(e) => e.stopPropagation()}
            className="font-mono font-medium text-blue-700 hover:text-blue-900 hover:underline"
          >
            {info.getValue()}
          </Link>
        ),
      }),
      columnHelper.accessor('itemNumber', {
        header: 'Item number',
        cell: (info) => (
          <span className="font-mono text-slate-700">{info.getValue()}</span>
        ),
      }),
      columnHelper.accessor('itemName', {
        header: 'Item name',
        cell: (info) => {
          const val = info.getValue()
          return (
            <span
              title={val}
              className="block max-w-[260px] truncate text-slate-800"
            >
              {val}
            </span>
          )
        },
      }),
      columnHelper.accessor('quantity', {
        header: 'Quantity',
        cell: (info) => (
          <span className="tabular-nums font-medium text-slate-900">
            {Number(info.getValue()).toLocaleString()}
          </span>
        ),
      }),
      columnHelper.accessor('status', {
        header: 'Status',
        cell: (info) => {
          const val = info.getValue()
          const badge = STATUS_BADGE_CLASSES[val] ?? {
            bg: 'bg-slate-100 text-slate-700 border-slate-200',
            dot: 'bg-slate-400',
          }
          return (
            <span
              className={`inline-flex items-center gap-1.5 rounded-full border px-2 py-0.5 text-[11px] font-medium ${badge.bg}`}
            >
              <span className={`h-1.5 w-1.5 rounded-full ${badge.dot}`} />
              <span>{val}</span>
            </span>
          )
        },
      }),
      columnHelper.accessor('remainStatus', {
        header: 'Remain status',
        cell: (info) => info.getValue() ?? '—',
      }),
      columnHelper.accessor('effectiveWorkCenter', {
        header: 'Work center',
        cell: (info) => {
          const val = info.getValue()
          return (
            <span title={val} className="block max-w-[160px] truncate">
              {val}
            </span>
          )
        },
      }),
      columnHelper.accessor('moduleId', {
        header: 'ModuleID',
        cell: (info) => info.getValue() ?? '—',
      }),
      columnHelper.accessor('productionBatch', {
        header: 'Batch',
        cell: (info) => <span className="font-mono">{info.getValue()}</span>,
      }),
      columnHelper.accessor('scheduleDate', {
        header: 'Schedule date',
        cell: (info) => (
          <span className="tabular-nums text-slate-700">{info.getValue()}</span>
        ),
      }),
    ],
    [],
  )

  const tableData = ordersQuery.data?.data ?? []
  const pagination = ordersQuery.data?.meta.pagination

  // eslint-disable-next-line react-hooks/incompatible-library
  const table = useReactTable({
    data: tableData,
    columns,
    getCoreRowModel: getCoreRowModel(),
    manualPagination: true,
    manualSorting: true,
    pageCount: pagination?.totalPages ?? 0,
  })

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight text-slate-900">
            Production Orders
          </h1>
          <p className="mt-0.5 text-xs text-slate-500">
            Click column headers to sort · Quantity (unit not supplied).
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2.5">
          <ProductionAutocomplete
            value={filters.production}
            filters={filters}
            onCommit={(val) => updateFilters({ production: val })}
          />

          <div className="flex items-center gap-1.5">
            <select
              aria-label="Snapshot scope"
              value={filters.snapshotScope}
              onChange={(e) => {
                updateFilters({
                  snapshotScope: e.target.value as SnapshotScope,
                })
              }}
              className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-800 transition focus:border-blue-600 focus:outline-none"
            >
              <option value="latest">Latest Snapshot Only</option>
              <option value="missing">Missing From Latest</option>
              <option value="all">All (Including Missing)</option>
            </select>
            <InfoTooltip
              label="About Snapshot Scope"
              text="Latest Snapshot Only shows active orders from the newest applied file. Missing From Latest shows older orders absent in the latest file."
            />
          </div>
        </div>
      </div>

      <DashboardFilters
        filters={filters}
        maxScheduleDate={null}
        onChange={(patch) => updateFilters(patch)}
        onReset={clearFilters}
      />

      {ordersQuery.isError && (
        <ErrorBanner
          message="Failed to load production orders."
          onRetry={() => void ordersQuery.refetch()}
        />
      )}

      <div className="max-h-[70vh] overflow-auto rounded-xl border border-slate-200/90 bg-white shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
        <table className="w-full text-left text-xs">
          <thead className="sticky top-0 z-20 border-b border-slate-200 bg-slate-50/95 text-slate-600 backdrop-blur-xs">
            {table.getHeaderGroups().map((hg) => (
              <tr key={hg.id}>
                {hg.headers.map((header, colIdx) => {
                  const backendKey = SORTABLE_COLUMN_MAP[header.column.id]
                  const isSorted = Boolean(backendKey && sortBy === backendKey)
                  const ariaSort:
                    | 'ascending'
                    | 'descending'
                    | 'none'
                    | undefined = backendKey
                    ? isSorted
                      ? sortDir === 'ASC'
                        ? 'ascending'
                        : 'descending'
                      : 'none'
                    : undefined

                  return (
                    <th
                      key={header.id}
                      aria-sort={ariaSort}
                      className={[
                        'px-3.5 py-3 font-semibold whitespace-nowrap',
                        colIdx === 0
                          ? 'sticky left-0 z-30 bg-slate-50/95 shadow-[1px_0_0_#e2e8f0]'
                          : '',
                      ].join(' ')}
                    >
                      {backendKey ? (
                        <button
                          type="button"
                          onClick={() => handleSort(backendKey)}
                          className={[
                            'inline-flex items-center gap-1 transition hover:text-slate-900',
                            isSorted ? 'text-blue-700' : 'text-slate-600',
                          ].join(' ')}
                        >
                          <span>
                            {flexRender(
                              header.column.columnDef.header,
                              header.getContext(),
                            )}
                          </span>
                          {isSorted ? (
                            sortDir === 'ASC' ? (
                              <ArrowUp className="h-3.5 w-3.5" />
                            ) : (
                              <ArrowDown className="h-3.5 w-3.5" />
                            )
                          ) : (
                            <ArrowUpDown className="h-3 w-3 opacity-45" />
                          )}
                        </button>
                      ) : (
                        flexRender(
                          header.column.columnDef.header,
                          header.getContext(),
                        )
                      )}
                    </th>
                  )
                })}
              </tr>
            ))}
          </thead>
          <tbody className="divide-y divide-slate-100">
            {ordersQuery.isLoading && (
              <TableSkeleton rows={6} colSpan={columns.length} />
            )}
            {!ordersQuery.isLoading &&
              !ordersQuery.isError &&
              tableData.length === 0 && (
                <tr>
                  <td
                    colSpan={columns.length}
                    className="px-4 py-10 text-center text-slate-500"
                  >
                    <p>No production orders match the active filters.</p>
                    <button
                      type="button"
                      onClick={clearFilters}
                      className="mt-3 rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 transition hover:bg-slate-50"
                    >
                      Clear filters
                    </button>
                  </td>
                </tr>
              )}
            {table.getRowModel().rows.map((row) => (
              <tr
                key={row.id}
                onClick={() =>
                  navigate(
                    `/orders/${encodeURIComponent(row.original.productionCode)}`,
                  )
                }
                className="group cursor-pointer transition-colors hover:bg-slate-50/90"
              >
                {row.getVisibleCells().map((cell, colIdx) => (
                  <td
                    key={cell.id}
                    className={[
                      'px-3.5 py-2.5 whitespace-nowrap',
                      colIdx === 0
                        ? 'sticky left-0 z-10 bg-white group-hover:bg-slate-50/95 shadow-[1px_0_0_#f1f5f9]'
                        : '',
                    ].join(' ')}
                  >
                    {flexRender(cell.column.columnDef.cell, cell.getContext())}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="flex flex-wrap items-center justify-between gap-3 text-xs text-slate-600">
        <div className="flex items-center gap-2">
          <span>Rows per page:</span>
          <select
            aria-label="Page size"
            value={pageSize}
            onChange={(e) =>
              setTableQuery({ page: 1, pageSize: Number(e.target.value) })
            }
            className="rounded-lg border border-slate-300 bg-white px-2.5 py-1 transition focus:border-blue-600 focus:outline-none"
          >
            {[25, 50, 100].map((size) => (
              <option key={size} value={size}>
                {size}
              </option>
            ))}
          </select>
        </div>

        <div className="flex items-center gap-2.5">
          <span className="tabular-nums">
            Page {pagination?.page ?? 1} of{' '}
            {Math.max(1, pagination?.totalPages ?? 1)} (
            {(pagination?.totalItems ?? 0).toLocaleString()} total)
          </span>
          <button
            type="button"
            disabled={page <= 1}
            onClick={() => setTableQuery({ page: Math.max(1, page - 1) })}
            className="rounded-lg border border-slate-300 bg-white px-3 py-1 font-medium transition hover:bg-slate-50 disabled:opacity-50"
          >
            Previous
          </button>
          <button
            type="button"
            disabled={!pagination || page >= pagination.totalPages}
            onClick={() => setTableQuery({ page: page + 1 })}
            className="rounded-lg border border-slate-300 bg-white px-3 py-1 font-medium transition hover:bg-slate-50 disabled:opacity-50"
          >
            Next
          </button>
        </div>
      </div>
    </div>
  )
}
