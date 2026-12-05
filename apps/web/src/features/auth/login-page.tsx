import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  AlertCircle,
  Eye,
  EyeOff,
  Loader2,
  Lock,
  ShieldCheck,
} from 'lucide-react'
import { type FormEvent, type MouseEvent, useState } from 'react'
import { Navigate, useNavigate, useSearchParams } from 'react-router-dom'
import {
  fetchAuthProviders,
  fetchSetupStatus,
  getGoogleLoginUrl,
  loginWithPassword,
} from './api'
import { CURRENT_USER_QUERY_KEY, useCurrentUser } from './use-current-user'

const OAUTH_ERROR_MESSAGES: Record<string, string> = {
  account_not_provisioned:
    'Your Google account is not provisioned yet. Contact an administrator to create your access.',
  account_disabled:
    'Your account is currently disabled. Contact an administrator.',
  google_oauth_cancelled: 'Google sign-in was cancelled.',
  google_verification_failed: 'Could not verify Google sign-in response.',
  invalid_oauth_state: 'Sign-in session expired. Please try again.',
  google_disabled: 'Google sign-in is not enabled on this server.',
}

interface PreviewSeries {
  id: 'all' | 'assembly' | 'finishing'
  label: string
  completionPct: number
  onTargetText: string
  activeOrders: string
  bars: Array<{ shift: string; actual: number; target: number }>
}

const DEFAULT_PREVIEW_SERIES: PreviewSeries = {
  id: 'all',
  label: 'All Lines',
  completionPct: 94,
  onTargetText: '94.2% on-target',
  activeOrders: '128 active orders',
  bars: [
    { shift: 'Mon', actual: 82, target: 88 },
    { shift: 'Tue', actual: 90, target: 90 },
    { shift: 'Wed', actual: 86, target: 92 },
    { shift: 'Thu', actual: 95, target: 92 },
    { shift: 'Fri', actual: 91, target: 94 },
    { shift: 'Sat', actual: 96, target: 94 },
    { shift: 'Sun', actual: 94, target: 95 },
  ],
}

const PREVIEW_SERIES: PreviewSeries[] = [
  DEFAULT_PREVIEW_SERIES,
  {
    id: 'assembly',
    label: 'Assembly',
    completionPct: 91,
    onTargetText: '91.5% on-target',
    activeOrders: '74 active orders',
    bars: [
      { shift: 'Mon', actual: 78, target: 85 },
      { shift: 'Tue', actual: 84, target: 86 },
      { shift: 'Wed', actual: 88, target: 88 },
      { shift: 'Thu', actual: 92, target: 90 },
      { shift: 'Fri', actual: 89, target: 90 },
      { shift: 'Sat', actual: 93, target: 92 },
      { shift: 'Sun', actual: 91, target: 92 },
    ],
  },
  {
    id: 'finishing',
    label: 'Finishing',
    completionPct: 97,
    onTargetText: '97.1% on-target',
    activeOrders: '54 active orders',
    bars: [
      { shift: 'Mon', actual: 88, target: 90 },
      { shift: 'Tue', actual: 94, target: 92 },
      { shift: 'Wed', actual: 92, target: 92 },
      { shift: 'Thu', actual: 97, target: 94 },
      { shift: 'Fri', actual: 95, target: 94 },
      { shift: 'Sat', actual: 98, target: 95 },
      { shift: 'Sun', actual: 97, target: 96 },
    ],
  },
]

async function fetchSystemReadiness(): Promise<boolean> {
  try {
    const res = await fetch('/health/ready', { credentials: 'same-origin' })
    return res.ok
  } catch {
    return false
  }
}

function GoogleLogo() {
  return (
    <svg aria-hidden="true" className="h-4 w-4 shrink-0" viewBox="0 0 24 24">
      <path
        fill="#4285F4"
        d="M23.745 12.27c0-.7-.06-1.4-.19-2.07H12v4.51h6.6c-.29 1.52-1.14 2.82-2.4 3.68v3.05h3.88c2.27-2.09 3.665-5.17 3.665-9.17Z"
      />
      <path
        fill="#34A853"
        d="M12 24c3.24 0 5.95-1.08 7.93-2.91l-3.88-3.05c-1.08.72-2.45 1.16-4.05 1.16-3.12 0-5.77-2.11-6.72-4.96H1.29v3.14C3.26 21.3 7.31 24 12 24Z"
      />
      <path
        fill="#FBBC05"
        d="M5.28 14.24c-.24-.72-.38-1.49-.38-2.24s.14-1.52.38-2.24V6.62H1.29C.47 8.24 0 10.06 0 12s.47 3.76 1.29 5.38l3.99-3.14Z"
      />
      <path
        fill="#EA4335"
        d="M12 4.75c1.77 0 3.35.61 4.6 1.8l3.42-3.42C17.95 1.19 15.24 0 12 0 7.31 0 3.26 2.7 1.29 6.62l3.99 3.14c.95-2.85 3.6-4.96 6.72-4.96Z"
      />
    </svg>
  )
}

function InteractiveSnapshotPreview() {
  const [selectedTab, setSelectedTab] = useState<PreviewSeries['id']>('all')
  const [hoveredBarIndex, setHoveredBarIndex] = useState<number | null>(5)

  const activeSeries =
    PREVIEW_SERIES.find((s) => s.id === selectedTab) ?? DEFAULT_PREVIEW_SERIES
  const activeBar =
    hoveredBarIndex !== null ? activeSeries.bars[hoveredBarIndex] : null

  const radius = 22
  const circumference = 2 * Math.PI * radius
  const strokeDashoffset =
    circumference - (activeSeries.completionPct / 100) * circumference

  return (
    <section
      aria-label="Interactive production analytics preview"
      className="relative rounded-xl border border-[#EAEAEA] bg-white/95 p-5 shadow-[0_1px_2px_rgba(17,17,17,0.03)] backdrop-blur-[2px] transition-colors"
    >
      <div className="flex flex-wrap items-center justify-between gap-3 border-b border-[#F1F0EC] pb-3.5">
        <div className="flex items-center gap-2.5">
          <div className="relative flex h-12 w-12 items-center justify-center">
            <svg
              aria-hidden="true"
              className="h-12 w-12 -rotate-90"
              viewBox="0 0 56 56"
            >
              <circle
                cx="28"
                cy="28"
                r={radius}
                fill="none"
                stroke="#EFECE6"
                strokeWidth="5"
              />
              <circle
                cx="28"
                cy="28"
                r={radius}
                fill="none"
                stroke="#111111"
                strokeWidth="5"
                strokeLinecap="round"
                strokeDasharray={circumference}
                strokeDashoffset={strokeDashoffset}
                className="transition-all duration-500 ease-out"
              />
            </svg>
            <span className="absolute font-mono text-[11px] font-semibold text-[#111111]">
              {activeSeries.completionPct}%
            </span>
          </div>
          <div>
            <p className="text-xs font-semibold text-[#111111]">
              {activeSeries.onTargetText}
            </p>
            <p className="font-mono text-[11px] text-[#787774]">
              {activeSeries.activeOrders}
            </p>
          </div>
        </div>

        <div
          role="tablist"
          aria-label="Production line preview"
          className="inline-flex rounded-lg border border-[#EAEAEA] bg-[#F7F6F3] p-0.5"
        >
          {PREVIEW_SERIES.map((series) => {
            const isActive = series.id === selectedTab
            return (
              <button
                key={series.id}
                type="button"
                role="tab"
                aria-selected={isActive}
                onClick={() => setSelectedTab(series.id)}
                className={`cursor-pointer rounded-md px-2.5 py-1 text-[11px] font-medium transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#111111]/25 ${
                  isActive
                    ? 'bg-white text-[#111111] shadow-[0_1px_2px_rgba(17,17,17,0.06)]'
                    : 'text-[#787774] hover:text-[#111111]'
                }`}
              >
                {series.label}
              </button>
            )
          })}
        </div>
      </div>

      <div className="mt-4">
        <div className="mb-2.5 flex items-center justify-between text-[11px]">
          <span className="font-mono uppercase tracking-wider text-[#787774]">
            Daily Output vs Target
          </span>
          <span className="rounded-full bg-[#F7F6F3] px-2 py-0.5 font-mono text-[11px] text-[#2F3437]">
            {activeBar
              ? `${activeBar.shift}: ${activeBar.actual}% / ${activeBar.target}% target`
              : 'Hover a bar to inspect'}
          </span>
        </div>

        <div className="grid grid-cols-7 items-end gap-2 pt-2">
          {activeSeries.bars.map((bar, idx) => {
            const isHighlighted = hoveredBarIndex === idx
            return (
              <button
                key={bar.shift}
                type="button"
                onMouseEnter={() => setHoveredBarIndex(idx)}
                onFocus={() => setHoveredBarIndex(idx)}
                aria-label={`${bar.shift}: ${bar.actual}% actual versus ${bar.target}% target`}
                className="group flex cursor-pointer flex-col items-center gap-1.5 rounded-md py-1 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#111111]/25"
              >
                <div className="relative flex h-20 w-full items-end justify-center rounded-md bg-[#F7F6F3] p-1">
                  <div
                    style={{ height: `${bar.target}%` }}
                    className="absolute inset-x-1 bottom-1 rounded-sm border-t border-dashed border-[#A3A29E]/70 transition-all duration-300"
                  />
                  <div
                    style={{ height: `${bar.actual}%` }}
                    className={`relative z-10 w-full rounded-sm transition-all duration-300 ${
                      isHighlighted
                        ? 'bg-[#111111]'
                        : 'bg-[#D5D3CC] group-hover:bg-[#5E5D59]'
                    }`}
                  />
                </div>
                <span
                  className={`font-mono text-[10px] transition-colors ${
                    isHighlighted
                      ? 'font-semibold text-[#111111]'
                      : 'text-[#787774]'
                  }`}
                >
                  {bar.shift}
                </span>
              </button>
            )
          })}
        </div>
      </div>
    </section>
  )
}

export function LoginPage() {
  const [searchParams] = useSearchParams()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const { user, isLoading } = useCurrentUser()

  const [identifier, setIdentifier] = useState('')
  const [password, setPassword] = useState('')
  const [showPassword, setShowPassword] = useState(false)
  const [formError, setFormError] = useState<string | null>(null)
  const [touched, setTouched] = useState<{
    identifier: boolean
    password: boolean
  }>({ identifier: false, password: false })
  const [submitted, setSubmitted] = useState(false)
  const [isGoogleRedirecting, setIsGoogleRedirecting] = useState(false)
  const [pointerPos, setPointerPos] = useState({ x: 48, y: 38 })

  const providersQuery = useQuery({
    queryKey: ['auth', 'providers'],
    queryFn: fetchAuthProviders,
    staleTime: 300_000,
  })

  const setupQuery = useQuery({
    queryKey: ['auth', 'setup'],
    queryFn: fetchSetupStatus,
    staleTime: 30_000,
  })

  const healthQuery = useQuery({
    queryKey: ['auth', 'system-health'],
    queryFn: fetchSystemReadiness,
    staleTime: 60_000,
    retry: false,
  })

  const rawRedirect = searchParams.get('redirectTo') ?? '/'
  const redirectTarget =
    rawRedirect.startsWith('/') && !rawRedirect.startsWith('//')
      ? rawRedirect
      : '/'

  const oauthErrorCode = searchParams.get('error')
  const oauthErrorMessage = oauthErrorCode
    ? (OAUTH_ERROR_MESSAGES[oauthErrorCode] ?? 'Google sign-in failed.')
    : null

  const loginMutation = useMutation({
    mutationFn: loginWithPassword,
    onSuccess: (authenticatedUser) => {
      queryClient.setQueryData(CURRENT_USER_QUERY_KEY, authenticatedUser)
      navigate(redirectTarget, { replace: true })
    },
    onError: (err) => {
      setFormError(
        err instanceof Error
          ? err.message
          : 'Unable to sign in. Please try again.',
      )
    },
  })

  if (!isLoading && user) {
    return <Navigate to={redirectTarget} replace />
  }

  if (setupQuery.data?.webSetupEnabled) {
    return <Navigate to="/setup" replace />
  }

  const identifierError =
    (touched.identifier || submitted) && !identifier.trim()
      ? 'Enter your company username or email.'
      : null
  const passwordError =
    (touched.password || submitted) && !password ? 'Enter your password.' : null

  function handleLeftPanelMove(event: MouseEvent<HTMLElement>) {
    const rect = event.currentTarget.getBoundingClientRect()
    if (rect.width <= 0 || rect.height <= 0) return
    const x = Math.round(((event.clientX - rect.left) / rect.width) * 100)
    const y = Math.round(((event.clientY - rect.top) / rect.height) * 100)
    setPointerPos({ x, y })
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setSubmitted(true)
    setFormError(null)

    if (!identifier.trim() || !password) {
      setFormError('Please enter your username or email and password.')
      return
    }
    loginMutation.mutate({ identifier: identifier.trim(), password })
  }

  const displayedError = formError ?? oauthErrorMessage
  const isAuthenticating = loginMutation.isPending || isGoogleRedirecting
  const systemReady = healthQuery.data === true

  return (
    <div
      data-testid="login-page"
      className="grid min-h-screen grid-cols-1 bg-[#F7F6F3] text-[#111111] lg:grid-cols-12"
    >
      {/* Left side (58% on desktop): Branding, Context & Interactive Preview */}
      <section
        aria-label="Kony Monitor overview"
        onMouseMove={handleLeftPanelMove}
        className="relative hidden overflow-hidden border-b border-[#EAEAEA] bg-[#F7F6F3] lg:col-span-7 lg:flex lg:flex-col lg:justify-between lg:border-b-0 lg:border-r lg:px-14 lg:py-12 xl:px-20"
      >
        {/* Animated architectural dot-matrix + pointer spotlight */}
        <div
          aria-hidden="true"
          className="animate-ambient-grid pointer-events-none absolute -inset-6 opacity-70"
          style={{
            backgroundImage:
              'radial-gradient(#D5D2C8 1.25px, transparent 1.25px)',
            backgroundSize: '24px 24px',
          }}
        />
        <div
          aria-hidden="true"
          className="pointer-events-none absolute inset-0 transition-opacity duration-300"
          style={{
            background: `radial-gradient(520px circle at ${pointerPos.x}% ${pointerPos.y}%, rgba(255,255,255,0.85), rgba(247,246,243,0.18) 60%, transparent 100%)`,
          }}
        />

        {/* Subtle animated snapshot wave */}
        <svg
          aria-hidden="true"
          viewBox="0 0 800 180"
          fill="none"
          className="pointer-events-none absolute inset-x-0 bottom-12 h-36 w-full opacity-45"
          preserveAspectRatio="none"
        >
          <path
            d="M0 120 Q 140 60 280 105 T 560 85 T 800 50"
            stroke="#C9C5BA"
            strokeWidth="1.5"
            className="animate-ambient-wave"
          />
          <path
            d="M0 145 Q 180 95 340 125 T 620 105 T 800 80"
            stroke="#DEDAD0"
            strokeWidth="1"
          />
        </svg>

        <div className="relative z-10 flex items-center justify-between gap-4">
          <div className="flex items-center gap-3">
            <div className="flex h-9 w-9 items-center justify-center rounded-lg border border-[#111111] bg-[#111111] font-mono text-xs font-semibold text-white">
              KM
            </div>
            <div className="leading-tight">
              <p className="text-sm font-semibold tracking-tight text-[#111111]">
                Kony Monitor
              </p>
              <p className="font-mono text-[11px] text-[#787774]">
                Production Operations
              </p>
            </div>
          </div>

          <div
            className={`inline-flex items-center gap-2 rounded-full border px-3 py-1 font-mono text-[11px] font-medium ${
              systemReady
                ? 'border-[#D4E4D1] bg-[#EDF3EC] text-[#346538]'
                : 'border-[#EAEAEA] bg-white/90 text-[#5E5D59]'
            }`}
          >
            <span className="relative flex h-2 w-2">
              {systemReady && (
                <span className="absolute inline-flex h-full w-full animate-ping rounded-full bg-[#346538] opacity-60" />
              )}
              <span
                className={`relative inline-flex h-2 w-2 rounded-full ${
                  systemReady ? 'bg-[#346538]' : 'bg-[#787774]'
                }`}
              />
            </span>
            <span>
              {systemReady ? 'System Operational' : 'Production Environment'}
            </span>
          </div>
        </div>

        <div className="relative z-10 my-auto max-w-xl space-y-8 py-8">
          <div className="space-y-3.5">
            <h1 className="text-3xl font-semibold leading-[1.15] tracking-[-0.025em] text-[#111111] xl:text-[2.5rem]">
              Production visibility. Built on reliable snapshots.
            </h1>
            <p className="max-w-lg text-[15px] leading-relaxed text-[#5E5D59]">
              Track active orders, monitor output against targets, and keep
              every shift aligned in one focused workspace.
            </p>
          </div>

          <InteractiveSnapshotPreview />
        </div>

        <div className="relative z-10 flex items-center justify-between border-t border-[#EAEAEA]/80 pt-5 text-xs text-[#787774]">
          <span>Internal Operations Workspace</span>
          <span className="font-mono text-[11px]">
            Pre-provisioned access only
          </span>
        </div>
      </section>

      {/* Right side (42% on desktop, full single-column on mobile): Authentication */}
      <main className="flex flex-col justify-between bg-white px-5 py-8 sm:px-10 lg:col-span-5 lg:px-12 lg:py-12">
        {/* Mobile compact branding header */}
        <div className="mx-auto flex w-full max-w-md items-center justify-between lg:hidden">
          <div className="flex items-center gap-2.5">
            <div className="flex h-8 w-8 items-center justify-center rounded-md border border-[#111111] bg-[#111111] font-mono text-xs font-semibold text-white">
              KM
            </div>
            <span className="text-sm font-semibold tracking-tight text-[#111111]">
              Kony Monitor
            </span>
          </div>
          <span className="inline-flex items-center gap-1.5 rounded-full border border-[#EAEAEA] bg-[#F7F6F3] px-2.5 py-0.5 font-mono text-[10px] font-medium text-[#5E5D59]">
            <span
              className={`h-1.5 w-1.5 rounded-full ${
                systemReady ? 'bg-[#346538]' : 'bg-[#787774]'
              }`}
            />
            {systemReady ? 'Operational' : 'Production'}
          </span>
        </div>

        <div className="mx-auto my-auto w-full max-w-md py-8 lg:py-0">
          <div className="border-b border-[#EAEAEA] pb-5">
            <p className="font-mono text-[11px] uppercase tracking-wider text-[#787774]">
              Authorized Access
            </p>
            <h2 className="mt-1.5 text-2xl font-semibold tracking-tight text-[#111111]">
              Sign in to Kony Monitor
            </h2>
            <p className="mt-1.5 text-xs leading-relaxed text-[#787774]">
              Use your assigned company account or Google Workspace.
            </p>
          </div>

          {displayedError && (
            <div
              role="alert"
              aria-live="polite"
              className="mt-5 flex items-start gap-2.5 rounded-md border border-[#F3D5D7] bg-[#FDEBEC] px-3.5 py-2.5 text-xs font-medium text-[#9F2F2D]"
            >
              <AlertCircle
                aria-hidden="true"
                className="mt-0.5 h-4 w-4 shrink-0"
              />
              <span>{displayedError}</span>
            </div>
          )}

          <form onSubmit={handleSubmit} className="mt-5 space-y-4" noValidate>
            <div>
              <label
                htmlFor="identifier"
                className="block text-xs font-medium text-[#2F3437]"
              >
                Username or email
              </label>
              <input
                id="identifier"
                name="identifier"
                type="text"
                autoComplete="username"
                required
                aria-invalid={Boolean(identifierError)}
                aria-describedby={
                  identifierError ? 'identifier-error' : undefined
                }
                value={identifier}
                disabled={isAuthenticating}
                onBlur={() =>
                  setTouched((prev) => ({ ...prev, identifier: true }))
                }
                onChange={(e) => {
                  setIdentifier(e.target.value)
                  if (formError) setFormError(null)
                }}
                className={`mt-1.5 block w-full rounded-md border px-3.5 py-2.5 text-sm text-[#111111] placeholder:text-[#A3A29E] transition focus-visible:outline-none focus-visible:ring-2 disabled:cursor-not-allowed disabled:opacity-60 ${
                  identifierError
                    ? 'border-[#C4514F] bg-[#FFFBFB] focus-visible:border-[#C4514F] focus-visible:ring-[#C4514F]/20'
                    : 'border-[#EAEAEA] bg-[#FBFBFA] focus-visible:border-[#111111] focus-visible:bg-white focus-visible:ring-[#111111]/15'
                }`}
                placeholder="name@company.com or username"
              />
              {identifierError && (
                <p
                  id="identifier-error"
                  className="mt-1.5 text-[11px] font-medium text-[#9F2F2D]"
                >
                  {identifierError}
                </p>
              )}
            </div>

            <div>
              <label
                htmlFor="password"
                className="block text-xs font-medium text-[#2F3437]"
              >
                Password
              </label>
              <div className="relative mt-1.5">
                <input
                  id="password"
                  name="password"
                  type={showPassword ? 'text' : 'password'}
                  autoComplete="current-password"
                  required
                  aria-invalid={Boolean(passwordError)}
                  aria-describedby={
                    passwordError ? 'password-error' : undefined
                  }
                  value={password}
                  disabled={isAuthenticating}
                  onBlur={() =>
                    setTouched((prev) => ({ ...prev, password: true }))
                  }
                  onChange={(e) => {
                    setPassword(e.target.value)
                    if (formError) setFormError(null)
                  }}
                  className={`block w-full rounded-md border px-3.5 py-2.5 pr-11 text-sm text-[#111111] placeholder:text-[#A3A29E] transition focus-visible:outline-none focus-visible:ring-2 disabled:cursor-not-allowed disabled:opacity-60 ${
                    passwordError
                      ? 'border-[#C4514F] bg-[#FFFBFB] focus-visible:border-[#C4514F] focus-visible:ring-[#C4514F]/20'
                      : 'border-[#EAEAEA] bg-[#FBFBFA] focus-visible:border-[#111111] focus-visible:bg-white focus-visible:ring-[#111111]/15'
                  }`}
                  placeholder="Enter your password"
                />
                <button
                  type="button"
                  onClick={() => setShowPassword((v) => !v)}
                  aria-label={showPassword ? 'Hide secret' : 'Show secret'}
                  aria-pressed={showPassword}
                  title={showPassword ? 'Hide password' : 'Show password'}
                  disabled={isAuthenticating}
                  className="absolute inset-y-1 right-1.5 flex w-8 cursor-pointer items-center justify-center rounded text-[#787774] transition hover:bg-[#F1F0EC] hover:text-[#111111] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#111111]/25 disabled:cursor-not-allowed disabled:opacity-50"
                >
                  {showPassword ? (
                    <EyeOff className="h-4 w-4" aria-hidden="true" />
                  ) : (
                    <Eye className="h-4 w-4" aria-hidden="true" />
                  )}
                </button>
              </div>
              {passwordError && (
                <p
                  id="password-error"
                  className="mt-1.5 text-[11px] font-medium text-[#9F2F2D]"
                >
                  {passwordError}
                </p>
              )}
            </div>

            <button
              type="submit"
              disabled={isAuthenticating}
              className="flex w-full cursor-pointer items-center justify-center gap-2 rounded-md bg-[#111111] px-4 py-2.5 text-sm font-medium text-white transition hover:bg-[#2F3437] active:scale-[0.99] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#111111] focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-65"
            >
              {loginMutation.isPending && (
                <Loader2 aria-hidden="true" className="h-4 w-4 animate-spin" />
              )}
              <span>
                {loginMutation.isPending ? 'Signing in...' : 'Sign in'}
              </span>
            </button>
          </form>

          <div className="my-5 flex items-center gap-3">
            <div className="h-px flex-1 bg-[#EAEAEA]" />
            <span className="font-mono text-[10px] uppercase tracking-wider text-[#787774]">
              or
            </span>
            <div className="h-px flex-1 bg-[#EAEAEA]" />
          </div>

          <div>
            {providersQuery.isLoading ? (
              <div
                aria-busy="true"
                className="flex w-full items-center justify-center gap-2 rounded-md border border-[#EAEAEA] bg-[#FBFBFA] px-4 py-2.5 text-sm font-medium text-[#787774]"
              >
                <Loader2 aria-hidden="true" className="h-4 w-4 animate-spin" />
                <span>Checking sign-in options...</span>
              </div>
            ) : providersQuery.data?.googleEnabled ? (
              <a
                href={getGoogleLoginUrl(redirectTarget)}
                aria-label="Sign in with Google"
                aria-busy={isGoogleRedirecting}
                onClick={() => {
                  setFormError(null)
                  setIsGoogleRedirecting(true)
                }}
                className={`flex w-full items-center justify-center gap-2.5 rounded-md border border-[#EAEAEA] bg-white px-4 py-2.5 text-sm font-medium text-[#111111] transition hover:bg-[#F7F6F3] active:scale-[0.99] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#111111]/25 ${
                  isGoogleRedirecting ? 'pointer-events-none opacity-70' : ''
                }`}
              >
                {isGoogleRedirecting ? (
                  <Loader2
                    aria-hidden="true"
                    className="h-4 w-4 animate-spin text-[#111111]"
                  />
                ) : (
                  <GoogleLogo />
                )}
                <span>
                  {isGoogleRedirecting
                    ? 'Redirecting to Google...'
                    : 'Sign in with Google'}
                </span>
              </a>
            ) : (
              <button
                type="button"
                disabled={isAuthenticating}
                onClick={() =>
                  setFormError(
                    'Google sign-in is not configured on this server. Use your company username or email instead.',
                  )
                }
                className="flex w-full cursor-pointer items-center justify-center gap-2.5 rounded-md border border-[#EAEAEA] bg-[#FBFBFA] px-4 py-2.5 text-sm font-medium text-[#2F3437] transition hover:bg-[#F7F6F3] active:scale-[0.99] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#111111]/25 disabled:cursor-not-allowed disabled:opacity-60"
              >
                <GoogleLogo />
                <span>Sign in with Google</span>
              </button>
            )}
          </div>

          <div className="mt-6 rounded-lg border border-[#EAEAEA] bg-[#F7F6F3] px-3.5 py-3">
            <div className="flex items-start gap-2.5 text-xs text-[#5E5D59]">
              <ShieldCheck
                aria-hidden="true"
                className="mt-0.5 h-4 w-4 shrink-0 text-[#346538]"
              />
              <p className="leading-relaxed">
                <span className="font-medium text-[#111111]">
                  Authorized personnel only.
                </span>{' '}
                Requires a pre-provisioned account. Public registration is
                disabled.
              </p>
            </div>
          </div>
        </div>

        <footer className="mx-auto flex w-full max-w-md items-center justify-between border-t border-[#EAEAEA] pt-4 text-[11px] text-[#787774]">
          <span className="inline-flex items-center gap-1.5">
            <Lock aria-hidden="true" className="h-3 w-3" />
            Encrypted session cookies
          </span>
          <span>All access audited</span>
        </footer>
      </main>
    </div>
  )
}
