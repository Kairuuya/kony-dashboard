import { useMutation, useQueryClient } from '@tanstack/react-query'
import { AlertTriangle, CheckCircle2 } from 'lucide-react'
import { useState } from 'react'
import { ConfirmModal } from '../../../components/ui/confirm-modal'
import { useToast } from '../../../components/ui/toast'
import { resolveCaseVariant } from '../api'
import type {
  ImportBatch,
  ResolveCaseVariantPayload,
  ValidationIssue,
} from '../types'

interface ImportWarningsPanelProps {
  importId: string
  warnings: ValidationIssue[]
  canManage: boolean
  onError: (message: string | null) => void
}

export function ImportWarningsPanel({
  importId,
  warnings,
  canManage,
  onError,
}: ImportWarningsPanelProps) {
  const queryClient = useQueryClient()
  const toast = useToast()
  const [pendingAction, setPendingAction] =
    useState<ResolveCaseVariantPayload | null>(null)

  const resolveMutation = useMutation({
    mutationFn: (payload: ResolveCaseVariantPayload) =>
      resolveCaseVariant(importId, payload),
    onMutate: async (payload) => {
      await queryClient.cancelQueries({ queryKey: ['imports', importId] })
      const previous = queryClient.getQueryData<ImportBatch>([
        'imports',
        importId,
      ])
      if (previous) {
        const nextResolution =
          payload.action === 'keep_separate'
            ? 'kept_separate'
            : `merged:${payload.canonicalValue ?? ''}`
        queryClient.setQueryData<ImportBatch>(['imports', importId], {
          ...previous,
          warnings: previous.warnings.map((w) =>
            w.field === payload.field
              ? { ...w, resolution: nextResolution }
              : w,
          ),
        })
      }
      return { previous }
    },
    onSuccess: (_data, payload) => {
      onError(null)
      setPendingAction(null)
      toast.success(
        payload.action === 'keep_separate'
          ? 'Variants kept separate'
          : `Merged variants to "${payload.canonicalValue ?? ''}"`,
      )
      void queryClient.invalidateQueries({ queryKey: ['imports', importId] })
      void queryClient.invalidateQueries({ queryKey: ['dashboard'] })
      void queryClient.invalidateQueries({ queryKey: ['orders'] })
      void queryClient.invalidateQueries({ queryKey: ['analytics'] })
      void queryClient.invalidateQueries({
        queryKey: ['admin', 'work-center-aliases'],
      })
    },
    onError: (err, _payload, context) => {
      if (context?.previous) {
        queryClient.setQueryData(['imports', importId], context.previous)
      }
      setPendingAction(null)
      onError(
        err instanceof Error
          ? err.message
          : 'Failed to resolve case-variant warning.',
      )
    },
  })

  if (warnings.length === 0) {
    return null
  }

  return (
    <div className="rounded-xl border border-amber-200 bg-amber-50/60 p-5 space-y-3">
      <div className="flex items-center gap-2">
        <AlertTriangle className="h-4 w-4 text-amber-700" />
        <h2 className="text-sm font-semibold text-amber-950">
          Validation Warnings ({warnings.length})
        </h2>
      </div>
      <p className="text-xs text-amber-900">
        Warnings do not block applying this snapshot. For case-only differences
        (such as <span className="font-mono">kony</span> vs{' '}
        <span className="font-mono">KONY</span>), choose whether to merge them
        into one canonical value or keep them separate intentionally.
      </p>

      <div className="space-y-2.5">
        {warnings.map((w) => {
          const variantValues = w.variants?.map((v) => v.value) ?? []
          const hasVariants = variantValues.length > 1
          const isResolved = Boolean(w.resolution)

          return (
            <div
              key={`${w.code}-${w.field}-${w.rowNumber}-${w.message}`}
              className="rounded-lg border border-amber-200 bg-white p-3 space-y-2"
            >
              <div className="flex flex-wrap items-start justify-between gap-2">
                <div className="text-xs text-slate-800">
                  <span className="font-semibold text-slate-900">
                    {w.field}
                  </span>{' '}
                  <span className="font-mono text-[11px] text-slate-500">
                    ({w.code} · row {w.rowNumber})
                  </span>
                  <p className="mt-0.5 text-slate-700">{w.message}</p>
                </div>

                {isResolved && (
                  <span className="inline-flex items-center gap-1 rounded-full border border-emerald-200 bg-emerald-50 px-2.5 py-0.5 text-[11px] font-medium text-emerald-800">
                    <CheckCircle2 className="h-3 w-3" />
                    <span>
                      {w.resolution === 'kept_separate'
                        ? 'Kept Separate (Intentional)'
                        : `Merged → ${w.resolution?.replace(/^merged:/, '')}`}
                    </span>
                  </span>
                )}
              </div>

              {hasVariants && w.variants && (
                <div className="flex flex-wrap items-center gap-2 pt-1">
                  {w.variants.map((opt) => (
                    <span
                      key={opt.value}
                      className="rounded border border-slate-200 bg-slate-50 px-2 py-0.5 font-mono text-[11px] text-slate-700"
                    >
                      {opt.value} ({opt.count})
                    </span>
                  ))}

                  {canManage && !isResolved && (
                    <div className="ml-auto flex flex-wrap items-center gap-1.5">
                      {w.variants.map((opt) => (
                        <button
                          key={`merge-${opt.value}`}
                          type="button"
                          disabled={resolveMutation.isPending}
                          onClick={() =>
                            setPendingAction({
                              field: w.field,
                              variants: variantValues,
                              action: 'merge',
                              canonicalValue: opt.value,
                            })
                          }
                          className="rounded-lg border border-slate-300 bg-[var(--color-brand-ink)] px-2.5 py-1 text-[11px] font-medium text-white transition hover:bg-slate-800 disabled:opacity-50"
                        >
                          Use “{opt.value}”
                        </button>
                      ))}
                      <button
                        type="button"
                        disabled={resolveMutation.isPending}
                        onClick={() =>
                          setPendingAction({
                            field: w.field,
                            variants: variantValues,
                            action: 'keep_separate',
                          })
                        }
                        className="rounded-lg border border-slate-300 bg-white px-2.5 py-1 text-[11px] font-medium text-slate-700 transition hover:bg-slate-50 disabled:opacity-50"
                      >
                        Keep Separate
                      </button>
                    </div>
                  )}
                </div>
              )}
            </div>
          )
        })}
      </div>

      <ConfirmModal
        open={Boolean(pendingAction)}
        title={
          pendingAction?.action === 'keep_separate'
            ? 'Keep Case Variants Separate?'
            : `Merge Variants to "${pendingAction?.canonicalValue ?? ''}"?`
        }
        description={
          pendingAction?.action === 'keep_separate'
            ? `Variants (${pendingAction.variants.join(', ')}) for ${pendingAction.field} will remain distinct.`
            : `All matching ${pendingAction?.field ?? ''} values (${pendingAction?.variants.join(', ') ?? ''}) will map to "${pendingAction?.canonicalValue ?? ''}".`
        }
        confirmLabel="Confirm"
        isPending={resolveMutation.isPending}
        onCancel={() => setPendingAction(null)}
        onConfirm={() => {
          if (pendingAction) {
            resolveMutation.mutate(pendingAction)
          }
        }}
      />
    </div>
  )
}
