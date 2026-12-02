import { useState, type FormEvent } from 'react'
import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query'
import { KeyRound } from 'lucide-react'
import { ConfirmModal } from '../../components/ui/confirm-modal'
import { Modal } from '../../components/ui/modal'
import { PaginationBar } from '../../components/ui/pagination-bar'
import { PasswordInput } from '../../components/ui/password-input'
import { ErrorBanner, TableSkeleton } from '../../components/ui/query-states'
import { useToast } from '../../components/ui/toast'
import type { UserRole } from '../auth/types'
import {
  createAdminUser,
  listAdminUsers,
  resetAdminUserPassword,
  updateAdminUser,
} from './api'
import type { AdminUser, AdminUserPage } from './types'

const ROLE_OPTIONS: Array<{ value: UserRole; label: string }> = [
  { value: 'viewer', label: 'Viewer' },
  { value: 'production_manager', label: 'Production Manager' },
  { value: 'admin', label: 'Admin' },
]

interface PendingUserConfirm {
  user: AdminUser
  patch: { role?: UserRole; isActive?: boolean }
  title: string
  description: string
  tone: 'danger' | 'primary'
}

export function UsersPage() {
  const queryClient = useQueryClient()
  const toast = useToast()
  const [page, setPage] = useState(1)
  const [email, setEmail] = useState('')
  const [username, setUsername] = useState('')
  const [displayName, setDisplayName] = useState('')
  const [role, setRole] = useState<UserRole>('viewer')
  const [initialPassword, setInitialPassword] = useState('')
  const [errorMsg, setErrorMsg] = useState<string | null>(null)
  const [successMsg, setSuccessMsg] = useState<string | null>(null)

  const [resetTarget, setResetTarget] = useState<AdminUser | null>(null)
  const [newPassword, setNewPassword] = useState('')
  const [pendingConfirm, setPendingConfirm] =
    useState<PendingUserConfirm | null>(null)

  const usersQuery = useQuery({
    queryKey: ['admin', 'users', page],
    queryFn: () => listAdminUsers(page, 25),
    placeholderData: keepPreviousData,
  })

  const createMutation = useMutation({
    mutationFn: createAdminUser,
    onSuccess: (created) => {
      setErrorMsg(null)
      setEmail('')
      setUsername('')
      setDisplayName('')
      setInitialPassword('')
      toast.success('User provisioned', `${created.displayName} (${created.email})`)
      void queryClient.invalidateQueries({ queryKey: ['admin', 'users'] })
      void queryClient.invalidateQueries({ queryKey: ['admin', 'audit-logs'] })
    },
    onError: (err) => {
      setErrorMsg(err instanceof Error ? err.message : 'Failed to create user.')
    },
  })

  const updateMutation = useMutation({
    mutationFn: ({
      id,
      patch,
    }: {
      id: string
      patch: { role?: UserRole; isActive?: boolean }
    }) => updateAdminUser(id, patch),
    onMutate: async ({ id, patch }) => {
      await queryClient.cancelQueries({ queryKey: ['admin', 'users', page] })
      const previous = queryClient.getQueryData<AdminUserPage>([
        'admin',
        'users',
        page,
      ])
      if (previous) {
        queryClient.setQueryData<AdminUserPage>(
          ['admin', 'users', page],
          {
            ...previous,
            items: previous.items.map((u) =>
              u.id === id ? { ...u, ...patch } : u,
            ),
          },
        )
      }
      return { previous }
    },
    onSuccess: (updated) => {
      setErrorMsg(null)
      setPendingConfirm(null)
      toast.success(
        'User updated',
        `${updated.displayName} · ${updated.isActive ? 'Active' : 'Disabled'}`,
      )
      void queryClient.invalidateQueries({ queryKey: ['admin', 'users'] })
    },
    onError: (err, _vars, context) => {
      if (context?.previous) {
        queryClient.setQueryData(['admin', 'users', page], context.previous)
      }
      setPendingConfirm(null)
      setErrorMsg(err instanceof Error ? err.message : 'Failed to update user.')
    },
  })

  const resetMutation = useMutation({
    mutationFn: ({ id, pw }: { id: string; pw: string }) =>
      resetAdminUserPassword(id, pw),
    onSuccess: () => {
      const targetName = resetTarget?.displayName ?? 'User'
      setResetTarget(null)
      setNewPassword('')
      setErrorMsg(null)
      const msg = `Password updated for ${targetName}. Active sessions have been revoked.`
      setSuccessMsg(msg)
      toast.success('Password updated', msg)
      void queryClient.invalidateQueries({ queryKey: ['admin', 'users'] })
    },
    onError: (err) => {
      setErrorMsg(
        err instanceof Error ? err.message : 'Failed to reset password.',
      )
    },
  })

  function handleCreate(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setErrorMsg(null)
    if (!email.trim() || !displayName.trim()) {
      setErrorMsg('Email and display name are required.')
      return
    }
    if (initialPassword.length < 8) {
      setErrorMsg('Initial password must be at least 8 characters.')
      return
    }

    createMutation.mutate({
      email: email.trim(),
      username: username.trim() ? username.trim() : null,
      displayName: displayName.trim(),
      role,
      initialPassword,
    })
  }

  function requestRoleChange(u: AdminUser, nextRole: UserRole) {
    if (nextRole === u.role) return
    if (nextRole === 'admin') {
      setPendingConfirm({
        user: u,
        patch: { role: nextRole },
        title: 'Promote User to Admin?',
        description: `${u.displayName} (${u.email}) will gain full administrative access, including user and settings management.`,
        tone: 'primary',
      })
      return
    }
    updateMutation.mutate({ id: u.id, patch: { role: nextRole } })
  }

  function requestToggleActive(u: AdminUser) {
    if (u.isActive) {
      setPendingConfirm({
        user: u,
        patch: { isActive: false },
        title: 'Disable User Account?',
        description: `${u.displayName} (${u.email}) will be signed out immediately and unable to log in until re-enabled.`,
        tone: 'danger',
      })
      return
    }
    updateMutation.mutate({ id: u.id, patch: { isActive: true } })
  }

  const users = usersQuery.data?.items ?? []
  const totalItems = usersQuery.data?.totalItems ?? 0
  const totalPages = Math.max(1, Math.ceil(totalItems / 25))

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-xl font-semibold tracking-tight text-slate-900">
          User Management
        </h1>
        <p className="mt-1 text-xs text-slate-500">
          Create company accounts with email, optional username, and initial
          password. Google OAuth automatically binds by email on sign-in.
        </p>
      </div>

      {successMsg && (
        <div className="rounded-xl border border-emerald-200 bg-emerald-50 px-3.5 py-2.5 text-xs font-medium text-emerald-800">
          {successMsg}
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

      {usersQuery.isError && (
        <ErrorBanner
          message="Unable to load users list."
          onRetry={() => {
            void usersQuery.refetch()
          }}
        />
      )}

      <form
        onSubmit={handleCreate}
        className="rounded-xl border border-slate-200/90 bg-white p-5 shadow-[0_1px_2px_rgba(15,23,42,0.04)] space-y-4"
      >
        <h2 className="text-sm font-semibold text-slate-900">
          Provision New User
        </h2>
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
          <div>
            <label
              htmlFor="new-user-email"
              className="block text-[11px] font-medium text-slate-600"
            >
              Email
            </label>
            <input
              id="new-user-email"
              type="email"
              required
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              className="mt-1 w-full rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
            />
          </div>

          <div>
            <label
              htmlFor="new-user-username"
              className="block text-[11px] font-medium text-slate-600"
            >
              Username (optional)
            </label>
            <input
              id="new-user-username"
              type="text"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              className="mt-1 w-full rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
            />
          </div>

          <div>
            <label
              htmlFor="new-user-name"
              className="block text-[11px] font-medium text-slate-600"
            >
              Display Name
            </label>
            <input
              id="new-user-name"
              type="text"
              required
              value={displayName}
              onChange={(e) => setDisplayName(e.target.value)}
              className="mt-1 w-full rounded-lg border border-slate-300 px-2.5 py-1.5 text-xs"
            />
          </div>

          <div>
            <label
              htmlFor="new-user-role"
              className="block text-[11px] font-medium text-slate-600"
            >
              Role
            </label>
            <select
              id="new-user-role"
              value={role}
              onChange={(e) => setRole(e.target.value as UserRole)}
              className="mt-1 w-full rounded-lg border border-slate-300 bg-white px-2.5 py-1.5 text-xs"
            >
              {ROLE_OPTIONS.map((opt) => (
                <option key={opt.value} value={opt.value}>
                  {opt.label}
                </option>
              ))}
            </select>
          </div>
        </div>

        <div className="flex flex-wrap items-end justify-between gap-3">
          <div className="w-full max-w-xs">
            <label
              htmlFor="new-user-password"
              className="block text-[11px] font-medium text-slate-600"
            >
              Initial Password (min 8 chars)
            </label>
            <div className="mt-1">
              <PasswordInput
                id="new-user-password"
                required
                value={initialPassword}
                onChange={(e) => setInitialPassword(e.target.value)}
                inputClassName="w-full rounded-lg border border-slate-300 px-2.5 py-1.5 pr-8 text-xs text-slate-900"
              />
            </div>
          </div>

          <button
            type="submit"
            disabled={createMutation.isPending}
            className="rounded-lg bg-[var(--color-brand-ink)] px-4 py-2 text-xs font-medium text-white transition hover:bg-slate-800 active:scale-[0.98] disabled:opacity-50"
          >
            {createMutation.isPending ? 'Creating...' : 'Create User'}
          </button>
        </div>
      </form>

      <div className="overflow-x-auto rounded-xl border border-slate-200/90 bg-white shadow-[0_1px_2px_rgba(15,23,42,0.04)]">
        <table className="w-full text-left text-xs">
          <thead className="border-b border-slate-200 bg-slate-50/90 text-slate-600">
            <tr>
              <th className="px-4 py-3 font-semibold">User</th>
              <th className="px-4 py-3 font-semibold">Role</th>
              <th className="px-4 py-3 font-semibold">Auth Methods</th>
              <th className="px-4 py-3 font-semibold">Status</th>
              <th className="px-4 py-3 text-right font-semibold">Actions</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {usersQuery.isLoading && <TableSkeleton rows={5} colSpan={5} />}
            {users.map((u) => (
              <tr key={u.id} className="transition-colors hover:bg-slate-50/80">
                <td className="px-4 py-2.5">
                  <p className="font-medium text-slate-900">{u.displayName}</p>
                  <p className="text-[11px] text-slate-500">
                    {u.email}
                    {u.username ? ` · @${u.username}` : ''}
                  </p>
                </td>
                <td className="px-4 py-2.5">
                  <select
                    aria-label={`Role for ${u.email}`}
                    value={u.role}
                    disabled={updateMutation.isPending}
                    onChange={(e) =>
                      requestRoleChange(u, e.target.value as UserRole)
                    }
                    className="rounded-lg border border-slate-300 bg-white px-2 py-1 text-xs disabled:opacity-50"
                  >
                    {ROLE_OPTIONS.map((opt) => (
                      <option key={opt.value} value={opt.value}>
                        {opt.label}
                      </option>
                    ))}
                  </select>
                </td>
                <td className="px-4 py-2.5 text-slate-600">
                  {[
                    u.hasPassword ? 'Password' : null,
                    u.hasGoogleLinked ? 'Google' : null,
                  ]
                    .filter(Boolean)
                    .join(', ') || 'Pre-provisioned'}
                </td>
                <td className="px-4 py-2.5">
                  <span
                    className={`inline-flex rounded-full px-2.5 py-0.5 text-[11px] font-medium ${
                      u.isActive
                        ? 'bg-emerald-50 text-emerald-800'
                        : 'bg-slate-100 text-slate-600'
                    }`}
                  >
                    {u.isActive ? 'Active' : 'Disabled'}
                  </span>
                </td>
                <td className="px-4 py-2.5 text-right space-x-2">
                  <button
                    type="button"
                    disabled={updateMutation.isPending}
                    onClick={() => {
                      setErrorMsg(null)
                      setSuccessMsg(null)
                      setNewPassword('')
                      setResetTarget(u)
                    }}
                    className="inline-flex items-center gap-1 rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-xs font-medium text-slate-700 transition hover:bg-slate-50 hover:text-slate-900 disabled:opacity-50"
                  >
                    <KeyRound className="h-3 w-3" />
                    <span>Set Password</span>
                  </button>
                  <button
                    type="button"
                    disabled={updateMutation.isPending}
                    onClick={() => requestToggleActive(u)}
                    className="rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-xs font-medium text-slate-700 transition hover:bg-slate-50 hover:text-slate-900 disabled:opacity-50"
                  >
                    {u.isActive ? 'Disable' : 'Enable'}
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <Modal
        open={Boolean(resetTarget)}
        title="Set / Reset Password"
        description={
          resetTarget
            ? `${resetTarget.displayName} (${resetTarget.email}) · revokes active sessions`
            : undefined
        }
        onClose={() => {
          setResetTarget(null)
          setNewPassword('')
        }}
      >
        <form
          onSubmit={(e) => {
            e.preventDefault()
            if (!resetTarget || newPassword.length < 8) {
              return
            }
            resetMutation.mutate({ id: resetTarget.id, pw: newPassword })
          }}
          className="space-y-4"
        >
          <div>
            <label
              htmlFor="modal-new-password"
              className="block text-xs font-medium text-slate-700"
            >
              New Password (min. 8 characters)
            </label>
            <div className="mt-1.5">
              <PasswordInput
                id="modal-new-password"
                autoFocus
                required
                minLength={8}
                value={newPassword}
                onChange={(e) => setNewPassword(e.target.value)}
                placeholder="Enter strong password..."
              />
            </div>
          </div>

          <div className="flex items-center justify-end gap-2 pt-1">
            <button
              type="button"
              onClick={() => {
                setResetTarget(null)
                setNewPassword('')
              }}
              className="rounded-lg border border-slate-300 bg-white px-3.5 py-2 text-xs font-medium text-slate-700 transition hover:bg-slate-50"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={newPassword.length < 8 || resetMutation.isPending}
              className="rounded-lg bg-[var(--color-brand-ink)] px-4 py-2 text-xs font-medium text-white transition hover:bg-slate-800 active:scale-[0.98] disabled:opacity-50"
            >
              {resetMutation.isPending ? 'Saving...' : 'Save Password'}
            </button>
          </div>
        </form>
      </Modal>

      <ConfirmModal
        open={Boolean(pendingConfirm)}
        title={pendingConfirm?.title ?? ''}
        description={pendingConfirm?.description}
        tone={pendingConfirm?.tone ?? 'primary'}
        confirmLabel="Confirm"
        isPending={updateMutation.isPending}
        onCancel={() => setPendingConfirm(null)}
        onConfirm={() => {
          if (pendingConfirm) {
            updateMutation.mutate({
              id: pendingConfirm.user.id,
              patch: pendingConfirm.patch,
            })
          }
        }}
      />

      {totalItems > 25 && (
        <PaginationBar
          page={page}
          totalPages={totalPages}
          totalItems={totalItems}
          isFetching={usersQuery.isFetching}
          onPageChange={setPage}
        />
      )}
    </div>
  )
}
