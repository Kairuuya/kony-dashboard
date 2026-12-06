import { useState } from 'react'

export function DeleteConfirmation({
  label,
  description,
  pending,
  onDelete,
  defaultOpen = false,
  action = 'delete',
}: {
  label: string
  description: string
  pending: boolean
  onDelete: () => void
  defaultOpen?: boolean
  action?: 'delete' | 'reset'
}) {
  const [confirming, setConfirming] = useState(defaultOpen)
  const copy =
    action === 'reset'
      ? { cancel: 'Batal reset', confirm: 'Ya, reset', pending: 'Mereset…' }
      : { cancel: 'Batal hapus', confirm: 'Ya, hapus', pending: 'Menghapus…' }
  if (!confirming) {
    return (
      <button
        type="button"
        onClick={() => setConfirming(true)}
        disabled={pending}
        className="rounded-md px-2 py-1.5 text-xs font-medium text-red-700 hover:bg-red-50 disabled:opacity-50"
      >
        {label}
      </button>
    )
  }
  return (
    <div
      role="alert"
      className="space-y-2 rounded-md border border-red-200 bg-red-50 p-3 text-xs text-red-900"
    >
      <p>{description}</p>
      <div className="flex flex-wrap gap-2">
        <button
          type="button"
          onClick={() => setConfirming(false)}
          disabled={pending}
          className="rounded border border-red-200 px-2 py-1"
        >
          {copy.cancel}
        </button>
        <button
          type="button"
          onClick={onDelete}
          disabled={pending}
          className="rounded bg-red-700 px-2 py-1 font-medium text-white disabled:opacity-50"
        >
          {pending ? copy.pending : copy.confirm}
        </button>
      </div>
    </div>
  )
}
