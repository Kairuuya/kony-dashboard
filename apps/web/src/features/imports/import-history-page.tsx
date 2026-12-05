import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { FileSpreadsheet } from 'lucide-react'
import { useState } from 'react'
import { Link } from 'react-router-dom'
import { PaginationBar } from '../../components/ui/pagination-bar'
import {
  EmptyState,
  ErrorBanner,
  TableSkeleton,
} from '../../components/ui/query-states'
import { useCurrentUser } from '../auth/use-current-user'
import { listImportBatches } from './api'

const BATCH_STATE_LABELS: Record<string, { label: string; style: string }> = {
  uploaded: { label: 'Uploaded', style: 'bg-slate-100 text-slate-700' },
  queued: { label: 'Queued', style: 'bg-amber-50 text-amber-800' },
  validating: { label: 'Validating', style: 'bg-sky-50 text-sky-800' },
  ready_for_review: {
    label: 'Ready for Review',
    style: 'bg-blue-50 text-blue-800',
  },
  apply_queued: { label: 'Applying', style: 'bg-amber-50 text-amber-800' },
  applied: { label: 'Applied', style: 'bg-emerald-50 text-emerald-800' },
  rejected: { label: 'Rejected', style: 'bg-rose-50 text-rose-800' },
  failed: { label: 'Failed', style: 'bg-red-50 text-red-800' },
  superseded: { label: 'Superseded', style: 'bg-slate-100 text-slate-600' },
  duplicate_noop: { label: 'Duplicate', style: 'bg-slate-100 text-slate-600' },
}

export function ImportHistoryPage() {
  const [page, setPage] = useState(1)
  const { user } = useCurrentUser()
  const canUpload =
    user?.role === 'admin' || user?.role === 'production_manager'

  const query = useQuery({
    queryKey: ['imports', 'list', page],
    queryFn: () => listImportBatches(page, 25),
    placeholderData: keepPreviousData,
  })

  const items = query.data?.items ?? []
  const totalItems = query.data?.totalItems ?? 0
  const totalPages = Math.max(1, Math.ceil(totalItems / 25))

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight text-slate-900">
            Import History
          </h1>
          <p className="mt-1 text-xs text-slate-500">
            Auditable history of uploaded AX workbooks and applied production
            snapshots.
          </p>
        </div>
        {canUpload && (
          <Link
            to="/imports/new"
            className="rounded-lg bg-[var(--color-brand-ink)] px-3.5 py-2 text-xs font-medium text-white transition hover:bg-slate-800"
          >
            Import New File
          </Link>
        )}
      </div>

      {query.isError && (
        <ErrorBanner
          message="Unable to load import history."
          onRetry={() => {
            void query.refetch()
          }}
        />
      )}

      {!query.isLoading && !query.isError && items.length === 0 ? (
        <EmptyState
          icon={<FileSpreadsheet className="h-5 w-5" />}
          title="No workbooks imported yet"
          description="Upload an AX .xlsx export to stage, validate, and apply a production snapshot."
          action={
            canUpload ? (
              <Link
                to="/imports/new"
                className="rounded-lg bg-[var(--color-brand-ink)] px-3.5 py-2 text-xs font-medium text-white transition hover:bg-slate-800"
              >
                Import New File
              </Link>
            ) : undefined
          }
        />
      ) : (
        <div className="overflow-x-auto rounded-xl border border-slate-200/90 bg-white shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
          <table className="w-full text-left text-xs">
            <thead className="border-b border-slate-200 bg-slate-50/90 text-slate-600">
              <tr>
                <th className="px-4 py-3 font-semibold">Filename</th>
                <th className="px-4 py-3 font-semibold">State</th>
                <th className="px-4 py-3 text-right font-semibold">Rows</th>
                <th className="px-4 py-3 text-right font-semibold">
                  New / Upd / Miss
                </th>
                <th className="px-4 py-3 font-semibold">Uploaded</th>
                <th className="px-4 py-3 text-right font-semibold">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {query.isLoading && <TableSkeleton rows={5} colSpan={6} />}
              {items.map((batch) => {
                const badge = BATCH_STATE_LABELS[batch.state] ?? {
                  label: batch.state,
                  style: 'bg-slate-100 text-slate-800',
                }
                return (
                  <tr
                    key={batch.id}
                    className="transition-colors hover:bg-slate-50/80"
                  >
                    <td className="px-4 py-2.5 font-medium text-slate-900">
                      {batch.originalFilename}
                    </td>
                    <td className="px-4 py-2.5">
                      <span
                        className={`inline-flex rounded-full px-2.5 py-0.5 text-[11px] font-medium ${badge.style}`}
                      >
                        {badge.label}
                      </span>
                    </td>
                    <td className="px-4 py-2.5 text-right tabular-nums">
                      {batch.totalRows.toLocaleString()}
                    </td>
                    <td className="px-4 py-2.5 text-right tabular-nums text-slate-600">
                      +{batch.newRows} / ~{batch.updatedRows} / -
                      {batch.missingRows}
                    </td>
                    <td className="px-4 py-2.5 text-slate-600">
                      {new Date(batch.uploadedAt).toLocaleString()}
                    </td>
                    <td className="px-4 py-2.5 text-right">
                      <Link
                        to={`/imports/${batch.id}`}
                        className="font-medium text-blue-600 hover:text-blue-800 hover:underline"
                      >
                        Inspect
                      </Link>
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      )}

      {totalItems > 25 && (
        <PaginationBar
          page={page}
          totalPages={totalPages}
          totalItems={totalItems}
          isFetching={query.isFetching}
          onPageChange={setPage}
        />
      )}
    </div>
  )
}
