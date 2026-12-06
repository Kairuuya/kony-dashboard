import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useTableSelection } from './use-table-selection'

function SelectionProbe({ scope }: { scope: string }) {
  const selection = useTableSelection<string>(scope)
  const ids = ['one', 'two']
  return (
    <div>
      <span data-testid="selected-count">{selection.selected.size}</span>
      <input
        type="checkbox"
        aria-label="Select one"
        checked={selection.selected.has('one')}
        onChange={(event) =>
          selection.toggle('one', event.currentTarget.checked)
        }
      />
      <button type="button" onClick={() => selection.toggleAll(ids, true)}>
        Select all
      </button>
    </div>
  )
}

describe('useTableSelection', () => {
  it('selects rows and clears stale selection when the filter scope changes', () => {
    const view = render(<SelectionProbe scope="activity|all" />)
    fireEvent.click(screen.getByRole('checkbox', { name: 'Select one' }))
    expect(screen.getByTestId('selected-count')).toHaveTextContent('1')

    fireEvent.click(screen.getByRole('button', { name: 'Select all' }))
    expect(screen.getByTestId('selected-count')).toHaveTextContent('2')

    view.rerender(<SelectionProbe scope="activity|filtered" />)
    expect(screen.getByTestId('selected-count')).toHaveTextContent('0')
  })
})
