import { QueryClientProvider } from '@tanstack/react-query'
import { render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createAppQueryClient } from '../../app/providers'
import { DashboardPage } from './dashboard-page'

vi.mock('./components/echarts-box', () => ({
  EChartsBox: () => <div data-testid="echarts-box" />,
}))

describe('DashboardPage', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('renders the 13-item AX Data dashboard and snapshot switcher', async () => {
    vi.spyOn(globalThis, 'fetch').mockImplementation((input) => {
      const url = typeof input === 'string' ? input : input.toString()
      if (url.includes('/api/v1/dashboard/summary')) {
        return Promise.resolve(
          new Response(
            JSON.stringify({
              productionOrderCount: 370,
              openOrderCount: 0,
              quantitySum: '500000.000',
              distinctItemCount: 50,
              workCenterCount: 18,
              casefoldVariantGroups: 0,
              latestImportBatchId: 'b-1',
              latestImportFilename: 'Project KONY Dashboard - UAT 02.xlsm',
              latestAppliedAt: '2026-12-05T08:00:00Z',
              minScheduleDate: '2026-09-01',
              maxScheduleDate: '2026-11-03',
              activeSnapshotId: 'b-1',
              activeSnapshotState: 'applied',
              activeSnapshotFilename: 'Project KONY Dashboard - UAT 02.xlsm',
            }),
            { status: 200, headers: { 'Content-Type': 'application/json' } },
          ),
        )
      }
      if (url.includes('/api/v1/analytics/ax-dashboard')) {
        return Promise.resolve(
          new Response(
            JSON.stringify({
              periodStatus: 'VALID PERIOD',
              startDate: '2026-09-01',
              endDate: '2026-09-30',
              minAvailableDate: '2026-09-01',
              maxAvailableDate: '2026-11-03',
              whePercent: 98.53,
              productivityIndexKgPerMh: 131.7,
              planningProductivityIndex: 131.7,
              productionLossKg: 320,
              productionLossPercent: 1.02,
              planningTonnageKg: 31520,
              actualMaterialInputKg: 31200,
              actualOutputKg: 30880,
              productionAchievementPercent: 98.98,
              loadingBreakdown: {
                production: 46,
                packing: 9.99,
                prepare: 6.65,
                dailyActivity: 74.83,
                pouring: 20.57,
                spray: 6.5,
                additional: 32.6,
                supporting: 8,
              },
              loadingDonut: {
                utilizedHours: 192,
                remainingHours: 0,
                overloadHours: 13.14,
                totalLoading: 205.14,
                availableWorking: 192,
              },
              trends: [],
              machinePerformance: [],
              dataCompleteness: {
                productionTotal: 7,
                productionCompleted: 6,
                productionPercent: 85.71,
                workingDaysTotal: 2,
                workingDaysCovered: 2,
                workingHoursPercent: 100,
                unresolvedCount: 2,
                dashboardDataStatus: 'DATA INCOMPLETE',
                unresolvedIssues: [],
              },
            }),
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
      return Promise.resolve(new Response('{}', { status: 200 }))
    })

    const queryClient = createAppQueryClient()
    render(
      <QueryClientProvider client={queryClient}>
        <MemoryRouter>
          <DashboardPage />
        </MemoryRouter>
      </QueryClientProvider>,
    )

    await waitFor(() => {
      expect(screen.getByText('VALID PERIOD')).toBeInTheDocument()
    })
    expect(screen.getByText('WHE (%)')).toBeInTheDocument()
    expect(screen.getByText('Loading Hours Breakdown (MH)')).toBeInTheDocument()
    expect(screen.getByText('Machine Performance Analyst')).toBeInTheDocument()
    expect(
      screen.getByText('Data Completeness and Validation'),
    ).toBeInTheDocument()
  })
})
