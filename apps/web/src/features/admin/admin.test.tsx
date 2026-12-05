import { QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createAppQueryClient } from '../../app/providers'
import { UsersPage } from './users-page'

describe('Admin UsersPage', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('supports creating Google-only pre-provisioned user without password', async () => {
    const fetchSpy = vi
      .spyOn(globalThis, 'fetch')
      .mockImplementation((input, init) => {
        const url = typeof input === 'string' ? input : input.toString()
        if (url.includes('/api/v1/admin/users') && init?.method === 'POST') {
          return Promise.resolve(
            new Response(
              JSON.stringify({
                user: {
                  id: 'u-2',
                  email: 'operator@kony.co.id',
                  username: null,
                  displayName: 'Operator',
                  role: 'viewer',
                  isActive: true,
                  hasPassword: false,
                  hasGoogleLinked: false,
                  createdAt: '2026-11-30T10:00:00Z',
                  updatedAt: '2026-11-30T10:00:00Z',
                },
              }),
              { status: 201, headers: { 'Content-Type': 'application/json' } },
            ),
          )
        }
        return Promise.resolve(
          new Response(
            JSON.stringify({ items: [], page: 1, pageSize: 25, totalItems: 0 }),
            { status: 200, headers: { 'Content-Type': 'application/json' } },
          ),
        )
      })

    const qc = createAppQueryClient()
    render(
      <QueryClientProvider client={qc}>
        <MemoryRouter>
          <UsersPage />
        </MemoryRouter>
      </QueryClientProvider>,
    )

    fireEvent.change(screen.getByLabelText(/^Email$/i), {
      target: { value: 'operator@kony.co.id' },
    })
    fireEvent.change(screen.getByLabelText(/Display Name/i), {
      target: { value: 'Operator' },
    })
    fireEvent.change(screen.getByLabelText(/Initial Password/i), {
      target: { value: 'OperatorPass#2026' },
    })
    fireEvent.click(screen.getByRole('button', { name: /Create User/i }))

    await waitFor(() => {
      expect(fetchSpy).toHaveBeenCalledWith(
        '/api/v1/admin/users',
        expect.objectContaining({ method: 'POST' }),
      )
    })
  })
})
