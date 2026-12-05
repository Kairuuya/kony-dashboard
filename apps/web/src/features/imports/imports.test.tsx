import { QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createAppQueryClient } from '../../app/providers'
import { CURRENT_USER_QUERY_KEY } from '../auth/use-current-user'
import { ImportPreviewPage } from './import-preview-page'

describe('ImportPreviewPage', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('requires latest-export confirmation before enabling Apply Snapshot', async () => {
    const qc = createAppQueryClient()
    qc.setQueryData(CURRENT_USER_QUERY_KEY, {
      id: 'u-1',
      email: 'pm@kony.co.id',
      username: 'pm',
      displayName: 'Prod Manager',
      role: 'production_manager',
    })

    const mockBatch = {
      id: 'batch-1',
      originalFilename: 'Data Ax Sistem.xlsx',
      fileSha256: 'abc',
      uploadedBy: 'u-1',
      sourceExportedAt: null,
      latestExportConfirmed: false,
      confirmedBy: null,
      confirmedAt: null,
      state: 'ready_for_review',
      duplicateOfBatchId: null,
      totalRows: 16377,
      validRows: 16377,
      invalidRows: 0,
      newRows: 100,
      updatedRows: 20,
      unchangedRows: 16257,
      missingRows: 3,
      warnings: [],
      errorSummary: [],
      rejectionReason: null,
      uploadedAt: '2026-11-30T09:00:00Z',
      processedAt: '2026-11-30T09:00:05Z',
      appliedAt: null,
    }

    vi.spyOn(globalThis, 'fetch').mockImplementation((input) => {
      const url = typeof input === 'string' ? input : input.toString()
      if (url.includes('/preview')) {
        return Promise.resolve(
          new Response(
            JSON.stringify({
              batch: mockBatch,
              errorsPage: [],
              errorsTotal: 0,
              page: 1,
              pageSize: 25,
            }),
            { status: 200, headers: { 'Content-Type': 'application/json' } },
          ),
        )
      }
      return Promise.resolve(
        new Response(JSON.stringify({ batch: mockBatch }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        }),
      )
    })

    render(
      <QueryClientProvider client={qc}>
        <MemoryRouter initialEntries={['/imports/batch-1']}>
          <Routes>
            <Route path="/imports/:importId" element={<ImportPreviewPage />} />
          </Routes>
        </MemoryRouter>
      </QueryClientProvider>,
    )

    await waitFor(() => {
      expect(screen.getByText('Data Ax Sistem.xlsx')).toBeInTheDocument()
    })

    const applyButton = screen.getByRole('button', { name: /apply snapshot/i })
    expect(applyButton).toBeDisabled()

    const checkbox = screen.getByRole('checkbox')
    fireEvent.click(checkbox)
    expect(applyButton).toBeEnabled()

    expect(
      screen.getByRole('link', { name: /download original/i }),
    ).toHaveAttribute('href', '/api/v1/imports/batch-1/file')
    expect(
      screen.getByRole('link', { name: /preview on dashboard/i }),
    ).toHaveAttribute('href', '/?snapshotId=batch-1')
  })

  it('shows case-variant warning with Merge and Keep Separate actions', async () => {
    const qc = createAppQueryClient()
    qc.setQueryData(CURRENT_USER_QUERY_KEY, {
      id: 'u-1',
      email: 'pm@kony.co.id',
      username: 'pm',
      displayName: 'Prod Manager',
      role: 'production_manager',
    })

    const mockBatch = {
      id: 'batch-2',
      originalFilename: 'Data Ax Sistem.xlsx',
      fileSha256: 'def',
      uploadedBy: 'u-1',
      sourceExportedAt: null,
      latestExportConfirmed: false,
      confirmedBy: null,
      confirmedAt: null,
      state: 'ready_for_review',
      duplicateOfBatchId: null,
      totalRows: 10,
      validRows: 10,
      invalidRows: 0,
      newRows: 10,
      updatedRows: 0,
      unchangedRows: 0,
      missingRows: 0,
      warnings: [
        {
          rowNumber: 2,
          field: 'Work center',
          code: 'work_center_case_variant',
          message:
            'Case-only variants in Work center: "KONY" (8 rows), "kony" (2 rows)',
          severity: 'warning',
          variants: [
            { value: 'KONY', count: 8 },
            { value: 'kony', count: 2 },
          ],
          suggestedCanonical: 'KONY',
        },
      ],
      errorSummary: [],
      rejectionReason: null,
      uploadedAt: '2026-11-30T09:00:00Z',
      processedAt: '2026-11-30T09:00:05Z',
      appliedAt: null,
    }

    const fetchSpy = vi
      .spyOn(globalThis, 'fetch')
      .mockImplementation((input, init) => {
        const url = typeof input === 'string' ? input : input.toString()
        if (url.includes('/resolve-case-variant') && init?.method === 'POST') {
          return Promise.resolve(
            new Response(
              JSON.stringify({
                batch: {
                  ...mockBatch,
                  warnings: [
                    { ...mockBatch.warnings[0], resolution: 'merged:KONY' },
                  ],
                },
              }),
              { status: 200, headers: { 'Content-Type': 'application/json' } },
            ),
          )
        }
        if (url.includes('/preview')) {
          return Promise.resolve(
            new Response(
              JSON.stringify({
                batch: mockBatch,
                errorsPage: [],
                errorsTotal: 0,
                page: 1,
                pageSize: 25,
              }),
              { status: 200, headers: { 'Content-Type': 'application/json' } },
            ),
          )
        }
        return Promise.resolve(
          new Response(JSON.stringify({ batch: mockBatch }), {
            status: 200,
            headers: { 'Content-Type': 'application/json' },
          }),
        )
      })

    render(
      <QueryClientProvider client={qc}>
        <MemoryRouter initialEntries={['/imports/batch-2']}>
          <Routes>
            <Route path="/imports/:importId" element={<ImportPreviewPage />} />
          </Routes>
        </MemoryRouter>
      </QueryClientProvider>,
    )

    await waitFor(() => {
      expect(screen.getByText(/Validation Warnings \(1\)/i)).toBeInTheDocument()
    })

    const useKonyButton = screen.getByRole('button', { name: /Use “KONY”/ })
    expect(
      screen.getByRole('button', { name: /Keep Separate/i }),
    ).toBeInTheDocument()

    fireEvent.click(useKonyButton)
    fireEvent.click(screen.getByRole('button', { name: /^Confirm$/i }))

    await waitFor(() => {
      expect(fetchSpy).toHaveBeenCalledWith(
        '/api/v1/imports/batch-2/resolve-case-variant',
        expect.objectContaining({ method: 'POST' }),
      )
    })
  })
})
