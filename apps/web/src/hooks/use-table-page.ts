import { useState } from 'react'

export function useTablePage<T>(
  items: readonly T[],
  filterKey: string,
  pageSize = 25,
) {
  const [selection, setSelection] = useState({ filterKey, page: 1 })
  const totalPages = Math.max(1, Math.ceil(items.length / pageSize))
  const page =
    selection.filterKey === filterKey ? Math.min(selection.page, totalPages) : 1
  if (selection.filterKey !== filterKey || selection.page !== page) {
    setSelection({ filterKey, page })
  }
  return {
    rows: items.slice((page - 1) * pageSize, page * pageSize),
    pagination: {
      page,
      totalPages,
      totalItems: items.length,
      onPageChange: (next: number) => setSelection({ filterKey, page: next }),
    },
  }
}
