import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { FormulasPage } from './formulas-page'

function renderWithQuery(ui: React.ReactElement) {
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  return render(<QueryClientProvider client={qc}>{ui}</QueryClientProvider>)
}

afterEach(() => {
  vi.restoreAllMocks()
})

describe('FormulasPage', () => {
  it('renders Mode 1 by default and requires validation in Mode 2 DSL before saving', async () => {
    const fetchMock = vi
      .spyOn(globalThis, 'fetch')
      .mockImplementation(async (input) => {
        const url = typeof input === 'string' ? input : input.toString()
        if (url.endsWith('/api/v1/formulas')) {
          return new Response(
            JSON.stringify({
              items: [
                {
                  ruleKey: 'packing_loading_hours',
                  label: 'Packing Loading Hours (MH)',
                  description: 'Menghitung jam kerja packing.',
                  category: 'loading',
                  activeMode: 'structured',
                  structuredConfig: { secondsPerHour: 3600 },
                  dslExpression: '@quantity * @packing_ct / 3600',
                  defaultDslExpression: '@quantity * @packing_ct / 3600',
                  updatedAt: '2026-12-05T00:00:00Z',
                },
              ],
              variables: {
                quantity: 'Quantity',
                packing_ct: 'Packing CT',
              },
            }),
            { status: 200 },
          )
        }
        if (url.endsWith('/api/v1/formulas/validate')) {
          return new Response(
            JSON.stringify({ valid: true, previewResult: 6.73, variables: {} }),
            { status: 200 },
          )
        }
        return new Response(JSON.stringify({}), { status: 200 })
      })

    renderWithQuery(<FormulasPage />)

    // Default Mode 1: Simpan Rumus enabled
    const saveBtn = await screen.findByRole('button', { name: 'Simpan Rumus' })
    expect(saveBtn).toBeEnabled()

    // Switch to Mode 2 DSL
    fireEvent.click(screen.getByRole('button', { name: /Mode 2: DSL Editor/i }))
    expect(screen.getByRole('button', { name: 'Simpan Rumus' })).toBeDisabled()

    // Click snippet & validate
    fireEvent.click(screen.getByRole('button', { name: '@quantity' }))
    fireEvent.click(screen.getByRole('button', { name: 'Validasi Rumus' }))

    await waitFor(() => {
      expect(screen.getByText('Rumus Valid')).toBeInTheDocument()
    })
    expect(screen.getByRole('button', { name: 'Simpan Rumus' })).toBeEnabled()
    expect(fetchMock).toHaveBeenCalled()
  })
})
