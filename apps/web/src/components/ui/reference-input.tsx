import { useMemo } from 'react'
import { useDebouncedValue } from '../../hooks/use-debounced-value'
import { referenceKey, referenceScore } from '../../lib/reference-search'
import {
  AutocompleteInput,
  type AutocompleteOption,
} from './autocomplete-input'

export type ReferenceOption = AutocompleteOption & { searchText?: string }

export function ReferenceInput({
  label,
  value,
  references,
  onChange,
  onSelect,
  isLoading,
  id,
  type = 'text',
  showAllOnFocus = false,
}: {
  label: string
  value: string
  references: ReferenceOption[]
  onChange: (value: string) => void
  onSelect?: (value: string) => void
  isLoading?: boolean
  id?: string
  type?: 'text' | 'search'
  showAllOnFocus?: boolean
}) {
  const key = useDebouncedValue(referenceKey(value))
  const options = useMemo(() => {
    if (!key) return showAllOnFocus ? references : []
    const ranked = new Map<string, { score: number; option: ReferenceOption }>()
    for (const option of references) {
      const score = referenceScore(
        key,
        option.label ?? option.value,
        option.subtitle ?? '',
        option.searchText ?? '',
      )
      if (score > (ranked.get(option.value)?.score ?? 0)) {
        ranked.set(option.value, { score, option })
      }
    }
    return [...ranked.values()]
      .sort((a, b) => b.score - a.score)
      .slice(0, 8)
      .map(({ option }) => option)
  }, [key, references, showAllOnFocus])

  return (
    <AutocompleteInput
      id={id}
      ariaLabel={label}
      placeholder={label}
      type={type}
      minChars={showAllOnFocus ? 0 : 1}
      value={value}
      options={key === referenceKey(value) ? options : []}
      onDraftChange={onChange}
      onCommit={onChange}
      onOptionSelect={onSelect}
      isLoading={isLoading || key !== referenceKey(value)}
      emptyLabel="Referensi tidak ditemukan"
    />
  )
}
