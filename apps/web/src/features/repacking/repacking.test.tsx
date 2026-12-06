import { QueryClientProvider } from '@tanstack/react-query'
import {
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createAppQueryClient } from '../../app/providers'
import { AppSidebar } from '../../components/sidebar/app-sidebar'
import { ToastProvider } from '../../components/ui/toast'
import { RepackingActivitiesPage } from './repacking-activities-page'
import { referenceKey, referenceScore } from '../../lib/reference-search'
import { RepackingDashboardPage } from './repacking-dashboard-page'
import { RepackingImportPage } from './repacking-import-page'
import { RepackingMastersPage } from './repacking-masters-page'
import { RepackingOrdersPage } from './repacking-orders-page'
import { computeRepackingPreview } from './types'

vi.mock('../dashboard/components/echarts-box', () => ({
  EChartsBox: () => <div data-testid="packing-chart" />,
}))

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

  it('ranks literal search first and suggests a close typo only for longer queries', () => {
    expect(referenceScore(referenceKey('H'), 'HQ-113 G Dus')).toBe(3)
    expect(referenceScore(referenceKey('HQ113'), 'HQ-113 G Dus')).toBe(3)
    expect(referenceScore(referenceKey('Hq114 G'), 'HQ-113 G Dus')).toBe(1)
    expect(referenceScore(referenceKey('HZ'), 'HQ-113 G Dus')).toBe(0)
  })

  it('lists every employee on an order without exposing the minimum MP column', async () => {
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (path) =>
      String(path).includes('/employees')
        ? Response.json({
            items: [
              { id: 'EMP-1', name: 'Siti' },
              { id: 'EMP-2', name: 'Andi' },
            ],
          })
        : Response.json({
            items: [
              {
                rawAxId: 1,
                entryId: 'saved',
                production: '261021046',
                itemNumber: '061106011032',
                itemName: 'HQ 203 A',
                workCenter: 'KONY-82',
                machineType: 'packing',
                employeeId: 'EMP-1',
                employeeIds: ['EMP-1', 'EMP-2'],
                employeeName: 'Siti',
                missingMasters: [],
                quantity: 6,
                cycleTimeSec: 50,
                manPower: 3,
                beratPerKemasan: 1,
                lossKemasan: 0,
              },
            ],
          }),
    )
    renderApp(<RepackingOrdersPage canManage />)
    expect(await screen.findByText('Siti')).toBeInTheDocument()
    expect(await screen.findByText('Andi')).toBeInTheDocument()
    expect(screen.getByRole('columnheader', { name: 'MP' })).toBeInTheDocument()
    expect(
      screen.queryByRole('columnheader', { name: 'MP minimum' }),
    ).not.toBeInTheDocument()
  })

  it('pages filtered orders and asks for confirmation from the row menu', async () => {
    const items = Array.from({ length: 28 }, (_, index) => ({
      rawAxId: index + 1,
      entryId: 'entry-' + index,
      production: 'PAGE-' + (index + 1),
      scheduleDate:
        index === 27
          ? undefined
          : `2026-12-${String(index === 1 ? 1 : index + 1).padStart(2, '0')}`,
      itemName: 'Packing QA',
      workCenter: 'KONY-82',
      machineType: 'packing',
      quantity: index === 1 ? 2 : index === 26 ? 1 : 10,
      cycleTimeSec: 18,
      manPower: 2,
      beratPerKemasan: 1,
      employeeId: 'EMP-1',
      missingMasters: [],
    }))
    const fetchSpy = vi
      .spyOn(globalThis, 'fetch')
      .mockImplementation(async (path) =>
        Response.json({
          items: String(path).includes('/employees') ? [] : items,
        }),
      )
    renderApp(<RepackingOrdersPage canManage />)
    await screen.findByText('Halaman 1 dari 2 (28 data)')
    expect(screen.getByText('PAGE-25')).toBeInTheDocument()
    expect(screen.queryByText('PAGE-26')).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Berikutnya' }))
    expect(screen.getByText('PAGE-28')).toBeInTheDocument()
    expect(screen.queryByText('PAGE-1')).not.toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Tanggal' }))
    expect(
      screen.getByRole('columnheader', { name: 'Tanggal' }),
    ).toHaveAttribute('aria-sort', 'ascending')
    expect(screen.getByText('PAGE-1')).toBeInTheDocument()
    const qtySort = screen.getByRole('button', { name: 'Qty' })
    fireEvent.click(qtySort)
    expect(qtySort).toHaveAttribute(
      'title',
      expect.stringContaining('Prioritas 2'),
    )
    expect(
      screen.getByRole('columnheader', { name: 'Tanggal' }),
    ).toHaveAttribute('aria-sort', 'ascending')
    expect(screen.getAllByRole('row')[1]).toHaveTextContent('PAGE-2')
    fireEvent.click(qtySort)
    expect(screen.getAllByRole('row')[1]).toHaveTextContent('PAGE-1')
    fireEvent.click(qtySort)
    expect(qtySort).toHaveAttribute('title', 'Urutkan Qty menaik')
    fireEvent.click(screen.getByRole('button', { name: 'Tanggal' }))
    expect(
      screen.getByRole('columnheader', { name: 'Tanggal' }),
    ).toHaveAttribute('aria-sort', 'descending')
    expect(screen.getAllByRole('row')[1]).toHaveTextContent('PAGE-27')
    expect(screen.queryByText('PAGE-28')).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Tanggal' }))
    fireEvent.click(screen.getByRole('button', { name: 'Berikutnya' }))

    fireEvent.contextMenu(screen.getByText('PAGE-28'))
    expect(screen.getByRole('menuitem', { name: 'Detail order' })).toHaveFocus()
    fireEvent.keyDown(screen.getByRole('menu'), { key: 'End' })
    expect(
      screen.getByRole('menuitem', { name: 'Balik pilihan halaman ini' }),
    ).toHaveFocus()
    fireEvent.keyDown(screen.getByRole('menu'), { key: 'ArrowUp' })
    fireEvent.keyDown(screen.getByRole('menu'), { key: 'ArrowUp' })
    fireEvent.keyDown(screen.getByRole('menu'), { key: 'ArrowUp' })
    const remove = screen.getByRole('menuitem', { name: 'Hapus order' })
    expect(remove).toHaveFocus()
    fireEvent.click(remove)
    expect(
      screen.getByRole('button', { name: 'Ya, hapus order' }),
    ).toBeInTheDocument()
    expect(
      fetchSpy.mock.calls.some(([, options]) => options?.method === 'DELETE'),
    ).toBe(false)
    fireEvent.click(screen.getByRole('button', { name: 'Batal' }))
    const selectAll = screen.getByRole('checkbox', {
      name: 'Pilih semua hasil filter',
    })
    fireEvent.contextMenu(selectAll)
    fireEvent.click(screen.getByRole('menuitem', { name: 'Pilih halaman ini' }))
    expect(screen.getByText('3 dipilih')).toBeInTheDocument()
    fireEvent.contextMenu(selectAll)
    fireEvent.click(
      screen.getByRole('menuitem', { name: 'Balik pilihan halaman ini' }),
    )
    expect(screen.queryByText('3 dipilih')).not.toBeInTheDocument()
    fireEvent.click(
      screen.getByRole('checkbox', { name: 'Pilih order PAGE-27' }),
    )
    fireEvent.click(
      screen.getByRole('checkbox', { name: 'Pilih order PAGE-28' }),
    )
    fireEvent.contextMenu(screen.getByText('PAGE-28'))
    fireEvent.click(
      screen.getByRole('menuitem', { name: 'Reset aktual terpilih' }),
    )
    expect(screen.getByRole('dialog')).toHaveTextContent(
      'Reset aktual untuk 2 order?',
    )
    fireEvent.click(screen.getByRole('button', { name: 'Ya, reset aktual' }))
    await waitFor(() => {
      const deletes = fetchSpy.mock.calls.filter(
        ([, options]) => options?.method === 'DELETE',
      )
      expect(deletes.map(([url]) => url)).toEqual([
        '/api/v1/repacking/orders/entry-26',
        '/api/v1/repacking/orders/entry-27',
      ])
    })
  })

  it('requires a mode on a dual-use center and shows activity loading', async () => {
    const fetchSpy = vi
      .spyOn(globalThis, 'fetch')
      .mockImplementation(async (path, init) => {
        if (init?.method === 'POST') return Response.json({ id: 1 })
        if (String(path).endsWith('/activities/standards')) {
          return Response.json({
            items: [{ id: 1, name: 'Cuci filter', durationSec: 1800, mp: 2 }],
          })
        }
        if (String(path).endsWith('/work-centers')) {
          return Response.json({
            items: [
              {
                id: 1,
                workCenter: 'SBA-73',
                machineType: 'packing',
                status: 'active',
              },
            ],
          })
        }
        return Response.json({ items: [] })
      })
    renderApp(<RepackingActivitiesPage />, '/repacking/activities')
    fireEvent.click(screen.getByRole('button', { name: 'Tambah catatan' }))
    await screen.findAllByRole('option', { name: 'SBA-73' })
    expect(screen.getByLabelText('Work Center (opsional)')).toHaveValue('')
    fireEvent.change(screen.getByLabelText('Work Center (opsional)'), {
      target: { value: 'SBA-73' },
    })
    expect(screen.getByLabelText('Mode')).toHaveValue('')
    fireEvent.change(screen.getByLabelText('Mode'), {
      target: { value: 'packing' },
    })
    fireEvent.change(screen.getByLabelText('Tanggal aktivitas'), {
      target: { value: '2026-10-21' },
    })
    fireEvent.change(screen.getByLabelText('Aktivitas'), {
      target: { value: '1' },
    })
    fireEvent.change(screen.getByLabelText('Jumlah kejadian'), {
      target: { value: '2' },
    })
    expect(screen.getByText(/2 jam-orang aktivitas/)).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Simpan' }))
    await waitFor(() =>
      expect(fetchSpy).toHaveBeenCalledWith(
        '/api/v1/repacking/activities',
        expect.objectContaining({
          method: 'POST',
          body: expect.stringContaining('"mode":"packing"'),
        }),
      ),
    )
  })

  it('sends filled activity master fields using the seconds API contract and allows a blank Work Center', async () => {
    const fetchSpy = vi
      .spyOn(globalThis, 'fetch')
      .mockImplementation(async (path, init) => {
        if (init?.method === 'POST') return Response.json({ id: 1 })
        if (String(path).endsWith('/activities/standards')) {
          return Response.json({ items: [] })
        }
        return Response.json({ items: [] })
      })
    renderApp(<RepackingActivitiesPage />, '/repacking/activities')
    fireEvent.click(screen.getByRole('button', { name: 'Master Aktivitas' }))
    fireEvent.click(
      await screen.findByRole('button', { name: 'Tambah master' }),
    )

    fireEvent.change(screen.getByLabelText('Nama aktivitas'), {
      target: { value: 'Cuci filter' },
    })
    fireEvent.change(screen.getByLabelText('Waktu (s) per kejadian'), {
      target: { value: '180' },
    })
    fireEvent.change(screen.getByLabelText('MP standar'), {
      target: { value: '2' },
    })
    expect(screen.getByLabelText('Work Center (opsional)')).toHaveValue('')
    fireEvent.click(screen.getByRole('button', { name: 'Simpan' }))

    await waitFor(() => {
      const request = fetchSpy.mock.calls.find(
        ([path, init]) =>
          String(path).endsWith('/activities/standards') &&
          init?.method === 'POST',
      )
      expect(request).toBeDefined()
      expect(JSON.parse(String(request?.[1]?.body))).toEqual({
        id: 0,
        name: 'Cuci filter',
        workCenter: '',
        durationSec: 180,
        mp: 2,
      })
    })
  })

  it('filters activity rows and bulk deletes selected results', async () => {
    const activityRows = [
      {
        id: 1,
        date: '2026-12-01',
        workCenter: 'KONY-82',
        mode: 'packing',
        standardId: 1,
        name: 'Cuci filter',
        durationSec: 180,
        mp: 2,
        occurrences: 1,
        employeeNames: ['Siti', 'Andi'],
        loadingHours: 0.1,
      },
      {
        id: 2,
        date: '2026-12-02',
        workCenter: 'KONY-82',
        mode: 'packing',
        standardId: 2,
        name: 'Ganti filter',
        durationSec: 240,
        mp: 1,
        occurrences: 1,
        employeeNames: ['Siti'],
        loadingHours: 0.1,
      },
    ]
    const fetchSpy = vi
      .spyOn(globalThis, 'fetch')
      .mockImplementation(async (path, init) => {
        if (init?.method === 'DELETE')
          return new Response(null, { status: 204 })
        if (String(path).endsWith('/activities/standards')) {
          return Response.json({ items: [] })
        }
        if (String(path).endsWith('/activities')) {
          return Response.json({ items: activityRows })
        }
        if (String(path).endsWith('/work-centers')) {
          return Response.json({
            items: [
              {
                id: 1,
                workCenter: 'KONY-82',
                machineType: 'packing',
                status: 'active',
              },
            ],
          })
        }
        return Response.json({ items: [] })
      })
    renderApp(<RepackingActivitiesPage />, '/repacking/activities')
    expect(await screen.findByText('Ganti filter')).toBeInTheDocument()
    fireEvent.change(
      screen.getByPlaceholderText('Cari aktivitas, Work Center, atau Nama MP'),
      { target: { value: 'cuci' } },
    )
    expect(screen.getByText('Cuci filter')).toBeInTheDocument()
    expect(screen.queryByText('Ganti filter')).not.toBeInTheDocument()
    const row = screen.getByRole('row', { name: /Cuci filter/ })
    fireEvent.contextMenu(row)
    fireEvent.click(
      screen.getByRole('menuitem', { name: 'Pilih semua hasil filter' }),
    )
    expect(
      screen.getByRole('checkbox', { name: 'Pilih semua hasil filter' }),
    ).toBeChecked()
    fireEvent.contextMenu(row)
    fireEvent.click(
      screen.getByRole('menuitem', { name: 'Hapus data terpilih' }),
    )
    fireEvent.click(await screen.findByRole('button', { name: 'Ya, hapus' }))

    await screen.findByText('1 data aktivitas dihapus')
    expect(
      fetchSpy.mock.calls.filter(([, init]) => init?.method === 'DELETE'),
    ).toHaveLength(1)
  })

  it('shows Packing KPIs in their proper units and renders both charts', async () => {
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (path) =>
      String(path).endsWith('/work-centers')
        ? Response.json({ items: [] })
        : Response.json({
            totalOrders: 2,
            resolvedOrders: 1,
            unresolvedMasterOrders: 0,
            totalLoadingHours: 10,
            totalWorkingHours: 8,
            averageWhePercent: 125,
            totalPlanningKemasanKg: 11000,
            totalAktualBeratKg: 5000,
            totalLossPackingKg: 10,
            planningOrders: 2,
            daily: [
              {
                date: '2026-09-01',
                loadingHours: 10,
                workingHours: 8,
                whePercent: 125,
                planningKemasanKg: 11000,
                aktualBeratKg: 5000,
                lossPackingKg: 10,
                planningOrders: 2,
                actualOrders: 1,
              },
            ],
            byWorkCenter: [],
          }),
    )
    renderApp(<RepackingDashboardPage />, '/repacking')
    expect(
      screen.getByRole('heading', { name: 'Dashboard Packing' }),
    ).toBeInTheDocument()
    await screen.findByText('11.000 kg')
    expect(screen.getByText('5.000 kg')).toBeInTheDocument()
    expect(screen.getByText('10 kg')).toBeInTheDocument()
    expect(screen.getByText('125%')).toBeInTheDocument()
    expect(screen.getAllByTestId('packing-chart')).toHaveLength(2)
    expect(
      screen.queryByRole('heading', { name: 'Aktual Packing' }),
    ).not.toBeInTheDocument()
    const fetchSpy = vi.mocked(globalThis.fetch)
    fetchSpy.mockImplementation(async (path) =>
      String(path).endsWith('/work-centers')
        ? Response.json({ items: [] })
        : Response.json({
            totalOrders: 1,
            resolvedOrders: 0,
            unresolvedMasterOrders: 0,
            totalLoadingHours: 1,
            totalWorkingHours: 0,
            averageWhePercent: 0,
            totalPlanningKemasanKg: 1000,
            totalAktualBeratKg: 0,
            totalLossPackingKg: 0,
            planningOrders: 1,
            daily: [],
            byWorkCenter: [],
          }),
    )
    fireEvent.change(screen.getByLabelText('Tanggal akhir'), {
      target: { value: '2026-09-02' },
    })
    fireEvent.change(screen.getByLabelText('Tanggal awal'), {
      target: { value: '2026-09-02' },
    })
    expect(
      screen.queryByRole('button', { name: 'Terapkan' }),
    ).not.toBeInTheDocument()
    await screen.findByText('1.000 kg')
    expect(fetchSpy.mock.calls.at(-1)?.[0]).toBe(
      '/api/v1/repacking/dashboard?includeOptional=true&from=2026-09-02&to=2026-09-02',
    )
    expect(screen.queryByText('125%')).not.toBeInTheDocument()
    expect(screen.queryByText('5.000 kg')).not.toBeInTheDocument()
    expect(screen.queryByText('10 kg')).not.toBeInTheDocument()
  })

  it('shows a legacy-name suggestion and only saves it after confirmation', async () => {
    const preview = {
      sourceRows: 1,
      candidateRows: 1,
      outsideScopeRows: 0,
      readyRows: 0,
      optionalRows: 0,
      invalidRows: 0,
      packingCenters: 1,
      ignoredCenters: 0,
      issues: [
        {
          code: 'MISSING_MASTER_CYCLETIME',
          workCenter: 'SBA-29',
          itemNumber: '050603511042',
          itemName: 'HQ-113 G Dus 12 X 500 gr',
          count: 1,
          examples: [{ production: '260903016', row: 68 }],
          suggestions: [
            {
              legacyName: 'HQ-113 Dus 12 X 500 gr',
              score: 95,
              cycleTimeSec: 211.6,
              mp: 2,
              beratPerKemasan: 6,
            },
          ],
        },
      ],
    }
    const fetchSpy = vi
      .spyOn(globalThis, 'fetch')
      .mockResolvedValueOnce(Response.json(preview))
      .mockResolvedValueOnce(
        Response.json({ ...preview, readyRows: 1, issues: [] }),
      )
    const { container } = renderApp(
      <RepackingImportPage />,
      '/repacking/import',
    )
    const input =
      container.querySelector<HTMLInputElement>('input[type="file"]')
    if (!input) throw new Error('File input missing')
    fireEvent.change(input, {
      target: { files: [new File(['fixture'], 'tes.xlsx')] },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Preview workbook' }))
    const confirm = await screen.findByRole('button', {
      name: 'Pakai standar ini',
    })
    expect(screen.getByText(/050603511042.*HQ-113 G Dus/)).toBeInTheDocument()
    expect(fetchSpy).toHaveBeenCalledTimes(1)
    fireEvent.click(confirm)
    await waitFor(() =>
      expect(
        screen.queryByRole('button', { name: 'Pakai standar ini' }),
      ).not.toBeInTheDocument(),
    )
    expect(fetchSpy.mock.calls[1]?.[0]).toBe(
      '/api/v1/repacking/import/preview/alias',
    )
    expect(
      (fetchSpy.mock.calls[1]?.[1]?.body as FormData).get('legacyName'),
    ).toBe('HQ-113 Dus 12 X 500 gr')
  })

  it('carries a selected conflict row from review through import', async () => {
    const row = {
      row: 77,
      itemNumber: 'Q-Plast Dus 144 X 40 gr',
      workCenter: '92',
      reason: 'CONFLICTING_CYCLE_TIME_ROWS',
      cycleTimeSec: 3428,
      mp: 1,
      beratPerKemasan: 5.76,
    }
    const preview = { issues: [], rejectedCycleTimes: [row] }
    const fetchSpy = vi
      .spyOn(globalThis, 'fetch')
      .mockResolvedValueOnce(Response.json(preview))
      .mockResolvedValueOnce(
        Response.json({ issues: [], rejectedCycleTimes: [] }),
      )
      .mockResolvedValueOnce(
        Response.json({ rawAxCount: 1, cycleTimesCount: 1 }),
      )
    const { container } = renderApp(
      <RepackingImportPage />,
      '/repacking/import',
    )
    const input =
      container.querySelector<HTMLInputElement>('input[type="file"]')
    if (!input) throw new Error('File input missing')
    fireEvent.change(input, {
      target: { files: [new File(['fixture'], 'tes.xlsx')] },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Preview workbook' }))
    fireEvent.click(
      await screen.findByRole('button', { name: 'Pakai baris 77' }),
    )
    await screen.findByText(
      'Pilihan review akan disimpan saat konfirmasi impor.',
    )
    fireEvent.click(screen.getByRole('button', { name: 'Konfirmasi impor' }))
    await screen.findByText('Import selesai')
    for (const call of fetchSpy.mock.calls.slice(1)) {
      expect((call[1]?.body as FormData).get('cycleReviewChoices')).toBe(
        '{"useRows":[77]}',
      )
    }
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
    expect(m.effectiveCycleTimeSec).toBe(12)
    expect(m.workingHours).toBeCloseTo(24, 4)
    expect(m.whePercent).toBeCloseTo(41.6667, 3)
    expect(m.planningKemasanKg).toBeCloseTo(500, 4)
    expect(m.aktualBeratKg).toBeCloseTo(480, 4)
    expect(m.lossPacking).toBeCloseTo(20, 4)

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
                    workCenter: 'Kony 81',
                    machineType: 'packing',
                    productionBatch: 'B1',
                    moduleId: 'M1',
                    itemName: 'Kony 500g',
                    employeeId: '',
                    employeeName: '',
                    cycleTimeSec: 18,
                    manPower: 2,
                    workHoursPerPerson: 8,
                    beratPerKemasan: 0.5,
                    missingMasters: null,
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
                    workCenter: 'SBA-80',
                    machineType: 'packing',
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
                  {
                    rawAxId: 3,
                    production: 'optional-order',
                    itemNumber: 'ITM-003',
                    itemName: 'Optional packing',
                    employeeName: '',
                    workCenter: 'SBA-73',
                    machineType: 'packing',
                    missingMasters: null,
                  },
                  {
                    rawAxId: 4,
                    entryId: 'old-process-entry',
                    production: 'process-order',
                    itemNumber: 'ITM-004',
                    itemName: 'Old process entry',
                    employeeName: '',
                    workCenter: 'SBA-80',
                    machineType: 'proses',
                    missingMasters: null,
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
        if (
          url.includes('/api/v1/repacking/masters/cycle-times') &&
          init?.method === 'POST'
        ) {
          return Promise.resolve(
            new Response(JSON.stringify({ id: 1 }), { status: 200 }),
          )
        }
        return Promise.resolve(new Response(null, { status: 404 }))
      })

    renderApp(<RepackingOrdersPage canManage />)

    await waitFor(() => {
      expect(screen.getByText('261205001')).toBeInTheDocument()
      expect(screen.getByText('Master Kosong')).toBeInTheDocument()
    })
    const centerFilter = screen.getByLabelText('Work Center')
    expect(screen.getByText('optional-order')).toBeInTheDocument()
    fireEvent.change(centerFilter, { target: { value: 'extended' } })
    expect(screen.getByText('optional-order')).toBeInTheDocument()
    expect(screen.queryByText('process-order')).not.toBeInTheDocument()
    fireEvent.change(centerFilter, { target: { value: 'default' } })

    fireEvent.click(screen.getByRole('button', { name: 'Lengkapi' }))
    expect(screen.getByRole('dialog')).toBeInTheDocument()
    expect(screen.getByText('CT Standard · ITM-MISSING')).toBeInTheDocument()
    fireEvent.change(screen.getByLabelText('CT Standard (s)'), {
      target: { value: '18' },
    })
    fireEvent.change(screen.getByLabelText('MP minimum'), {
      target: { value: '2' },
    })
    fireEvent.change(screen.getByLabelText('Berat/Kms (Kg)'), {
      target: { value: '0.5' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Simpan CT Standard' }))
    await waitFor(() => {
      expect(fetchSpy).toHaveBeenCalledWith(
        '/api/v1/repacking/masters/cycle-times',
        expect.objectContaining({
          method: 'POST',
          body: JSON.stringify({
            itemNumber: 'ITM-MISSING',
            workCenter: 'SBA-80',
            cycleTimeSec: 18,
            mp: 2,
            beratPerKemasan: 0.5,
          }),
        }),
      )
    })
    fireEvent.click(screen.getByRole('button', { name: 'Detail order' }))
    expect(screen.getAllByText('Item Packing').length).toBeGreaterThan(0)
    expect(screen.getAllByText('Missing Master Item').length).toBeGreaterThan(0)
    fireEvent.click(screen.getByRole('button', { name: 'Close modal' }))
    fireEvent.click(
      within(screen.getByRole('row', { name: /261205001/ })).getByRole(
        'button',
        { name: 'Input' },
      ),
    )

    const whInput = screen.getByLabelText(/Working Hours \/ MP/i)
    expect(whInput).toHaveValue(8)
    fireEvent.change(whInput, { target: { value: '7.5' } })
    fireEvent.focus(
      screen.getByRole('combobox', { name: 'Cari MP (nama atau ID)' }),
    )
    fireEvent.mouseDown(
      await screen.findByRole('option', { name: /EMP-01.*Siti/ }),
    )
    fireEvent.change(screen.getByLabelText(/Aktual Qty/i), {
      target: { value: '950' },
    })

    fireEvent.click(screen.getByRole('button', { name: /^Simpan$/i }))

    await waitFor(() => {
      expect(fetchSpy).toHaveBeenCalledWith(
        '/api/v1/repacking/orders',
        expect.objectContaining({
          method: 'POST',
          body: expect.stringContaining('"workHoursPerPerson":7.5'),
        }),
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

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Tambah master' }))
    expect(screen.getByRole('dialog')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: /Simpan Master/i }))
    expect(screen.getByRole('alert')).toHaveTextContent(/wajib diisi/i)
  })

  it('opens edit and confirms a master deletion inside the popup', async () => {
    const employee = {
      id: 'EMP-01',
      name: 'Siti',
      position: 'Operator',
      status: 'active',
    }
    const requests = vi
      .spyOn(globalThis, 'fetch')
      .mockImplementation(async (_path, init) =>
        init?.method === 'DELETE'
          ? new Response(null, { status: 204 })
          : Response.json({ items: [employee] }),
      )
    renderApp(<RepackingMastersPage mode="employees" />, '/repacking/employees')
    fireEvent.click(await screen.findByRole('button', { name: 'Edit' }))
    expect(await screen.findByRole('dialog')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Hapus master' }))
    expect(
      requests.mock.calls.filter(([, init]) => init?.method === 'DELETE'),
    ).toHaveLength(0)
    fireEvent.click(screen.getByRole('button', { name: 'Ya, hapus' }))
    await waitFor(() =>
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument(),
    )
    expect(requests).toHaveBeenCalledWith(
      '/api/v1/repacking/masters/employees/EMP-01',
      expect.objectContaining({ method: 'DELETE' }),
    )
  })
})
