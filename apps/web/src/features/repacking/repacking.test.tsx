import { QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createAppQueryClient } from '../../app/providers'
import { AppSidebar } from '../../components/sidebar/app-sidebar'
import { ToastProvider } from '../../components/ui/toast'
import { RepackingMastersPage } from './repacking-masters-page'
import { RepackingOrdersPage } from './repacking-orders-page'
import { computeRepackingPreview } from './types'

function renderApp(ui: React.ReactNode, initialPath = '/repacking/orders') {
  const qc = createAppQueryClient()
  return render(
    <QueryClientProvider client={qc}>
      <ToastProvider>
        <MemoryRouter initialEntries={[initialPath]}>{ui}</MemoryRouter>
      </ToastProvider>
    </QueryClientProvider>,
  )
}

describe('Repacking Module (Unit, Integration & E2E Flow)', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('computes repacking metrics accurately with editable working hours', () => {
    const m = computeRepackingPreview({
      quantity: 1000,
      cycleTimeSec: 18,
      manPower: 2,
      actualEmployeeCount: 3,
      workHoursPerPerson: 8,
      beratPerKemasan: 0.5,
      aktualQtyKemasan: 960,
      lossKemasan: 0.05,
    })
    expect(m.loadingHours).toBeCloseTo(10, 4)
    expect(m.workingHours).toBeCloseTo(24, 4)
    expect(m.whePercent).toBeCloseTo(41.6667, 3)
    expect(m.planningKemasanKg).toBeCloseTo(500, 4)
    expect(m.aktualBeratKg).toBeCloseTo(480, 4)
    expect(m.lossPacking).toBeCloseTo(48, 4)

    const edited = computeRepackingPreview({
      quantity: 1000,
      cycleTimeSec: 18,
      manPower: 2,
      workHoursPerPerson: 10,
      beratPerKemasan: 0.5,
      aktualQtyKemasan: 960,
    })
    expect(edited.workingHours).toBeCloseTo(20, 4)
    expect(edited.whePercent).toBeCloseTo(50, 4)
  })

  it('expands Repacking master sidebar with sub-items and enforces RBAC', () => {
    const { rerender } = renderApp(
      <AppSidebar
        role="viewer"
        mobileOpen={false}
        onCloseMobile={() => undefined}
      />,
      '/',
    )

    const repackingBtn = screen.getByRole('button', { name: /repacking/i })
    fireEvent.click(repackingBtn)

    expect(screen.getAllByText('Dashboard')).toHaveLength(2)
    expect(screen.getByText('Repacking Orders')).toBeInTheDocument()
    expect(screen.queryByText('Employee')).not.toBeInTheDocument()
    expect(screen.queryByText('Import File')).not.toBeInTheDocument()

    rerender(
      <QueryClientProvider client={createAppQueryClient()}>
        <ToastProvider>
          <MemoryRouter initialEntries={['/repacking']}>
            <AppSidebar
              role="admin"
              mobileOpen={false}
              onCloseMobile={() => undefined}
            />
          </MemoryRouter>
        </ToastProvider>
      </QueryClientProvider>,
    )

    expect(screen.getByText('Employee')).toBeInTheDocument()
    expect(screen.getByText('Work Center')).toBeInTheDocument()
    expect(screen.getByText('Cycle Time')).toBeInTheDocument()
    expect(screen.getByText('Import File')).toBeInTheDocument()
  })

  it('handles strict missing-master warning and in-web edit/create E2E flow', async () => {
    const fetchSpy = vi
      .spyOn(globalThis, 'fetch')
      .mockImplementation((input, init) => {
        const url = typeof input === 'string' ? input : input.toString()
        if (
          url.includes('/api/v1/repacking/orders') &&
          (!init?.method || init.method === 'GET')
        ) {
          return Promise.resolve(
            new Response(
              JSON.stringify({
                items: [
                  {
                    rawAxId: 1,
                    production: '261205001',
                    itemNumber: 'ITM-001',
                    text: '',
                    quantity: 1000,
                    status: 'Scheduled',
                    remainStatus: 'Material',
                    pool: 'REPACK',
                    workCenter: 'PACK-01',
                    productionBatch: 'B1',
                    moduleId: 'M1',
                    itemName: 'Kony 500g',
                    employeeId: '',
                    employeeName: '',
                    cycleTimeSec: 18,
                    manPower: 2,
                    workHoursPerPerson: 8,
                    beratPerKemasan: 0.5,
                    missingMasters: [],
                  },
                  {
                    rawAxId: 2,
                    production: '261205002',
                    itemNumber: 'ITM-MISSING',
                    text: '',
                    quantity: 500,
                    status: 'Scheduled',
                    remainStatus: 'Material',
                    pool: 'REPACK',
                    workCenter: 'PACK-99',
                    productionBatch: 'B2',
                    moduleId: 'M1',
                    itemName: 'Missing Master Item',
                    employeeId: '',
                    employeeName: '',
                    cycleTimeSec: 0,
                    manPower: 0,
                    workHoursPerPerson: 8,
                    beratPerKemasan: 0,
                    missingMasters: ['MISSING_MASTER_CYCLETIME'],
                  },
                ],
              }),
              { status: 200, headers: { 'Content-Type': 'application/json' } },
            ),
          )
        }
        if (url.includes('/api/v1/repacking/masters/employees')) {
          return Promise.resolve(
            new Response(
              JSON.stringify({
                items: [
                  {
                    id: 'EMP-01',
                    name: 'Siti',
                    position: 'Operator',
                    status: 'active',
                    updatedAt: '',
                  },
                ],
              }),
              { status: 200, headers: { 'Content-Type': 'application/json' } },
            ),
          )
        }
        if (
          url.includes('/api/v1/repacking/orders') &&
          init?.method === 'POST'
        ) {
          return Promise.resolve(
            new Response(JSON.stringify({ id: 'entry-1' }), {
              status: 201,
              headers: { 'Content-Type': 'application/json' },
            }),
          )
        }
        return Promise.resolve(new Response(null, { status: 404 }))
      })

    renderApp(<RepackingOrdersPage />)

    await waitFor(() => {
      expect(screen.getByText('261205001')).toBeInTheDocument()
      expect(screen.getByText('Master Kosong')).toBeInTheDocument()
    })

    fireEvent.click(screen.getByRole('button', { name: /Input/i }))

    const whInput = screen.getByLabelText(/Jam Kerja \/ Orang/i)
    expect(whInput).toHaveValue(8)
    fireEvent.change(whInput, { target: { value: '7.5' } })
    fireEvent.change(screen.getByLabelText(/Aktual Qty Kemasan/i), {
      target: { value: '950' },
    })

    fireEvent.click(screen.getByRole('button', { name: /^Simpan$/i }))

    await waitFor(() => {
      expect(fetchSpy).toHaveBeenCalledWith(
        '/api/v1/repacking/orders',
        expect.objectContaining({ method: 'POST' }),
      )
    })
  })

  it('rejects empty master cycle time fields with inline error (no fallback)', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response(JSON.stringify({ items: [] }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    )

    renderApp(
      <RepackingMastersPage mode="cycle-times" />,
      '/repacking/cycle-times',
    )

    fireEvent.click(screen.getByRole('button', { name: /Simpan Master/i }))
    expect(screen.getByRole('alert')).toHaveTextContent(/wajib diisi/i)
  })
})
