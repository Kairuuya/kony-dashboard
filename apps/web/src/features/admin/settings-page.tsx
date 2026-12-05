import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { ConfirmModal } from '../../components/ui/confirm-modal'
import { ErrorBanner, PageSkeleton } from '../../components/ui/query-states'
import { useToast } from '../../components/ui/toast'
import { listWorkCenterAliases, replaceWorkCenterAliases } from './api'
import type { WorkCenterAlias } from './types'

interface AliasRow {
  id: string
  rawLabel: string
  canonicalKey: string
}

export function SettingsPage() {
  const queryClient = useQueryClient()
  const toast = useToast()
  const aliasesQuery = useQuery({
    queryKey: ['admin', 'work-center-aliases'],
    queryFn: listWorkCenterAliases,
  })

  const [draftRows, setDraftRows] = useState<AliasRow[] | null>(null)
  const [savedNotice, setSavedNotice] = useState<string | null>(null)
  const [errorMsg, setErrorMsg] = useState<string | null>(null)
  const [confirmOpen, setConfirmOpen] = useState(false)

  const rows: AliasRow[] =
    draftRows ??
    aliasesQuery.data?.map((a) => ({
      id: a.rawLabel,
      rawLabel: a.rawLabel,
      canonicalKey: a.canonicalKey,
    })) ??
    []

  const saveMutation = useMutation({
    mutationFn: replaceWorkCenterAliases,
    onMutate: async (nextAliases) => {
      await queryClient.cancelQueries({
        queryKey: ['admin', 'work-center-aliases'],
      })
      const previous = queryClient.getQueryData<WorkCenterAlias[]>([
        'admin',
        'work-center-aliases',
      ])
      queryClient.setQueryData<WorkCenterAlias[]>(
        ['admin', 'work-center-aliases'],
        nextAliases.map((a) => ({
          rawLabel: a.rawLabel,
          canonicalKey: a.canonicalKey,
          updatedBy: 'pending',
          updatedAt: new Date().toISOString(),
        })),
      )
      return { previous }
    },
    onSuccess: () => {
      setDraftRows(null)
      setErrorMsg(null)
      setConfirmOpen(false)
      setSavedNotice('Work-center aliases updated.')
      toast.success('Work-center aliases updated')
      void queryClient.invalidateQueries({
        queryKey: ['admin', 'work-center-aliases'],
      })
      void queryClient.invalidateQueries({ queryKey: ['dashboard'] })
      void queryClient.invalidateQueries({ queryKey: ['work-centers'] })
    },
    onError: (err, _vars, context) => {
      if (context?.previous) {
        queryClient.setQueryData(
          ['admin', 'work-center-aliases'],
          context.previous,
        )
      }
      setConfirmOpen(false)
      setSavedNotice(null)
      setErrorMsg(
        err instanceof Error ? err.message : 'Failed to save aliases.',
      )
    },
  })

  const cleanedAliases = rows
    .map((r) => ({
      rawLabel: r.rawLabel.trim(),
      canonicalKey: r.canonicalKey.trim(),
    }))
    .filter((r) => r.rawLabel && r.canonicalKey)

  return (
    <div className="mx-auto max-w-3xl space-y-5">
      <div>
        <h1 className="text-xl font-semibold tracking-tight text-slate-900">
          Settings — Work Center Aliases (D-04)
        </h1>
        <p className="mt-1 text-xs text-slate-500">
          Leave empty to preserve exact source casing (`KONY-41` vs `Kony-41`).
          Add explicit mappings here once business confirms case-only pairs
          represent the same physical work center.
        </p>
      </div>

      {savedNotice && (
        <div className="rounded-xl border border-emerald-200 bg-emerald-50 px-3.5 py-2.5 text-xs font-medium text-emerald-800">
          {savedNotice}
        </div>
      )}
      {errorMsg && (
        <div
          role="alert"
          className="rounded-xl border border-red-200 bg-red-50 px-3.5 py-2.5 text-xs text-red-800"
        >
          {errorMsg}
        </div>
      )}
      {aliasesQuery.isError && (
        <ErrorBanner
          message="Unable to load work-center aliases."
          onRetry={() => {
            void aliasesQuery.refetch()
          }}
        />
      )}

      {aliasesQuery.isLoading ? (
        <PageSkeleton rows={3} />
      ) : (
        <div className="rounded-xl border border-slate-200/90 bg-white p-5 shadow-[0_1px_2px_rgba(15,23,42,0.04)] space-y-4">
          {rows.length === 0 && (
            <p className="text-xs text-slate-500">
              No aliases configured. All work centers use exact case-preserving
              keys.
            </p>
          )}

          {rows.map((row) => (
            <div key={row.id} className="grid grid-cols-1 gap-2 sm:grid-cols-5">
              <input
                type="text"
                placeholder="Raw label (e.g. Kony-41)"
                value={row.rawLabel}
                onChange={(e) => {
                  setDraftRows(
                    rows.map((item) =>
                      item.id === row.id
                        ? { ...item, rawLabel: e.target.value }
                        : item,
                    ),
                  )
                }}
                className="sm:col-span-2 rounded-lg border border-slate-300 px-2.5 py-1.5 font-mono text-xs"
              />
              <input
                type="text"
                placeholder="Canonical key (e.g. KONY-41)"
                value={row.canonicalKey}
                onChange={(e) => {
                  setDraftRows(
                    rows.map((item) =>
                      item.id === row.id
                        ? { ...item, canonicalKey: e.target.value }
                        : item,
                    ),
                  )
                }}
                className="sm:col-span-2 rounded-lg border border-slate-300 px-2.5 py-1.5 font-mono text-xs"
              />
              <button
                type="button"
                onClick={() =>
                  setDraftRows(rows.filter((item) => item.id !== row.id))
                }
                className="rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs text-slate-700 transition hover:bg-slate-50"
              >
                Remove
              </button>
            </div>
          ))}

          <div className="flex flex-wrap items-center justify-between gap-3 pt-2">
            <button
              type="button"
              onClick={() =>
                setDraftRows([
                  ...rows,
                  {
                    id: `alias-${Date.now()}-${rows.length}`,
                    rawLabel: '',
                    canonicalKey: '',
                  },
                ])
              }
              className="rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-800 transition hover:bg-slate-50"
            >
              Add Alias Row
            </button>

            <button
              type="button"
              disabled={saveMutation.isPending}
              onClick={() => setConfirmOpen(true)}
              className="rounded-lg bg-[var(--color-brand-ink)] px-4 py-2 text-xs font-medium text-white transition hover:bg-slate-800 active:scale-[0.98] disabled:opacity-50"
            >
              {saveMutation.isPending ? 'Saving...' : 'Save Aliases'}
            </button>
          </div>
        </div>
      )}

      <ConfirmModal
        open={confirmOpen}
        title="Overwrite Work-Center Aliases?"
        description={`This will replace all active work-center alias mappings with ${cleanedAliases.length} configured rule(s) and recalculate dashboard groupings.`}
        confirmLabel="Save Aliases"
        isPending={saveMutation.isPending}
        onCancel={() => setConfirmOpen(false)}
        onConfirm={() => saveMutation.mutate(cleanedAliases)}
      />
    </div>
  )
}
