import { QueryClientProvider } from '@tanstack/react-query'
import { render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createAppQueryClient } from '../../app/providers'
import { OrdersPage } from './orders-page'

describe('OrdersPage', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('preserves leading zeros and renders em dash for null ModuleID and Remain status', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response(
        JSON.stringify({
          data: [
            {
              productionCode: '001234',
              itemNumber: '000998',
              textDescription: 'Primer Gray',
              quantity: '500.000',
              status: 'Estimated',
              remainStatus: null,
              pool: 'Kony',
              workCenterRaw: 'Kony-41',
              workCenterKey: 'Kony-41',
              workCenterCasefoldKey: 'KONY-41',
              effectiveWorkCenter: 'Kony-41',
              productionBatch: '1',
              scheduleDate: '2026-05-30',
              moduleId: null,
              itemName: 'Primer Base',
              lastSeenImportBatchId: 'b-1',
              presentInLatestSnapshot: true,
              updatedAt: '2026-11-30T08:00:00Z',
            },
          ],
          meta: {
            pagination: {
              page: 1,
              pageSize: 25,
              totalItems: 1,
              totalPages: 1,
            },
          },
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      ),
    )

    const qc = createAppQueryClient()
    render(
      <QueryClientProvider client={qc}>
        <MemoryRouter>
          <OrdersPage />
        </MemoryRouter>
      </QueryClientProvider>,
    )

    await waitFor(() => {
      expect(screen.getByText('001234')).toBeInTheDocument()
    })
    expect(screen.getByText('000998')).toBeInTheDocument()
    expect(screen.getAllByText('—')).toHaveLength(2)
  })
})
