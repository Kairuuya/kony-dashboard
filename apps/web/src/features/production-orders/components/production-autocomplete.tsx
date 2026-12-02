import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import {
  AutocompleteInput,
  type AutocompleteOption,
} from '../../../components/ui/autocomplete-input'
import { useDebouncedValue } from '../../../hooks/use-debounced-value'
import { fetchProductionOrders } from '../../production/api'
import type { ProductionFilterState } from '../../production/types'

interface ProductionAutocompleteProps {
  value: string
  filters: ProductionFilterState
  onCommit: (nextValue: string) => void
}

export function ProductionAutocomplete({
  value,
  filters,
  onCommit,
}: ProductionAutocompleteProps) {
  const [draft, setDraft] = useState(value)
  const debouncedSuggest = useDebouncedValue(draft.trim(), 180)
  const shouldFetch = debouncedSuggest.length >= 2

  const suggestQuery = useQuery({
    queryKey: [
      'orders',
      'suggest',
      filters.snapshotId,
      filters.snapshotScope,
      debouncedSuggest,
    ],
    queryFn: () =>
      fetchProductionOrders(
        { ...filters, production: debouncedSuggest },
        1,
        8,
        'productionCode',
        'ASC',
      ),
    enabled: shouldFetch,
    staleTime: 15_000,
  })

  const options: AutocompleteOption[] = shouldFetch
    ? (suggestQuery.data?.data ?? []).map((o) => ({
        value: o.productionCode,
        subtitle: o.itemName,
        badge: o.status,
      }))
    : []

  return (
    <AutocompleteInput
      type="search"
      ariaLabel="Search Production"
      value={value}
      placeholder="Search Production ID..."
      showSearchIcon
      options={options}
      isLoading={suggestQuery.isFetching}
      dropdownClassName="w-80"
      emptyLabel="No matching Production IDs"
      inputClassName="w-52 rounded-lg border border-slate-300 bg-white py-1.5 pl-8 pr-3 text-xs text-slate-900 placeholder:text-slate-400 transition focus:border-blue-600 focus:outline-none"
      onDraftChange={setDraft}
      onCommit={onCommit}
    />
  )
}
