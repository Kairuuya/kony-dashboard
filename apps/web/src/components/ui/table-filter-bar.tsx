import type { ReactNode } from 'react'
import { Modal } from './modal'
import { Ellipsis } from 'lucide-react'
import { type TableAction, useTableActionMenu } from './table-action-menu'

export function TableFilterBar({
  search,
  onSearchChange,
  searchPlaceholder = 'Cari…',
  children,
  add,
  selection,
}: {
  search?: string
  onSearchChange?: (value: string) => void
  searchPlaceholder?: string
  children?: ReactNode
  add?: { label: string; run: () => void }
  selection?: {
    selectedCount: number
    totalCount: number
    allSelected: boolean
    onToggleAll: (checked: boolean) => void
    onClear: () => void
    onDelete: () => void
    actions?: TableAction[]
  }
}) {
  const actionMenu = useTableActionMenu()
  const actions = selection?.actions ?? []
  return (
    <div className="flex flex-wrap items-end gap-2 rounded-lg border border-slate-200 bg-white p-3 text-xs">
      {add && (
        <button
          type="button"
          onClick={add.run}
          className="rounded-md bg-slate-900 px-3 py-1.5 font-medium text-white hover:bg-slate-800"
        >
          {add.label}
        </button>
      )}
      {search !== undefined && onSearchChange && (
        <label className="grid min-w-52 flex-1 gap-1">
          Cari
          <input
            type="search"
            value={search}
            onChange={(event) => onSearchChange(event.target.value)}
            placeholder={searchPlaceholder}
            className="rounded border border-slate-200 px-2.5 py-1.5"
          />
        </label>
      )}
      {children}
      {selection && (
        <div
          className="flex flex-wrap items-center gap-2 border-l border-slate-200 pl-2"
          {...actionMenu.rowActions<HTMLDivElement>(actions)}
        >
          <label className="flex items-center gap-1.5 whitespace-nowrap text-slate-700">
            <input
              type="checkbox"
              aria-label="Pilih semua hasil filter"
              checked={selection.allSelected}
              ref={(input) => {
                if (input)
                  input.indeterminate =
                    !selection.allSelected && selection.selectedCount > 0
              }}
              disabled={selection.totalCount === 0}
              onChange={(event) =>
                selection.onToggleAll(event.currentTarget.checked)
              }
              className="accent-slate-700"
            />
            Pilih semua ({selection.totalCount})
          </label>
          {actions.length > 0 && (
            <button
              type="button"
              aria-label="Aksi pilihan tabel"
              aria-haspopup="menu"
              onClick={(event) => actionMenu.open(event.currentTarget, actions)}
              className="rounded p-1 text-slate-700 hover:bg-slate-100"
            >
              <Ellipsis aria-hidden="true" className="size-4" />
            </button>
          )}
          {selection.selectedCount > 0 && (
            <>
              <span className="whitespace-nowrap text-slate-600">
                {selection.selectedCount} dipilih
              </span>
              <button
                type="button"
                className="text-slate-600 underline underline-offset-2"
                onClick={selection.onClear}
              >
                Batal pilih
              </button>
              <button
                type="button"
                className="rounded border border-red-200 px-2.5 py-1.5 text-red-700 hover:bg-red-50"
                onClick={selection.onDelete}
              >
                Hapus terpilih
              </button>
            </>
          )}
        </div>
      )}
      {actionMenu.menu}
    </div>
  )
}

export function BulkDeleteDialog({
  open,
  count,
  label,
  pending,
  error,
  onClose,
  onConfirm,
}: {
  open: boolean
  count: number
  label: string
  pending: boolean
  error?: string
  onClose: () => void
  onConfirm: () => void
}) {
  if (!open) return null
  return (
    <Modal
      open={open}
      title={`Hapus ${count} ${label}?`}
      description="Data yang dipilih akan dihapus satu per satu. Data ERP sumber tetap utuh."
      onClose={() => {
        if (!pending) onClose()
      }}
    >
      {error && (
        <p
          role="alert"
          className="mb-3 rounded bg-red-50 p-2 text-xs text-red-800"
        >
          {error}
        </p>
      )}
      <div className="flex justify-end gap-2">
        <button
          type="button"
          disabled={pending}
          onClick={onClose}
          className="rounded border border-slate-200 px-3 py-2 text-xs"
        >
          Batal
        </button>
        <button
          type="button"
          disabled={pending || count === 0}
          onClick={onConfirm}
          className="rounded bg-red-700 px-3 py-2 text-xs font-medium text-white disabled:opacity-50"
        >
          {pending ? 'Menghapus…' : 'Ya, hapus'}
        </button>
      </div>
    </Modal>
  )
}
