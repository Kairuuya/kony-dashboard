import { useMutation, useQueryClient } from '@tanstack/react-query'
import {
  ChevronDown,
  ChevronRight,
  KeyRound,
  LogOut,
  Menu,
  Search,
  Settings,
  Users,
} from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { logoutSession } from '../../features/auth/api'
import type { CurrentUser, UserRole } from '../../features/auth/types'
import { CURRENT_USER_QUERY_KEY } from '../../features/auth/use-current-user'
import { NAVIGATION_SECTIONS } from '../sidebar/navigation-items'

interface AppHeaderProps {
  user: CurrentUser
  onOpenMobileMenu: () => void
  onOpenCommandPalette?: () => void
}

const ROLE_LABELS: Record<UserRole, string> = {
  admin: 'Admin',
  production_manager: 'Production Manager',
  viewer: 'Viewer',
}

function getInitials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean)
  const first = parts[0]
  if (!first) {
    return 'U'
  }
  const last = parts[parts.length - 1]
  if (parts.length === 1 || !last) {
    return first.slice(0, 2).toUpperCase()
  }
  return `${first[0] ?? ''}${last[0] ?? ''}`.toUpperCase()
}

function resolveRouteBreadcrumb(pathname: string): {
  section: string
  page: string
} {
  for (const section of NAVIGATION_SECTIONS) {
    for (const item of section.items) {
      if (item.to === pathname) {
        return { section: section.title, page: item.label }
      }
    }
  }
  if (pathname.startsWith('/orders/')) {
    const code = decodeURIComponent(pathname.slice('/orders/'.length))
    return { section: 'Monitoring', page: `Order ${code}` }
  }
  if (pathname === '/imports/new') {
    return { section: 'Data & Imports', page: 'Import New File' }
  }
  if (pathname.startsWith('/imports/')) {
    return { section: 'Data & Imports', page: 'Review Batch' }
  }
  if (pathname === '/account') {
    return { section: 'Account', page: 'Account & Password' }
  }
  return { section: 'Workspace', page: 'Production Monitor' }
}

export function AppHeader({
  user,
  onOpenMobileMenu,
  onOpenCommandPalette,
}: AppHeaderProps) {
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const queryClient = useQueryClient()
  const [menuOpen, setMenuOpen] = useState(false)
  const menuRef = useRef<HTMLDivElement>(null)

  const breadcrumb = resolveRouteBreadcrumb(pathname)

  const logoutMutation = useMutation({
    mutationFn: logoutSession,
    onSettled: () => {
      setMenuOpen(false)
      // Navigate to /login before clearing auth cache so ProtectedRoute does not
      // append ?redirectTo=<previous-admin-page> on an intentional sign-out.
      navigate('/login', { replace: true })
      window.setTimeout(() => {
        queryClient.setQueryData(CURRENT_USER_QUERY_KEY, null)
      }, 0)
    },
  })

  useEffect(() => {
    if (!menuOpen) return
    function onPointerDown(event: MouseEvent) {
      if (menuRef.current && !menuRef.current.contains(event.target as Node)) {
        setMenuOpen(false)
      }
    }
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') {
        setMenuOpen(false)
      }
    }
    document.addEventListener('mousedown', onPointerDown)
    window.addEventListener('keydown', onKeyDown)
    return () => {
      document.removeEventListener('mousedown', onPointerDown)
      window.removeEventListener('keydown', onKeyDown)
    }
  }, [menuOpen])

  return (
    <header className="sticky top-0 z-30 flex h-15 items-center justify-between border-b border-slate-200/90 bg-white/90 px-4 backdrop-blur-sm lg:px-7">
      <div className="flex min-w-0 items-center gap-3">
        <button
          type="button"
          onClick={onOpenMobileMenu}
          aria-label="Open navigation menu"
          className="rounded-lg border border-slate-200 bg-white p-2 text-slate-600 transition hover:bg-slate-100 hover:text-slate-900 lg:hidden"
        >
          <Menu className="h-4 w-4" />
        </button>

        <nav
          aria-label="Breadcrumb"
          className="flex min-w-0 items-center gap-1.5 text-xs"
        >
          <span className="hidden text-slate-400 sm:inline">
            {breadcrumb.section}
          </span>
          <ChevronRight className="hidden h-3.5 w-3.5 shrink-0 text-slate-300 sm:inline" />
          <span className="truncate font-semibold text-slate-800">
            {breadcrumb.page}
          </span>
        </nav>
      </div>

      <div className="flex items-center gap-2.5 sm:gap-3">
        {onOpenCommandPalette && (
          <>
            <button
              type="button"
              onClick={onOpenCommandPalette}
              aria-label="Quick jump search"
              className="rounded-lg border border-slate-200 bg-slate-50/80 p-2 text-slate-600 transition hover:bg-white hover:text-slate-900 sm:hidden"
            >
              <Search className="h-4 w-4" />
            </button>
            <button
              type="button"
              onClick={onOpenCommandPalette}
              className="hidden items-center gap-2 rounded-lg border border-slate-200 bg-slate-50/80 px-2.5 py-1.5 text-xs text-slate-500 transition hover:border-slate-300 hover:bg-white hover:text-slate-800 sm:inline-flex"
            >
              <Search className="h-3.5 w-3.5" />
              <span>Quick jump...</span>
              <kbd className="rounded border border-slate-200 bg-white px-1.5 py-0.5 text-[10px] font-medium text-slate-500">
                Ctrl K
              </kbd>
            </button>
          </>
        )}

        <div ref={menuRef} className="relative">
          <button
            type="button"
            aria-label="Account menu"
            aria-haspopup="menu"
            aria-expanded={menuOpen}
            onClick={() => setMenuOpen((prev) => !prev)}
            className="flex items-center gap-2 rounded-xl border border-transparent px-1.5 py-1 text-left transition hover:border-slate-200 hover:bg-slate-50"
          >
            <div
              aria-hidden="true"
              className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-[var(--color-brand-ink)] text-[11px] font-semibold text-white"
            >
              {getInitials(user.displayName)}
            </div>
            <div className="hidden sm:block">
              <p className="text-xs font-semibold leading-tight text-slate-900">
                {user.displayName}
              </p>
              <p className="text-[11px] leading-tight text-slate-500">
                {ROLE_LABELS[user.role] ?? user.role}
              </p>
            </div>
            <ChevronDown
              className={`h-3.5 w-3.5 text-slate-400 transition-transform duration-150 ${
                menuOpen ? 'rotate-180' : ''
              }`}
            />
          </button>

          {menuOpen && (
            <div
              role="menu"
              aria-label="Account actions"
              className="animate-modal-panel absolute right-0 top-full z-40 mt-2 w-60 overflow-hidden rounded-xl border border-slate-200 bg-white shadow-xl"
            >
              <div className="border-b border-slate-100 bg-slate-50/70 px-3.5 py-2.5">
                <p className="truncate text-xs font-semibold text-slate-900">
                  {user.displayName}
                </p>
                <p className="truncate text-[11px] text-slate-500">
                  {user.email}
                </p>
                <span className="mt-1.5 inline-flex rounded-full border border-slate-200 bg-white px-2 py-0.5 text-[10px] font-medium text-slate-700">
                  {ROLE_LABELS[user.role] ?? user.role}
                </span>
              </div>

              <div className="border-b border-slate-100 p-1.5">
                <Link
                  role="menuitem"
                  to="/account"
                  onClick={() => setMenuOpen(false)}
                  className="flex items-center gap-2 rounded-lg px-2.5 py-1.5 text-xs text-slate-700 transition hover:bg-slate-100 hover:text-slate-900"
                >
                  <KeyRound className="h-3.5 w-3.5 text-slate-400" />
                  <span>Account &amp; Password</span>
                </Link>
                {user.role === 'admin' && (
                  <>
                    <Link
                      role="menuitem"
                      to="/admin/users"
                      onClick={() => setMenuOpen(false)}
                      className="flex items-center gap-2 rounded-lg px-2.5 py-1.5 text-xs text-slate-700 transition hover:bg-slate-100 hover:text-slate-900"
                    >
                      <Users className="h-3.5 w-3.5 text-slate-400" />
                      <span>User Management</span>
                    </Link>
                    <Link
                      role="menuitem"
                      to="/admin/settings"
                      onClick={() => setMenuOpen(false)}
                      className="flex items-center gap-2 rounded-lg px-2.5 py-1.5 text-xs text-slate-700 transition hover:bg-slate-100 hover:text-slate-900"
                    >
                      <Settings className="h-3.5 w-3.5 text-slate-400" />
                      <span>Settings</span>
                    </Link>
                  </>
                )}
              </div>

              <div className="p-1.5">
                <button
                  type="button"
                  role="menuitem"
                  disabled={logoutMutation.isPending}
                  onClick={() => logoutMutation.mutate()}
                  className="flex w-full items-center gap-2 rounded-lg px-2.5 py-1.5 text-left text-xs font-medium text-red-700 transition hover:bg-red-50 disabled:opacity-60"
                >
                  <LogOut className="h-3.5 w-3.5" />
                  <span>
                    {logoutMutation.isPending ? 'Signing out...' : 'Sign out'}
                  </span>
                </button>
              </div>
            </div>
          )}
        </div>
      </div>
    </header>
  )
}
