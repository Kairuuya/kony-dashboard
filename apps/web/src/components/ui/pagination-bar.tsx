interface PaginationBarProps {
  page: number
  totalPages: number
  totalItems: number
  isFetching?: boolean
  onPageChange: (nextPage: number) => void
}

export function PaginationBar({
  page,
  totalPages,
  totalItems,
  isFetching = false,
  onPageChange,
}: PaginationBarProps) {
  const safeTotalPages = Math.max(1, totalPages)
  return (
    <div className="flex flex-wrap items-center justify-between gap-3 text-xs text-slate-600">
      <span>
        Page {page} of {safeTotalPages} ({totalItems.toLocaleString()} items)
        {isFetching ? ' · Updating...' : ''}
      </span>
      <div className="flex items-center gap-2">
        <button
          type="button"
          disabled={page <= 1}
          onClick={() => onPageChange(Math.max(1, page - 1))}
          className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 font-medium text-slate-700 transition hover:bg-slate-50 disabled:opacity-40"
        >
          Previous
        </button>
        <button
          type="button"
          disabled={page >= safeTotalPages}
          onClick={() => onPageChange(page + 1)}
          className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 font-medium text-slate-700 transition hover:bg-slate-50 disabled:opacity-40"
        >
          Next
        </button>
      </div>
    </div>
  )
}
