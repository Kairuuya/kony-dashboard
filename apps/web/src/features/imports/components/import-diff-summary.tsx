import type { ImportBatch } from '../types'

interface ImportDiffSummaryProps {
  batch: ImportBatch
}

export function ImportDiffSummary({ batch }: ImportDiffSummaryProps) {
  const metrics = [
    {
      label: 'Total Source Rows',
      value: batch.totalRows,
      tone: 'text-slate-900',
    },
    { label: 'New Orders', value: batch.newRows, tone: 'text-emerald-700' },
    {
      label: 'Updated Orders',
      value: batch.updatedRows,
      tone: 'text-amber-700',
    },
    {
      label: 'Unchanged Orders',
      value: batch.unchangedRows,
      tone: 'text-slate-600',
    },
    {
      label: 'Missing From Export',
      value: batch.missingRows,
      tone: 'text-orange-700',
    },
    {
      label: 'Invalid Rows',
      value: batch.invalidRows,
      tone: batch.invalidRows > 0 ? 'text-red-700' : 'text-slate-600',
    },
  ]

  return (
    <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
      {metrics.map((m) => (
        <div
          key={m.label}
          className="rounded-lg border border-slate-200 bg-white p-3.5"
        >
          <p className="text-[11px] font-medium text-slate-500">{m.label}</p>
          <p className={`mt-1 text-xl font-semibold tabular-nums ${m.tone}`}>
            {m.value.toLocaleString()}
          </p>
        </div>
      ))}
    </div>
  )
}
