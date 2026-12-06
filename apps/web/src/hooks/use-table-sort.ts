import { useState } from 'react'

type SortValue = string | number | null | undefined
export type SortDirection = 'ascending' | 'descending'
export interface TableSortRule {
  label: string
  direction: SortDirection
}

export interface SortColumn<T> {
  label: string
  value: (row: T) => SortValue
  numeric?: boolean
  title?: string
}

const collator = new Intl.Collator('id-ID', {
  numeric: true,
  sensitivity: 'base',
})

function isEmpty(value: SortValue): value is null | undefined | '' {
  return (
    value == null ||
    value === '' ||
    (typeof value === 'number' && !Number.isFinite(value))
  )
}

function compareValues(a: SortValue, b: SortValue, direction: SortDirection) {
  if (isEmpty(a)) return isEmpty(b) ? 0 : 1
  if (isEmpty(b)) return -1
  const result =
    typeof a === 'number' && typeof b === 'number'
      ? a - b
      : collator.compare(String(a), String(b))
  return direction === 'ascending' ? result : -result
}

export function useTableSort<T>(
  items: readonly T[],
  columns: readonly SortColumn<T>[],
) {
  const [sort, setSort] = useState<TableSortRule[]>([])
  const rules = sort.flatMap(({ label, direction }) => {
    const column = columns.find((candidate) => candidate.label === label)
    return column ? [{ value: column.value, direction }] : []
  })
  const rows = rules.length
    ? items
        .map((row) => ({ row, values: rules.map(({ value }) => value(row)) }))
        .sort(({ values: a }, { values: b }) => {
          for (const [index, { direction }] of rules.entries()) {
            const result = compareValues(a[index], b[index], direction)
            if (result !== 0) return result
          }
          return 0
        })
        .map(({ row }) => row)
    : items

  return {
    rows,
    key: JSON.stringify(sort),
    sort,
    toggle: (label: string) =>
      setSort((current) => {
        const rule = current.find((entry) => entry.label === label)
        if (!rule) return [...current, { label, direction: 'ascending' }]
        if (rule.direction === 'descending') {
          return current.filter((entry) => entry.label !== label)
        }
        return current.map((entry) =>
          entry.label === label ? { ...entry, direction: 'descending' } : entry,
        )
      }),
  }
}
