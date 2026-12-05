import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'
import { CheckCircle2, Download, ExternalLink, RefreshCw } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { ConfirmModal } from '../../components/ui/confirm-modal'
import { Modal } from '../../components/ui/modal'
import { ErrorBanner, PageSkeleton } from '../../components/ui/query-states'
import { useToast } from '../../components/ui/toast'
import { trackUxEvent } from '../../lib/telemetry'
import { useCurrentUser } from '../auth/use-current-user'
import {
  applyImportBatch,
  getImportBatch,
  getImportPreview,
  recalculateImportDiff,
  rejectImportBatch,
} from './api'
import { ImportDiffSummary } from './components/import-diff-summary'
import { ImportWarningsPanel } from './components/import-warnings-panel'

const POLLING_STATES = new Set([
  'uploaded',
  'queued',
  'validating',
  'apply_queued',
])

export function ImportPreviewPage() {
  const { importId = '' } = useParams<{ importId: string }>()
  const queryClient = useQueryClient()
  const toast = useToast()
  const { user } = useCurrentUser()

  const [confirmedLatest, setConfirmedLatest] = useState(false)
  const [confirmApplyOpen, setConfirmApplyOpen] = useState(false)
  const [rejectReason, setRejectReason] = useState('')
  const [showRejectBox, setShowRejectBox] = useState(false)
  const [actionError, setActionError] = useState<string | null>(null)
  const [page, setPage] = useState(1)

  const batchQuery = useQuery({
    queryKey: ['imports', importId],
    queryFn: () => getImportBatch(importId),
    enabled: Boolean(importId),
    refetchInterval: (query) => {
      const state = query.state.data?.state
      return state && POLLING_STATES.has(state) ? 2000 : false
    },
  })

  const batch = batchQuery.data
  const prevStateRef = useRef<string | undefined>(undefined)
  useEffect(() => {
    if (
      batch?.state === 'applied' &&
      prevStateRef.current !== undefined &&
      prevStateRef.current !== 'applied'
    ) {
      void queryClient.invalidateQueries({ queryKey: ['dashboard'] })
      void queryClient.invalidateQueries({ queryKey: ['orders'] })
      void queryClient.invalidateQueries({ queryKey: ['analytics'] })
    }
    prevStateRef.current = batch?.state
  }, [batch?.state, queryClient])

  const previewReady =
    batch !== undefined &&
    !['uploaded', 'queued', 'validating'].includes(batch.state)

  const previewQuery = useQuery({
    queryKey: ['imports', importId, 'preview', page],
    queryFn: () => getImportPreview(importId, page, 25),
    enabled: previewReady,
    placeholderData: keepPreviousData,
  })

  const applyMutation = useMutation({
    mutationFn: () => applyImportBatch(importId, confirmedLatest),
    onSuccess: () => {
      setActionError(null)
      setConfirmApplyOpen(false)
      trackUxEvent('import.apply_completed', { batchId: importId })
      toast.success(
        'Snapshot apply queued',
        'Dashboard metrics will refresh automatically.',
      )
      void queryClient.invalidateQueries({ queryKey: ['imports'] })
      void queryClient.invalidateQueries({ queryKey: ['dashboard'] })
    },
    onError: (err) => {
      setConfirmApplyOpen(false)
      setActionError(err instanceof Error ? err.message : 'Apply failed.')
    },
  })

  const recalcMutation = useMutation({
    mutationFn: () => recalculateImportDiff(importId),
    onSuccess: () => {
      setActionError(null)
      toast.info('Diff recalculation queued')
      void queryClient.invalidateQueries({ queryKey: ['imports', importId] })
    },
    onError: (err) => {
      setActionError(err instanceof Error ? err.message : 'Recalculate failed.')
    },
  })

  const rejectMutation = useMutation({
    mutationFn: () => rejectImportBatch(importId, rejectReason),
    onSuccess: () => {
      setActionError(null)
      setShowRejectBox(false)
      toast.success('Import batch rejected')
      void queryClient.invalidateQueries({ queryKey: ['imports'] })
    },
    onError: (err) => {
      setActionError(err instanceof Error ? err.message : 'Reject failed.')
    },
  })

  if (batchQuery.isLoading) {
    return <PageSkeleton rows={6} />
  }

  if (batchQuery.isError || !batch) {
    return (
      <ErrorBanner
        message="Unable to load import batch."
        onRetry={() => {
          void batchQuery.refetch()
        }}
      />
    )
  }

  const canManage =
    user?.role === 'admin' || user?.role === 'production_manager'
  const canApply =
    canManage &&
    batch.state === 'ready_for_review' &&
    batch.invalidRows === 0 &&
    confirmedLatest

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <p className="text-xs font-medium text-slate-500">
            Import Batch · <span className="font-mono">{batch.id}</span>
          </p>
          <h1 className="mt-1 text-lg font-semibold text-slate-900">
            {batch.originalFilename}
          </h1>
          <p className="mt-1 text-xs text-slate-600">
            State:{' '}
            <span className="rounded bg-slate-200 px-1.5 py-0.5 font-medium text-slate-900">
              {batch.state}
            </span>{' '}
            · Uploaded {new Date(batch.uploadedAt).toLocaleString()}
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          {canManage && (
            <a
              href={`/api/v1/imports/${batch.id}/file`}
              className="inline-flex items-center gap-1.5 rounded-md border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-800 hover:bg-slate-50"
            >
              <Download className="h-3.5 w-3.5" />
              <span>Download Original (.xlsx)</span>
            </a>
          )}
          {(batch.state === 'ready_for_review' ||
            batch.state === 'applied') && (
            <Link
              to={`/?snapshotId=${batch.id}`}
              className="inline-flex items-center gap-1.5 rounded-md border border-slate-300 bg-white px-3 py-1.5 text-xs font-medium text-slate-800 hover:bg-slate-50"
            >
              <ExternalLink className="h-3.5 w-3.5" />
              <span>Preview on Dashboard</span>
            </Link>
          )}
        </div>
      </div>

      {POLLING_STATES.has(batch.state) && (
        <div className="rounded-lg border border-amber-200 bg-amber-50 p-4 text-xs text-amber-900">
          Background worker is processing this batch ({batch.state}). This view
          updates automatically.
        </div>
      )}

      {batch.state === 'duplicate_noop' && batch.duplicateOfBatchId && (
        <div className="rounded-lg border border-slate-200 bg-slate-100 p-4 text-xs text-slate-800">
          Identical file checksum already applied in batch{' '}
          <Link
            to={`/imports/${batch.duplicateOfBatchId}`}
            className="font-mono underline"
          >
            {batch.duplicateOfBatchId}
          </Link>
          . No duplicate mutations were scheduled.
        </div>
      )}

      {batch.state === 'applied' && (
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-xs text-emerald-900">
          <div className="flex items-center gap-2">
            <CheckCircle2 className="h-4 w-4 text-emerald-600" />
            <span className="font-medium">
              Snapshot applied! Production metrics and orders now reflect this
              workbook.
            </span>
          </div>
          <Link
            to={`/?snapshotId=${batch.id}`}
            className="inline-flex items-center gap-1.5 rounded-lg bg-emerald-700 px-3 py-1.5 font-medium text-white transition hover:bg-emerald-800"
          >
            <ExternalLink className="h-3.5 w-3.5" />
            <span>View on Dashboard</span>
          </Link>
        </div>
      )}

      {batch.state === 'superseded' && (
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-amber-300 bg-amber-50 p-4 text-xs text-amber-900">
          <span>
            Another snapshot was applied after this file was staged. Recalculate
            its diff against the latest snapshot before applying.
          </span>
          {canManage && (
            <button
              type="button"
              onClick={() => recalcMutation.mutate()}
              disabled={recalcMutation.isPending}
              className="inline-flex items-center gap-1.5 rounded-lg bg-[var(--color-brand-ink)] px-3 py-1.5 text-xs font-medium text-white transition hover:bg-slate-800 disabled:opacity-50"
            >
              <RefreshCw
                className={`h-3.5 w-3.5 ${recalcMutation.isPending ? 'animate-spin' : ''}`}
              />
              <span>
                {recalcMutation.isPending
                  ? 'Recalculating...'
                  : 'Recalculate Diff'}
              </span>
            </button>
          )}
        </div>
      )}

      <ImportDiffSummary batch={batch} />

      <ImportWarningsPanel
        importId={batch.id}
        warnings={batch.warnings}
        canManage={canManage}
        onError={setActionError}
      />

      {actionError && (
        <div
          role="alert"
          className="rounded-md border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-800"
        >
          {actionError}
        </div>
      )}

      {canManage && batch.state === 'ready_for_review' && (
        <div className="rounded-lg border border-slate-200 bg-white p-5 space-y-4">
          <label className="flex items-start gap-2.5 text-xs text-slate-800">
            <input
              type="checkbox"
              checked={confirmedLatest}
              onChange={(e) => setConfirmedLatest(e.target.checked)}
              className="mt-0.5 h-4 w-4 rounded border-slate-300"
            />
            <span>
              I confirm this workbook is the latest complete full export from AX
              and understand records absent from this file will be marked as
              absent from the latest snapshot (never physically deleted).
            </span>
          </label>

          <div className="flex flex-wrap items-center gap-3">
            <button
              type="button"
              disabled={!canApply || applyMutation.isPending}
              onClick={() => setConfirmApplyOpen(true)}
              className="rounded-lg bg-[var(--color-brand-ink)] px-4 py-2 text-xs font-medium text-white transition hover:bg-slate-800 disabled:cursor-not-allowed disabled:opacity-50"
            >
              {applyMutation.isPending ? 'Queuing Apply...' : 'Apply Snapshot'}
            </button>
            <button
              type="button"
              onClick={() => setShowRejectBox((v) => !v)}
              className="rounded-lg border border-slate-300 bg-white px-4 py-2 text-xs font-medium text-slate-700 transition hover:bg-slate-50"
            >
              Reject Batch
            </button>
          </div>

          <ConfirmModal
            open={confirmApplyOpen}
            title="Apply Production Snapshot?"
            description={`This will update active production orders using ${batch.originalFilename} (+${batch.newRows} new, ~${batch.updatedRows} updated, -${batch.missingRows} marked absent).`}
            confirmLabel="Confirm & Apply"
            isPending={applyMutation.isPending}
            onCancel={() => setConfirmApplyOpen(false)}
            onConfirm={() => {
              trackUxEvent('import.apply_clicked', { batchId: importId })
              applyMutation.mutate()
            }}
          />

          <Modal
            open={showRejectBox}
            title="Reject Import Batch"
            description="Provide a reason for rejecting this snapshot batch. No production records will be modified."
            onClose={() => setShowRejectBox(false)}
          >
            <form
              onSubmit={(e) => {
                e.preventDefault()
                if (!rejectReason.trim() || rejectMutation.isPending) {
                  return
                }
                rejectMutation.mutate()
              }}
              className="space-y-4"
            >
              <div>
                <label
                  htmlFor="reject-reason"
                  className="block text-xs font-medium text-slate-700"
                >
                  Rejection reason (required)
                </label>
                <input
                  id="reject-reason"
                  type="text"
                  autoFocus
                  required
                  value={rejectReason}
                  onChange={(e) => setRejectReason(e.target.value)}
                  className="mt-1.5 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm text-slate-900 transition focus:border-blue-600 focus:outline-none"
                  placeholder="e.g., Outdated export missing recent orders"
                />
              </div>
              <div className="flex items-center justify-end gap-2">
                <button
                  type="button"
                  onClick={() => setShowRejectBox(false)}
                  className="rounded-lg border border-slate-300 bg-white px-3.5 py-2 text-xs font-medium text-slate-700 hover:bg-slate-50"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  disabled={!rejectReason.trim() || rejectMutation.isPending}
                  className="rounded-lg bg-red-700 px-4 py-2 text-xs font-medium text-white transition hover:bg-red-800 active:scale-[0.98] disabled:opacity-50"
                >
                  {rejectMutation.isPending ? 'Rejecting...' : 'Confirm Reject'}
                </button>
              </div>
            </form>
          </Modal>
        </div>
      )}

      {previewQuery.data && previewQuery.data.errorsPage.length > 0 && (
        <div className="rounded-lg border border-red-200 bg-white p-5">
          <h2 className="text-sm font-semibold text-red-900">
            Validation Errors ({previewQuery.data.errorsTotal})
          </h2>
          <div className="mt-3 overflow-x-auto">
            <table className="w-full text-left text-xs">
              <thead className="border-b border-slate-200 text-slate-500">
                <tr>
                  <th className="py-2 pr-4">Excel Row</th>
                  <th className="py-2 pr-4">Field</th>
                  <th className="py-2">Message</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {previewQuery.data.errorsPage.flatMap((row) =>
                  row.messages.map((msg) => (
                    <tr
                      key={`${row.rowNumber}-${msg.field}-${msg.code}-${msg.message}`}
                    >
                      <td className="py-2 pr-4 font-mono">{row.rowNumber}</td>
                      <td className="py-2 pr-4 font-medium">{msg.field}</td>
                      <td className="py-2 text-red-800">{msg.message}</td>
                    </tr>
                  )),
                )}
              </tbody>
            </table>
          </div>
          <div className="mt-3 flex items-center gap-2 text-xs">
            <button
              type="button"
              disabled={page <= 1}
              onClick={() => setPage((p) => Math.max(1, p - 1))}
              className="rounded border border-slate-200 px-2 py-1 disabled:opacity-50"
            >
              Previous
            </button>
            <span>Page {page}</span>
            <button
              type="button"
              disabled={previewQuery.data.errorsPage.length < 25}
              onClick={() => setPage((p) => p + 1)}
              className="rounded border border-slate-200 px-2 py-1 disabled:opacity-50"
            >
              Next
            </button>
          </div>
        </div>
      )}
    </div>
  )
}
