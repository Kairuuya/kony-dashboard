import { AlertCircle, Inbox, RefreshCw } from 'lucide-react'
import type { ReactNode } from 'react'

interface ErrorBannerProps {
  message: string
  onRetry?: () => void
}

export function ErrorBanner({ message, onRetry }: ErrorBannerProps) {
  return (
    <div
      role="alert"
      className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-xs text-red-800"
    >
      <div className="flex items-center gap-2">
        <AlertCircle className="h-4 w-4 shrink-0 text-red-600" />
        <span className="font-medium">{message}</span>
      </div>
      {onRetry && (
        <button
          type="button"
          onClick={onRetry}
          className="inline-flex items-center gap-1.5 rounded-lg border border-red-300 bg-white px-2.5 py-1 text-xs font-medium text-red-900 transition hover:bg-red-100/60"
        >
          <RefreshCw className="h-3 w-3" />
          <span>Retry</span>
        </button>
      )}
    </div>
  )
}

export function TableSkeleton({
  rows = 5,
  colSpan = 5,
}: {
  rows?: number
  colSpan?: number
}) {
  return (
    <>
      {Array.from({ length: rows }, (_, i) => `sk-row-${i}`).map((key) => (
        <tr key={key} className="animate-pulse">
          <td colSpan={colSpan} className="px-4 py-3">
            <div className="h-4 w-full rounded bg-slate-100" />
          </td>
        </tr>
      ))}
    </>
  )
}

export function PageSkeleton({ rows = 4 }: { rows?: number }) {
  return (
    <output
      aria-busy="true"
      aria-label="Loading content"
      className="block space-y-4 animate-pulse"
    >
      <div className="h-7 w-48 rounded-lg bg-slate-200/80" />
      <div className="rounded-xl border border-slate-200/90 bg-white p-5 space-y-3">
        {Array.from({ length: rows }, (_, i) => `pg-sk-${i}`).map((key) => (
          <div key={key} className="h-4 w-full rounded bg-slate-100" />
        ))}
      </div>
    </output>
  )
}

interface EmptyStateAction {
  label: string
  onClick: () => void
}

export function EmptyState({
  title,
  description,
  icon,
  action,
}: {
  title: string
  description?: string
  icon?: ReactNode
  action?: EmptyStateAction | ReactNode
}) {
  const isActionObj =
    action !== null &&
    typeof action === 'object' &&
    'label' in action &&
    'onClick' in action

  return (
    <div className="rounded-xl border border-slate-200/90 bg-white px-6 py-10 text-center shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
      <div className="mx-auto mb-3 flex h-10 w-10 items-center justify-center rounded-full bg-slate-100 text-slate-500">
        {icon ?? <Inbox className="h-5 w-5" />}
      </div>
      <p className="text-sm font-medium text-slate-800">{title}</p>
      {description && (
        <p className="mt-1 text-xs text-slate-500">{description}</p>
      )}
      {action && (
        <div className="mt-4 flex justify-center">
          {isActionObj ? (
            <button
              type="button"
              onClick={action.onClick}
              className="rounded-lg border border-slate-300 bg-white px-3.5 py-1.5 text-xs font-medium text-slate-700 transition hover:bg-slate-50 hover:text-slate-900"
            >
              {action.label}
            </button>
          ) : (
            action
          )}
        </div>
      )}
    </div>
  )
}
