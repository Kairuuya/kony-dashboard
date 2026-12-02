import { useState, type FormEvent } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ShieldCheck } from 'lucide-react'
import { Navigate, useNavigate } from 'react-router-dom'
import { PasswordInput } from '../../components/ui/password-input'
import { PageSkeleton } from '../../components/ui/query-states'
import { fetchSetupStatus, setupInitialAdmin } from './api'
import { CURRENT_USER_QUERY_KEY, useCurrentUser } from './use-current-user'

export function SetupPage() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const { user, isLoading: userLoading } = useCurrentUser()

  const setupQuery = useQuery({
    queryKey: ['auth', 'setup'],
    queryFn: fetchSetupStatus,
    staleTime: 30_000,
  })

  const [email, setEmail] = useState('')
  const [username, setUsername] = useState('')
  const [displayName, setDisplayName] = useState('')
  const [password, setPassword] = useState('')
  const [setupToken, setSetupToken] = useState('')
  const [formError, setFormError] = useState<string | null>(null)

  const setupMutation = useMutation({
    mutationFn: setupInitialAdmin,
    onSuccess: (authenticatedUser) => {
      queryClient.setQueryData(CURRENT_USER_QUERY_KEY, authenticatedUser)
      void queryClient.invalidateQueries({ queryKey: ['auth', 'setup'] })
      navigate('/', { replace: true })
    },
    onError: (err) => {
      setFormError(
        err instanceof Error
          ? err.message
          : 'Failed to create initial administrator.',
      )
    },
  })

  if (!userLoading && user) {
    return <Navigate to="/" replace />
  }

  if (setupQuery.data && !setupQuery.data.needsSetup) {
    return <Navigate to="/login" replace />
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setFormError(null)
    if (!email.trim() || !displayName.trim()) {
      setFormError('Email and display name are required.')
      return
    }
    if (password.length < 8) {
      setFormError('Password must be at least 8 characters.')
      return
    }
    if (setupQuery.data?.requiresToken && !setupToken.trim()) {
      setFormError('Initial setup token is required.')
      return
    }

    setupMutation.mutate({
      email: email.trim(),
      username: username.trim() || undefined,
      displayName: displayName.trim(),
      password,
      setupToken: setupToken.trim() || undefined,
    })
  }

  const webSetupDisabled =
    setupQuery.data?.needsSetup && !setupQuery.data.webSetupEnabled

  return (
    <div
      data-testid="setup-page"
      className="flex min-h-screen items-center justify-center bg-[#F6F7F9] px-4 py-12"
    >
      <div className="w-full max-w-md rounded-xl border border-slate-200/90 bg-white p-8 shadow-[0_1px_3px_rgba(15,23,42,0.06)]">
        <div className="border-b border-slate-100 pb-5">
          <div className="inline-flex items-center gap-1.5 rounded-md bg-blue-50 px-2.5 py-1 text-xs font-medium text-blue-700">
            <ShieldCheck className="h-3.5 w-3.5" />
            <span>First-time setup</span>
          </div>
          <h1 className="mt-2.5 text-xl font-semibold tracking-tight text-slate-900">
            Create Initial Administrator
          </h1>
          <p className="mt-1 text-xs text-slate-500">
            This one-time form registers the first admin account and locks
            permanently once completed.
          </p>
        </div>

        {setupQuery.isLoading ? (
          <div className="mt-5">
            <PageSkeleton rows={3} />
          </div>
        ) : webSetupDisabled ? (
          <div className="mt-5 space-y-2.5 rounded-lg border border-amber-200 bg-amber-50 p-4 text-xs text-amber-900">
            <p className="font-semibold">
              Web setup is disabled in production without{' '}
              <span className="font-mono">INITIAL_SETUP_TOKEN</span>.
            </p>
            <p>
              Create the first admin from the server CLI using{' '}
              <span className="font-mono">bootstrap-admin</span> or configure{' '}
              <span className="font-mono">INITIAL_SETUP_TOKEN</span> in{' '}
              <span className="font-mono">deploy/.env</span>.
            </p>
          </div>
        ) : (
          <form onSubmit={handleSubmit} className="mt-5 space-y-4" noValidate>
            {formError && (
              <div
                role="alert"
                className="rounded-lg border border-red-200 bg-red-50 px-3.5 py-2.5 text-xs font-medium text-red-800"
              >
                {formError}
              </div>
            )}

            <div>
              <label
                htmlFor="setup-email"
                className="block text-xs font-medium text-slate-700"
              >
                Admin Email
              </label>
              <input
                id="setup-email"
                type="email"
                required
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="admin@company.com"
                className="mt-1.5 block w-full rounded-lg border border-slate-300 px-3.5 py-2 text-sm text-slate-900 transition focus:border-blue-600 focus:outline-none"
              />
            </div>

            <div>
              <label
                htmlFor="setup-username"
                className="block text-xs font-medium text-slate-700"
              >
                Username (optional)
              </label>
              <input
                id="setup-username"
                type="text"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                placeholder="admin"
                className="mt-1.5 block w-full rounded-lg border border-slate-300 px-3.5 py-2 text-sm text-slate-900 transition focus:border-blue-600 focus:outline-none"
              />
            </div>

            <div>
              <label
                htmlFor="setup-name"
                className="block text-xs font-medium text-slate-700"
              >
                Display Name
              </label>
              <input
                id="setup-name"
                type="text"
                required
                value={displayName}
                onChange={(e) => setDisplayName(e.target.value)}
                placeholder="System Admin"
                className="mt-1.5 block w-full rounded-lg border border-slate-300 px-3.5 py-2 text-sm text-slate-900 transition focus:border-blue-600 focus:outline-none"
              />
            </div>

            <div>
              <label
                htmlFor="setup-password"
                className="block text-xs font-medium text-slate-700"
              >
                Password (min. 8 characters)
              </label>
              <div className="mt-1.5">
                <PasswordInput
                  id="setup-password"
                  required
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                />
              </div>
            </div>

            {setupQuery.data?.requiresToken && (
              <div>
                <label
                  htmlFor="setup-token"
                  className="block text-xs font-medium text-slate-700"
                >
                  Initial Setup Token
                </label>
                <input
                  id="setup-token"
                  type="password"
                  required
                  value={setupToken}
                  onChange={(e) => setSetupToken(e.target.value)}
                  placeholder="INITIAL_SETUP_TOKEN from deploy/.env"
                  className="mt-1.5 block w-full rounded-lg border border-slate-300 px-3.5 py-2 text-sm text-slate-900 transition focus:border-blue-600 focus:outline-none"
                />
              </div>
            )}

            <button
              type="submit"
              disabled={setupMutation.isPending}
              className="w-full rounded-lg bg-[#0F172A] px-4 py-2.5 text-sm font-medium text-white shadow-xs transition hover:bg-slate-800 disabled:opacity-50"
            >
              {setupMutation.isPending
                ? 'Creating Admin...'
                : 'Create Admin & Continue'}
            </button>
          </form>
        )}
      </div>
    </div>
  )
}
