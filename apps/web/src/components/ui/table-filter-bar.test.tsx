import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { TableFilterBar } from './table-filter-bar'

describe('TableFilterBar', () => {
  it('exposes shared search and select-all controls', () => {
    const onSearchChange = vi.fn()
    const onToggleAll = vi.fn()
    render(
      <TableFilterBar
        search=""
        onSearchChange={onSearchChange}
        searchPlaceholder="Cari aktivitas"
        selection={{
          selectedCount: 0,
          totalCount: 3,
          allSelected: false,
          onToggleAll,
          onClear: vi.fn(),
          onDelete: vi.fn(),
        }}
      />,
    )

    fireEvent.change(screen.getByPlaceholderText('Cari aktivitas'), {
      target: { value: 'filter' },
    })
    fireEvent.click(
      screen.getByRole('checkbox', { name: 'Pilih semua hasil filter' }),
    )

    expect(onSearchChange).toHaveBeenCalledWith('filter')
    expect(onToggleAll).toHaveBeenCalledWith(true)
  })
})
