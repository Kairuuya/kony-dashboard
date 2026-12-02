import type { ReactNode } from 'react'
import { Link, Navigate, useLocation } from 'react-router-dom'
import { ErrorBanner, PageSkeleton } from '../../components/ui/query-states'
import { useCurrentUser } from './use-current-user'
import type { UserRole } from './types'

interface ProtectedRouteProps {
  allowedRoles?: readonly UserRole[]
  children: ReactNode
}

export function ProtectedRoute({
  allowedRoles,
  children,
}: ProtectedRouteProps) {
  const { user, isLoading, isError, refetch } = useCurrentUser()
  const location = useLocation()

  if (isLoading) {
    return (
      <div className="min-h-screen bg-[var(--color-surface-canvas)] p-6">
        <div className="mx-auto max-w-5xl">
          <PageSkeleton rows={5} />
        </div>
      </div>
    )
  }

  if (isError) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-[var(--color-surface-canvas)] p-6">
        <div className="w-full max-w-md">
          <ErrorBanner
            message="Unable to verify your session. Please check your connection and retry."
            onRetry={refetch}
          />
        </div>
      </div>
    )
  }

  if (!user) {
    const requestedPath = `${location.pathname}${location.search}`
    return (
      <Navigate
        to={`/login?redirectTo=${encodeURIComponent(requestedPath)}`}
        replace
      />
    )
  }

  if (allowedRoles && !allowedRoles.includes(user.role)) {
    return (
      <div className="mx-auto max-w-lg py-16">
        <div className="rounded-xl border border-slate-200/90 bg-white p-6 shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
          <h1 className="text-base font-semibold text-slate-900">
            Access restricted
          </h1>
          <p className="mt-2 text-sm text-slate-600">
            Your current role ({user.role}) does not have permission to view this
            section.
          </p>
          <div className="mt-4">
            <Link
              to="/"
              className="inline-flex rounded-lg bg-[var(--color-brand-ink)] px-3.5 py-2 text-xs font-medium text-white transition hover:bg-slate-800"
            >
              Back to Dashboard
            </Link>
          </div>
        </div>
      </div>
    )
  }

  return <>{children}</>
}
