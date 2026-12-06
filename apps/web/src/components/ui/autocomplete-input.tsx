import { Search } from 'lucide-react'
import { useEffect, useId, useRef, useState } from 'react'

export interface AutocompleteOption {
  value: string
  label?: string
  subtitle?: string
  badge?: string
}

interface AutocompleteInputProps {
  id?: string
  ariaLabel: string
  value: string
  placeholder?: string
  minChars?: number
  options: AutocompleteOption[]
  isLoading?: boolean
  showSearchIcon?: boolean
  type?: 'text' | 'search'
  wrapperClassName?: string
  inputClassName?: string
  dropdownClassName?: string
  emptyLabel?: string
  onDraftChange?: (draft: string) => void
  onCommit: (nextValue: string) => void
  onOptionSelect?: (value: string) => void
}

function HighlightMatch({ text, needle }: { text: string; needle: string }) {
  const clean = needle.trim()
  if (!clean) return <>{text}</>
  const idx = text.toLowerCase().indexOf(clean.toLowerCase())
  if (idx < 0) return <>{text}</>
  const before = text.slice(0, idx)
  const match = text.slice(idx, idx + clean.length)
  const after = text.slice(idx + clean.length)
  return (
    <>
      {before}
      <mark className="rounded bg-blue-100 px-0.5 text-blue-900">{match}</mark>
      {after}
    </>
  )
}

export function AutocompleteInput({
  id,
  ariaLabel,
  value,
  placeholder,
  minChars = 2,
  options,
  isLoading = false,
  showSearchIcon = false,
  type = 'text',
  wrapperClassName = 'relative',
  inputClassName = 'w-full rounded-lg border border-slate-300 bg-white px-3 py-1.5 text-xs text-slate-900 placeholder:text-slate-400 transition focus:border-blue-600 focus:outline-none',
  dropdownClassName = 'w-72',
  emptyLabel = 'No matching suggestions',
  onDraftChange,
  onCommit,
  onOptionSelect,
}: AutocompleteInputProps) {
  const listboxId = useId()
  const containerRef = useRef<HTMLDivElement>(null)
  const timerRef = useRef<number | undefined>(undefined)
  const [draft, setDraft] = useState<string | null>(null)
  const [open, setOpen] = useState(false)
  const [activeIndex, setActiveIndex] = useState(0)

  const currentText = draft ?? value
  const trimmed = currentText.trim()
  const showDropdown = open && trimmed.length >= minChars
  const clampedIndex =
    options.length === 0 ? 0 : Math.min(activeIndex, options.length - 1)

  useEffect(() => {
    return () => {
      if (timerRef.current !== undefined) {
        window.clearTimeout(timerRef.current)
      }
    }
  }, [])

  useEffect(() => {
    if (!open) return
    function onPointerDown(event: MouseEvent) {
      if (
        containerRef.current &&
        !containerRef.current.contains(event.target as Node)
      ) {
        setOpen(false)
      }
    }
    document.addEventListener('mousedown', onPointerDown)
    return () => document.removeEventListener('mousedown', onPointerDown)
  }, [open])

  function commitImmediate(nextVal: string, isOption = false) {
    if (timerRef.current !== undefined) {
      window.clearTimeout(timerRef.current)
      timerRef.current = undefined
    }
    setDraft(null)
    setOpen(false)
    setActiveIndex(0)
    onDraftChange?.(nextVal)
    if (isOption && onOptionSelect) onOptionSelect(nextVal)
    else onCommit(nextVal)
  }

  return (
    <div
      ref={containerRef}
      className={wrapperClassName}
      onBlur={(event) => {
        if (!event.currentTarget.contains(event.relatedTarget)) setOpen(false)
      }}
    >
      {showSearchIcon && (
        <Search className="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-slate-400" />
      )}
      <input
        id={id}
        type={type}
        role="combobox"
        aria-expanded={showDropdown}
        aria-controls={listboxId}
        aria-autocomplete="list"
        aria-label={ariaLabel}
        value={currentText}
        onFocus={() => {
          if (trimmed.length >= minChars) {
            setOpen(true)
            onDraftChange?.(currentText)
          }
        }}
        onChange={(e) => {
          const val = e.target.value
          setDraft(val)
          setActiveIndex(0)
          setOpen(val.trim().length >= minChars)
          onDraftChange?.(val)
          if (timerRef.current !== undefined) {
            window.clearTimeout(timerRef.current)
          }
          timerRef.current = window.setTimeout(() => {
            setDraft(null)
            onCommit(val)
          }, 280)
        }}
        onKeyDown={(e) => {
          if (e.key === 'Escape') {
            if (showDropdown) {
              e.preventDefault()
              e.stopPropagation()
            }
            setOpen(false)
            return
          }
          if (!showDropdown || options.length === 0) {
            if (e.key === 'Enter') {
              commitImmediate(currentText)
            }
            return
          }
          if (e.key === 'ArrowDown') {
            e.preventDefault()
            setActiveIndex((prev) => (prev + 1) % options.length)
          } else if (e.key === 'ArrowUp') {
            e.preventDefault()
            setActiveIndex(
              (prev) => (prev - 1 + options.length) % options.length,
            )
          } else if (e.key === 'Enter') {
            e.preventDefault()
            const chosen = options[clampedIndex]
            if (chosen) {
              commitImmediate(chosen.value, true)
            }
          }
        }}
        placeholder={placeholder}
        className={inputClassName}
      />

      {showDropdown && (
        <div
          id={listboxId}
          role="listbox"
          className={`absolute left-0 top-full z-30 mt-1.5 max-w-[90vw] overflow-hidden rounded-xl border border-slate-200 bg-white shadow-xl ${dropdownClassName}`}
        >
          <div className="border-b border-slate-100 bg-slate-50/70 px-3 py-1.5 text-[11px] font-medium text-slate-500">
            {isLoading
              ? 'Searching...'
              : options.length > 0
                ? 'Suggestions (↑ ↓ Enter)'
                : emptyLabel}
          </div>

          {options.length > 0 && (
            <ul className="max-h-60 divide-y divide-slate-100 overflow-y-auto py-1">
              {options.map((opt, idx) => {
                const isActive = idx === clampedIndex
                return (
                  <li key={`${opt.value}-${idx}`}>
                    <button
                      type="button"
                      role="option"
                      aria-selected={isActive}
                      onMouseEnter={() => setActiveIndex(idx)}
                      onMouseDown={(e) => {
                        e.preventDefault()
                        commitImmediate(opt.value, true)
                      }}
                      className={`flex w-full items-center justify-between gap-2 px-3 py-2 text-left text-xs transition ${
                        isActive
                          ? 'bg-blue-50 text-blue-950'
                          : 'hover:bg-slate-50'
                      }`}
                    >
                      <div className="min-w-0 flex-1">
                        <p className="truncate font-mono font-semibold text-slate-900">
                          <HighlightMatch
                            text={opt.label ?? opt.value}
                            needle={trimmed}
                          />
                        </p>
                        {opt.subtitle && (
                          <p className="truncate text-[11px] text-slate-500">
                            {opt.subtitle}
                          </p>
                        )}
                      </div>
                      {opt.badge && (
                        <span className="shrink-0 rounded-full border border-slate-200 bg-slate-50 px-2 py-0.5 text-[10px] font-medium text-slate-700">
                          {opt.badge}
                        </span>
                      )}
                    </button>
                  </li>
                )
              })}
            </ul>
          )}
        </div>
      )}
    </div>
  )
}
