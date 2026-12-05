import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { AxDashboardSection } from './ax-dashboard-section'

vi.mock('./echarts-box', () => ({
  EChartsBox: () => <div data-testid="echarts-box" />,
}))

function renderWithQuery(ui: React.ReactElement) {
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  return render(<QueryClientProvider client={qc}>{ui}</QueryClientProvider>)
}

afterEach(() => {
  vi.restoreAllMocks()
})

describe('AxDashboardSection', () => {
  it('handles null arrays from backend without crashing', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response(
        JSON.stringify({
          periodStatus: 'VALID PERIOD',
          startDate: '2026-09-01',
          endDate: '2026-09-30',
          minAvailableDate: '',
          maxAvailableDate: '',
          whePercent: 0,
          productivityIndexKgPerMh: 0,
          planningProductivityIndex: 0,
          productionLossKg: 0,
          productionLossPercent: 0,
          planningTonnageKg: 0,
          actualMaterialInputKg: 0,
          actualOutputKg: 0,
          productionAchievementPercent: 0,
          loadingBreakdown: {
            production: 0,
            packing: 0,
            prepare: 0,
            dailyActivity: 0,
            pouring: 0,
            spray: 0,
            additional: 0,
            supporting: 0,
          },
          loadingDonut: {
            utilizedHours: 0,
            remainingHours: 0,
            overloadHours: 0,
            totalLoading: 0,
            availableWorking: 0,
          },
          trends: null,
          machinePerformance: null,
          dataCompleteness: {
            productionTotal: 0,
            productionCompleted: 0,
            productionPercent: 0,
            workingDaysTotal: 0,
            workingDaysCovered: 0,
            workingHoursPercent: 0,
            unresolvedCount: 0,
            dashboardDataStatus: 'NO SCHEDULE',
            unresolvedIssues: null,
          },
        }),
        { status: 200 },
      ),
    )

    renderWithQuery(<AxDashboardSection />)

    await waitFor(() => {
      expect(screen.getByText('VALID PERIOD')).toBeInTheDocument()
    })
    expect(screen.getByText('Machine Performance Analyst')).toBeInTheDocument()
    expect(
      screen.getByText('Data Completeness and Validation'),
    ).toBeInTheDocument()
  })

  it('shows INVALID DATE RANGE when startDate > endDate', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response(JSON.stringify({ periodStatus: 'NO DATA' }), {
        status: 200,
      }),
    )

    renderWithQuery(<AxDashboardSection />)
    await waitFor(() => {
      expect(screen.getByText('NO DATA')).toBeInTheDocument()
    })
    fireEvent.change(screen.getByLabelText('Start Date'), {
      target: { value: '2026-10-05' },
    })
    fireEvent.change(screen.getByLabelText('End Date'), {
      target: { value: '2026-10-01' },
    })

    expect(screen.getByText('INVALID DATE RANGE')).toBeInTheDocument()
  })
})
