import { QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createAppQueryClient } from '../../app/providers'
import { AppSidebar } from '../../components/sidebar/app-sidebar'
import { LoginPage } from './login-page'
import { ProtectedRoute } from './protected-route'
import { SetupPage } from './setup-page'

function renderWithQuery(ui: React.ReactNode, initialPath = '/') {
  const qc = createAppQueryClient()
  return render(
    <QueryClientProvider client={qc}>
      <MemoryRouter initialEntries={[initialPath]}>{ui}</MemoryRouter>
    </QueryClientProvider>,
  )
}

describe('Auth UI and RBAC navigation', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('redirects unauthenticated users to login', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response(null, { status: 401 }),
    )

    renderWithQuery(
      <ProtectedRoute>
        <div>Secret Dashboard</div>
      </ProtectedRoute>,
      '/orders',
    )

    await waitFor(() => {
      expect(screen.queryByText('Secret Dashboard')).not.toBeInTheDocument()
    })
  })

  it('shows Google OAuth button alongside local login when enabled', async () => {
    vi.spyOn(globalThis, 'fetch').mockImplementation((input) => {
      const url = typeof input === 'string' ? input : input.toString()
      if (url.includes('/api/v1/auth/me')) {
        return Promise.resolve(new Response(null, { status: 401 }))
      }
      if (url.includes('/api/v1/auth/providers')) {
        return Promise.resolve(
          new Response(
            JSON.stringify({ localEnabled: true, googleEnabled: true }),
            { status: 200, headers: { 'Content-Type': 'application/json' } },
          ),
        )
      }
      return Promise.resolve(new Response(null, { status: 404 }))
    })

    renderWithQuery(<LoginPage />, '/login?error=account_not_provisioned')

    expect(screen.getByLabelText(/username or email/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/password/i)).toBeInTheDocument()
    expect(
      screen.getByText(/Google account is not provisioned yet/i),
    ).toBeInTheDocument()

    await waitFor(() => {
      expect(
        screen.getByRole('link', { name: /sign in with google/i }),
      ).toHaveAttribute('href', '/api/v1/auth/google/start?redirectTo=%2F')
    })
  })

  it('hides admin and import routes for viewer while exposing them for admin', () => {
    const { rerender } = render(
      <MemoryRouter>
        <AppSidebar
          role="viewer"
          mobileOpen={false}
          onCloseMobile={() => undefined}
        />
      </MemoryRouter>,
    )

    expect(screen.getByText('Dashboard')).toBeInTheDocument()
    expect(screen.getByText('Reports')).toBeInTheDocument()
    expect(screen.queryByText('Import New File')).not.toBeInTheDocument()
    expect(screen.queryByText('Users')).not.toBeInTheDocument()
    expect(screen.queryByText('Settings')).not.toBeInTheDocument()

    rerender(
      <MemoryRouter>
        <AppSidebar
          role="admin"
          mobileOpen={false}
          onCloseMobile={() => undefined}
        />
      </MemoryRouter>,
    )

    expect(screen.getByText('Import New File')).toBeInTheDocument()
    expect(screen.getByText('Users')).toBeInTheDocument()
    expect(screen.getByText('Audit Logs')).toBeInTheDocument()
    expect(screen.getByText('Settings')).toBeInTheDocument()
  })

  it('renders first-time admin setup form and submits with setup token', async () => {
    const fetchSpy = vi
      .spyOn(globalThis, 'fetch')
      .mockImplementation((input, init) => {
        const url = typeof input === 'string' ? input : input.toString()
        if (url.includes('/api/v1/auth/me')) {
          return Promise.resolve(new Response(null, { status: 401 }))
        }
        if (url.includes('/api/v1/auth/setup') && init?.method === 'POST') {
          return Promise.resolve(
            new Response(
              JSON.stringify({
                user: {
                  id: 'admin-1',
                  email: 'admin@kony.local',
                  username: 'admin',
                  displayName: 'System Admin',
                  role: 'admin',
                },
              }),
              { status: 201, headers: { 'Content-Type': 'application/json' } },
            ),
          )
        }
        if (url.includes('/api/v1/auth/setup')) {
          return Promise.resolve(
            new Response(
              JSON.stringify({
                needsSetup: true,
                requiresToken: true,
                webSetupEnabled: true,
              }),
              { status: 200, headers: { 'Content-Type': 'application/json' } },
            ),
          )
        }
        return Promise.resolve(new Response(null, { status: 404 }))
      })

    const qc = createAppQueryClient()
    render(
      <QueryClientProvider client={qc}>
        <MemoryRouter initialEntries={['/setup']}>
          <Routes>
            <Route path="/setup" element={<SetupPage />} />
            <Route path="/" element={<div>Dashboard Ready</div>} />
          </Routes>
        </MemoryRouter>
      </QueryClientProvider>,
    )

    await waitFor(() => {
      expect(screen.getByLabelText(/Initial Setup Token/i)).toBeInTheDocument()
    })

    fireEvent.change(screen.getByLabelText(/Admin Email/i), {
      target: { value: 'admin@kony.local' },
    })
    fireEvent.change(screen.getByLabelText(/Display Name/i), {
      target: { value: 'System Admin' },
    })
    fireEvent.change(screen.getByLabelText(/Password/i), {
      target: { value: 'Password#2026' },
    })
    fireEvent.change(screen.getByLabelText(/Initial Setup Token/i), {
      target: { value: 'secret-token' },
    })
    fireEvent.click(
      screen.getByRole('button', { name: /Create Admin & Continue/i }),
    )

    await waitFor(() => {
      expect(fetchSpy).toHaveBeenCalledWith(
        '/api/v1/auth/setup',
        expect.objectContaining({ method: 'POST' }),
      )
    })
  })

  it('toggles password visibility, validates inline, and switches interactive preview tabs', async () => {
    vi.spyOn(globalThis, 'fetch').mockImplementation((input) => {
      const url = typeof input === 'string' ? input : input.toString()
      if (url.includes('/api/v1/auth/me')) {
        return Promise.resolve(new Response(null, { status: 401 }))
      }
      if (url.includes('/api/v1/auth/providers')) {
        return Promise.resolve(
          new Response(
            JSON.stringify({ localEnabled: true, googleEnabled: false }),
            { status: 200, headers: { 'Content-Type': 'application/json' } },
          ),
        )
      }
      if (url.includes('/health/ready')) {
        return Promise.resolve(
          new Response(JSON.stringify({ status: 'ok' }), {
            status: 200,
            headers: { 'Content-Type': 'application/json' },
          }),
        )
      }
      return Promise.resolve(new Response(null, { status: 404 }))
    })

    renderWithQuery(<LoginPage />, '/login')

    const passwordInput = screen.getByLabelText(/^Password$/i)
    expect(passwordInput).toHaveAttribute('type', 'password')

    const toggleBtn = screen.getByRole('button', { name: /show secret/i })
    expect(toggleBtn).toHaveAttribute('aria-pressed', 'false')
    fireEvent.click(toggleBtn)

    expect(passwordInput).toHaveAttribute('type', 'text')
    expect(
      screen.getByRole('button', { name: /hide secret/i }),
    ).toHaveAttribute('aria-pressed', 'true')

    fireEvent.click(screen.getByRole('button', { name: /^Sign in$/i }))
    expect(screen.getByRole('alert')).toHaveTextContent(
      /Please enter your username or email and password/i,
    )
    expect(
      screen.getByText(/Enter your company username or email/i),
    ).toBeInTheDocument()

    const assemblyTab = screen.getByRole('tab', { name: 'Assembly' })
    fireEvent.click(assemblyTab)
    expect(assemblyTab).toHaveAttribute('aria-selected', 'true')
    expect(screen.getByText('91.5% on-target')).toBeInTheDocument()
  })
})
