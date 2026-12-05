import { useMutation, useQueryClient } from '@tanstack/react-query'
import { CheckCircle2, KeyRound, ShieldCheck } from 'lucide-react'
import { type FormEvent, useState } from 'react'
import { PasswordInput } from '../../components/ui/password-input'
import { useToast } from '../../components/ui/toast'
import { changeOwnPassword } from './api'
import type { UserRole } from './types'
import { CURRENT_USER_QUERY_KEY, useCurrentUser } from './use-current-user'

const ROLE_LABELS: Record<UserRole, string> = {
  admin: 'Admin',
  production_manager: 'Production Manager',
  viewer: 'Viewer',
}

export function AccountPage() {
  const { user } = useCurrentUser()
  const queryClient = useQueryClient()
  const toast = useToast()

  const [currentPassword, setCurrentPassword] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [errorMsg, setErrorMsg] = useState<string | null>(null)

  const hasPassword = user?.hasPassword !== false

  const changePasswordMutation = useMutation({
    mutationFn: changeOwnPassword,
    onSuccess: () => {
      setErrorMsg(null)
      setCurrentPassword('')
      setNewPassword('')
      setConfirmPassword('')
      toast.success('Password updated', 'Your new password is now active.')
      void queryClient.invalidateQueries({ queryKey: CURRENT_USER_QUERY_KEY })
    },
    onError: (err) => {
      setErrorMsg(
        err instanceof Error ? err.message : 'Failed to update password.',
      )
    },
  })

  if (!user) {
    return null
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setErrorMsg(null)

    if (hasPassword && !currentPassword) {
      setErrorMsg('Please enter your current password.')
      return
    }
    if (newPassword.length < 8) {
      setErrorMsg('New password must be at least 8 characters.')
      return
    }
    if (newPassword !== confirmPassword) {
      setErrorMsg('New password and confirmation do not match.')
      return
    }

    changePasswordMutation.mutate({
      currentPassword: hasPassword ? currentPassword : '',
      newPassword,
    })
  }

  return (
    <div className="mx-auto max-w-3xl space-y-6">
      <div>
        <h1 className="text-xl font-semibold tracking-tight text-slate-900">
          Account &amp; Password
        </h1>
        <p className="mt-1 text-xs text-slate-500">
          View your provisioned account details, Google sign-in status, and
          update your personal password.
        </p>
      </div>

      <section className="rounded-xl border border-slate-200/90 bg-white p-5 shadow-[0_1px_2px_rgba(15,23,42,0.04)] space-y-4">
        <div className="flex items-center justify-between border-b border-slate-100 pb-3">
          <div className="flex items-center gap-2">
            <ShieldCheck className="h-4 w-4 text-blue-600" />
            <h2 className="text-sm font-semibold text-slate-900">
              Provisioned Profile
            </h2>
          </div>
          <span className="inline-flex rounded-full border border-slate-200 bg-slate-50 px-2.5 py-0.5 text-[11px] font-medium text-slate-700">
            {ROLE_LABELS[user.role] ?? user.role}
          </span>
        </div>

        <dl className="grid grid-cols-1 gap-4 text-xs sm:grid-cols-2">
          <div>
            <dt className="text-slate-500">Display Name</dt>
            <dd className="mt-0.5 font-medium text-slate-900">
              {user.displayName}
            </dd>
          </div>
          <div>
            <dt className="text-slate-500">Company Email</dt>
            <dd className="mt-0.5 font-mono text-slate-900">{user.email}</dd>
          </div>
          <div>
            <dt className="text-slate-500">Username</dt>
            <dd className="mt-0.5 font-mono text-slate-900">
              {user.username ? `@${user.username}` : '—'}
            </dd>
          </div>
          <div>
            <dt className="text-slate-500">Google OAuth Binding</dt>
            <dd className="mt-1">
              {user.hasGoogleLinked ? (
                <span className="inline-flex items-center gap-1 rounded-full border border-emerald-200 bg-emerald-50 px-2.5 py-0.5 text-[11px] font-medium text-emerald-800">
                  <CheckCircle2 className="h-3 w-3" />
                  <span>Linked to Google</span>
                </span>
              ) : (
                <span className="inline-flex rounded-full border border-slate-200 bg-slate-50 px-2.5 py-0.5 text-[11px] font-medium text-slate-600">
                  Not linked yet
                </span>
              )}
            </dd>
          </div>
        </dl>

        <p className="rounded-lg border border-slate-100 bg-slate-50/80 px-3 py-2 text-[11px] text-slate-600">
          Account identity, email, and role are managed centrally by an
          administrator. Google OAuth automatically binds when you sign in with
          Google using your provisioned email ({user.email}).
        </p>
      </section>

      <section className="rounded-xl border border-slate-200/90 bg-white p-5 shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
        <div className="flex items-center gap-2 border-b border-slate-100 pb-3">
          <KeyRound className="h-4 w-4 text-slate-600" />
          <h2 className="text-sm font-semibold text-slate-900">
            {hasPassword ? 'Change Password' : 'Set Local Password'}
          </h2>
        </div>

        <form onSubmit={handleSubmit} className="mt-4 space-y-4">
          {errorMsg && (
            <div
              role="alert"
              className="rounded-lg border border-red-200 bg-red-50 px-3.5 py-2.5 text-xs text-red-800"
            >
              {errorMsg}
            </div>
          )}

          {hasPassword && (
            <div>
              <label
                htmlFor="account-current-password"
                className="block text-xs font-medium text-slate-700"
              >
                Current Password
              </label>
              <div className="mt-1.5 max-w-sm">
                <PasswordInput
                  id="account-current-password"
                  autoComplete="current-password"
                  required
                  value={currentPassword}
                  onChange={(e) => setCurrentPassword(e.target.value)}
                />
              </div>
            </div>
          )}

          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <div>
              <label
                htmlFor="account-new-password"
                className="block text-xs font-medium text-slate-700"
              >
                New Password (min. 8 characters)
              </label>
              <div className="mt-1.5">
                <PasswordInput
                  id="account-new-password"
                  autoComplete="new-password"
                  required
                  minLength={8}
                  value={newPassword}
                  onChange={(e) => setNewPassword(e.target.value)}
                />
              </div>
            </div>

            <div>
              <label
                htmlFor="account-confirm-password"
                className="block text-xs font-medium text-slate-700"
              >
                Confirm New Password
              </label>
              <div className="mt-1.5">
                <PasswordInput
                  id="account-confirm-password"
                  autoComplete="new-password"
                  required
                  minLength={8}
                  value={confirmPassword}
                  onChange={(e) => setConfirmPassword(e.target.value)}
                />
              </div>
            </div>
          </div>

          <div className="flex justify-end pt-1">
            <button
              type="submit"
              disabled={changePasswordMutation.isPending}
              className="rounded-lg bg-[var(--color-brand-ink)] px-4 py-2 text-xs font-medium text-white transition hover:bg-slate-800 active:scale-[0.98] disabled:opacity-50"
            >
              {changePasswordMutation.isPending
                ? 'Saving...'
                : hasPassword
                  ? 'Update Password'
                  : 'Save Password'}
            </button>
          </div>
        </form>
      </section>
    </div>
  )
}
