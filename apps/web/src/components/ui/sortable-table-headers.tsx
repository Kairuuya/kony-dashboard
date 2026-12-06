import { ArrowDown, ArrowUp, ArrowUpDown } from 'lucide-react'
import type { TableSortRule } from '../../hooks/use-table-sort'

export function SortableTableHeaders({
  columns,
  sort,
  onSort,
  className,
}: {
  columns: readonly { label: string; numeric?: boolean; title?: string }[]
  sort: readonly TableSortRule[]
  onSort: (label: string) => void
  className?: string
}) {
  return columns.map(({ label, numeric, title }) => {
    const index = sort.findIndex((rule) => rule.label === label)
    const direction = sort[index]?.direction
    const current = direction === 'ascending' ? 'menaik' : 'menurun'
    const action =
      direction === 'descending'
        ? `Hapus urutan ${label}`
        : `Urutkan ${label} ${direction === 'ascending' ? 'menurun' : 'menaik'}`
    const Icon =
      direction === 'ascending'
        ? ArrowUp
        : direction === 'descending'
          ? ArrowDown
          : ArrowUpDown
    return (
      <th
        key={label}
        scope="col"
        aria-sort={index === 0 ? direction : undefined}
        className={`${className ?? ''} ${numeric ? 'text-right' : ''}`}
        title={title}
      >
        <button
          type="button"
          onClick={() => onSort(label)}
          title={
            direction ? `Prioritas ${index + 1}, ${current}. ${action}` : action
          }
          className={`inline-flex min-h-6 items-center gap-1 whitespace-nowrap rounded px-1 text-left hover:bg-slate-200 focus-visible:outline-2 focus-visible:outline-blue-600 ${direction ? 'text-blue-800' : ''}`}
        >
          {label}
          <Icon
            aria-hidden="true"
            className={`size-3.5 shrink-0 ${direction ? '' : 'text-slate-500'}`}
          />
          {direction && (
            <span
              aria-hidden="true"
              className="rounded bg-blue-100 px-1 text-[10px] tabular-nums text-blue-800"
            >
              {index + 1}
            </span>
          )}
        </button>
      </th>
    )
  })
}
