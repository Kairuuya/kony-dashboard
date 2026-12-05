import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { PaginationBar } from '../../components/ui/pagination-bar'
import { ErrorBanner, TableSkeleton } from '../../components/ui/query-states'
import { listAuditLogs } from './api'

export function AuditLogsPage() {
  const [page, setPage] = useState(1)
  const query = useQuery({
    queryKey: ['admin', 'audit-logs', page],
    queryFn: () => listAuditLogs(page, 25),
    placeholderData: keepPreviousData,
  })

  const totalItems = query.data?.totalItems ?? 0
  const totalPages = Math.max(1, Math.ceil(totalItems / 25))

  return (
    <div className="space-y-5">
      <div>
        <h1 className="text-xl font-semibold tracking-tight text-slate-900">
          Audit Logs
        </h1>
        <p className="mt-1 text-xs text-slate-500">
          Security and data-governance trail across authentication, imports, and
          user administration.
        </p>
      </div>

      {query.isError && (
        <ErrorBanner
          message="Failed to load audit logs."
          onRetry={() => void query.refetch()}
        />
      )}

      <div className="overflow-x-auto rounded-xl border border-slate-200/90 bg-white shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
        <table className="w-full text-left text-xs">
          <thead className="border-b border-slate-200 bg-slate-50/90 text-slate-500">
            <tr>
              <th className="px-4 py-3 font-semibold">Timestamp</th>
              <th className="px-4 py-3 font-semibold">Actor</th>
              <th className="px-4 py-3 font-semibold">Action</th>
              <th className="px-4 py-3 font-semibold">Resource</th>
              <th className="px-4 py-3 font-semibold">Metadata</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {query.isLoading && <TableSkeleton rows={6} colSpan={5} />}
            {!query.isLoading &&
              !query.isError &&
              (query.data?.items.length ?? 0) === 0 && (
                <tr>
                  <td
                    colSpan={5}
                    className="px-4 py-10 text-center text-slate-500"
                  >
                    No audit log entries recorded yet.
                  </td>
                </tr>
              )}
            {query.data?.items.map((entry) => {
              const metaEntries = Object.entries(entry.metadata ?? {})
              return (
                <tr key={entry.id} className="hover:bg-slate-50/70">
                  <td className="px-4 py-2.5 tabular-nums text-slate-600">
                    {new Date(entry.createdAt).toLocaleString()}
                  </td>
                  <td className="px-4 py-2.5 text-slate-800">
                    {entry.actorEmail ?? entry.actorUserId ?? 'system'}
                  </td>
                  <td className="px-4 py-2.5 font-mono text-slate-900">
                    {entry.action}
                  </td>
                  <td className="px-4 py-2.5 text-slate-700">
                    {entry.resourceType}
                    {entry.resourceId
                      ? ` (${entry.resourceId.slice(0, 8)})`
                      : ''}
                  </td>
                  <td className="px-4 py-2.5 font-mono text-[11px] text-slate-500">
                    {metaEntries.length === 0 ? (
                      <span className="text-slate-400">—</span>
                    ) : (
                      <details className="cursor-pointer">
                        <summary className="text-slate-600 hover:text-slate-900">
                          {metaEntries.length} field
                          {metaEntries.length > 1 ? 's' : ''}
                        </summary>
                        <pre className="mt-1 whitespace-pre-wrap rounded bg-slate-50 p-1.5 text-[10px] text-slate-700">
                          {JSON.stringify(entry.metadata, null, 2)}
                        </pre>
                      </details>
                    )}
                  </td>
                </tr>
              )
            })}
          </tbody>
        </table>
      </div>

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
