import { QueryClientProvider } from '@tanstack/react-query'
import { render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createAppQueryClient } from '../../app/providers'
import { DashboardPage } from './dashboard-page'

describe('DashboardPage', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('renders source-faithful KPI labels without invented units or OEE claims', async () => {
    vi.spyOn(globalThis, 'fetch').mockImplementation((input) => {
      const url = typeof input === 'string' ? input : input.toString()
      if (url.includes('/api/v1/dashboard/summary')) {
        return Promise.resolve(
          new Response(
            JSON.stringify({
              productionOrderCount: 16377,
              openOrderCount: 80,
              quantitySum: '123456.000',
              distinctItemCount: 518,
              workCenterCount: 37,
              casefoldVariantGroups: 6,
              latestImportBatchId: 'b-1',
              latestImportFilename: 'Data Ax Sistem.xlsx',
              latestAppliedAt: '2026-11-30T08:00:00Z',
              minScheduleDate: '2023-01-03',
              maxScheduleDate: '2026-05-30',
              activeSnapshotId: 'b-1',
              activeSnapshotState: 'applied',
              activeSnapshotFilename: 'Data Ax Sistem.xlsx',
            }),
            { status: 200, headers: { 'Content-Type': 'application/json' } },
          ),
        )
      }
      if (url.includes('/api/v1/analytics/module-trend')) {
        return Promise.resolve(
          new Response(
            JSON.stringify({ granularity: 'month', periods: [], series: [] }),
            { status: 200, headers: { 'Content-Type': 'application/json' } },
          ),
        )
      }
      if (url.includes('/api/v1/imports')) {
        return Promise.resolve(
          new Response(
            JSON.stringify({ items: [], page: 1, pageSize: 50, totalItems: 0 }),
            { status: 200, headers: { 'Content-Type': 'application/json' } },
          ),
        )
      }
      return Promise.resolve(
        new Response(JSON.stringify({ data: [] }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        }),
      )
    })

    const qc = createAppQueryClient()
    render(
      <QueryClientProvider client={qc}>
        <MemoryRouter>
          <DashboardPage />
        </MemoryRouter>
      </QueryClientProvider>,
    )

    await waitFor(() => {
      expect(screen.getByText((16377).toLocaleString())).toBeInTheDocument()
    })

    expect(screen.getByText('Production Orders')).toBeInTheDocument()
    expect(screen.getByText('Open / Active Orders')).toBeInTheDocument()
    expect(screen.getByText('Total Quantity')).toBeInTheDocument()
    expect(screen.getByText('Quantity (unit not supplied)')).toBeInTheDocument()
    expect(screen.getByText('Distinct Items')).toBeInTheDocument()
    expect(screen.getByText('Work Centers in Dataset')).toBeInTheDocument()

    // Ensure no fabricated metrics appear
    const text = document.body.textContent ?? ''
    expect(text).not.toMatch(/\bOEE\b|\bAvailability\b|\bDowntime\b|\bkg\b/i)
  })
})
