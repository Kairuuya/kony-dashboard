import { useCallback, useEffect, useMemo, useState } from 'react'
import { createPortal } from 'react-dom'
import { ArrowRight, Search } from 'lucide-react'
import { useNavigate } from 'react-router-dom'
import type { UserRole } from '../features/auth/types'
import { trackUxEvent } from '../lib/telemetry'
import { NAVIGATION_SECTIONS } from './sidebar/navigation-items'

interface CommandPaletteProps {
  role: UserRole
  open: boolean
  onClose: () => void
}

interface PaletteAction {
  id: string
  group: 'search' | 'nav'
  label: string
  highlight?: string
  mono?: boolean
  section?: string
  to: string
  icon?: (typeof NAVIGATION_SECTIONS)[number]['items'][number]['icon']
}

export function CommandPalette({ role, open, onClose }: CommandPaletteProps) {
  const navigate = useNavigate()
  const [query, setQuery] = useState('')
  const [activeIndex, setActiveIndex] = useState(0)

  const navItems = useMemo(() => {
    return NAVIGATION_SECTIONS.flatMap((section) =>
      section.items
        .filter((item) => item.roles.includes(role))
        .map((item) => ({ ...item, section: section.title })),
    )
  }, [role])

  const trimmed = query.trim()
  const needle = trimmed.toLowerCase()

  const actions = useMemo<PaletteAction[]>(() => {
    const list: PaletteAction[] = []
    if (trimmed) {
      list.push(
        {
          id: 'search-prod',
          group: 'search',
          label: 'Search Production ID:',
          highlight: trimmed,
          mono: true,
          to: `/orders?production=${encodeURIComponent(trimmed)}`,
        },
        {
          id: 'search-item',
          group: 'search',
          label: 'Search Item Name:',
          highlight: trimmed,
          to: `/orders?itemName=${encodeURIComponent(trimmed)}`,
        },
        {
          id: 'search-wc',
          group: 'search',
          label: 'Filter Work Center:',
          highlight: trimmed,
          mono: true,
          to: `/orders?workCenter=${encodeURIComponent(trimmed)}`,
        },
      )
    }
    const matchingRoutes = navItems.filter(
      (item) =>
        !needle ||
        item.label.toLowerCase().includes(needle) ||
        item.section.toLowerCase().includes(needle),
    )
    for (const item of matchingRoutes) {
      list.push({
        id: `nav-${item.to}`,
        group: 'nav',
        label: item.label,
        section: item.section,
        to: item.to,
        icon: item.icon,
      })
    }
    return list
  }, [navItems, needle, trimmed])

  const clampedIndex =
    actions.length === 0 ? 0 : Math.min(activeIndex, actions.length - 1)

  const go = useCallback(
    (to: string) => {
      trackUxEvent('command_palette.select', { to })
      setQuery('')
      setActiveIndex(0)
      onClose()
      navigate(to)
    },
    [navigate, onClose],
  )

  useEffect(() => {
    if (!open) {
      return
    }
    trackUxEvent('command_palette.open')
    function onKey(event: KeyboardEvent) {
      if (event.key === 'Escape') {
        event.preventDefault()
        setQuery('')
        setActiveIndex(0)
        onClose()
        return
      }
      if (actions.length === 0) return
      if (event.key === 'ArrowDown') {
        event.preventDefault()
        setActiveIndex((prev) => (prev + 1) % actions.length)
      } else if (event.key === 'ArrowUp') {
        event.preventDefault()
        setActiveIndex((prev) => (prev - 1 + actions.length) % actions.length)
      } else if (event.key === 'Enter') {
        event.preventDefault()
        const selected = actions[clampedIndex]
        if (selected) {
          go(selected.to)
        }
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [open, onClose, actions, clampedIndex, go])

  if (!open) {
    return null
  }

  const searchActions = actions.filter((a) => a.group === 'search')
  const navActions = actions.filter((a) => a.group === 'nav')

  return createPortal(
    <div
      className="fixed inset-0 z-[70] flex items-start justify-center px-4 pt-[12vh]"
      role="dialog"
      aria-modal="true"
      aria-label="Command palette"
    >
      <div
        className="animate-modal-backdrop fixed inset-0 bg-slate-950/55 backdrop-blur-[2px]"
        onClick={() => {
          setQuery('')
          setActiveIndex(0)
          onClose()
        }}
        aria-hidden="true"
      />
      <div className="animate-modal-panel relative z-10 w-full max-w-lg overflow-hidden rounded-xl border border-slate-200 bg-white shadow-2xl">
        <div className="flex items-center gap-2.5 border-b border-slate-100 px-4 py-3">
          <Search className="h-4 w-4 shrink-0 text-slate-400" />
          <input
            type="text"
            autoFocus
            value={query}
            onChange={(e) => {
              setQuery(e.target.value)
              setActiveIndex(0)
            }}
            placeholder="Jump to page, or search Production ID / Item Name..."
            className="w-full bg-transparent text-sm text-slate-900 placeholder:text-slate-400 focus:outline-none"
          />
          <kbd className="rounded border border-slate-200 bg-slate-50 px-1.5 py-0.5 text-[10px] font-medium text-slate-500">
            Esc
          </kbd>
        </div>

        <div className="max-h-80 overflow-y-auto p-2">
          {searchActions.length > 0 && (
            <div className="mb-2 space-y-1 border-b border-slate-100 pb-2">
              <p className="px-2.5 py-1 text-[11px] font-medium text-slate-400">
                Quick Search in Production Orders
              </p>
              {searchActions.map((action, idx) => {
                const isSelected = idx === clampedIndex
                return (
                  <button
                    key={action.id}
                    type="button"
                    onMouseEnter={() => setActiveIndex(idx)}
                    onClick={() => go(action.to)}
                    className={`flex w-full items-center justify-between rounded-lg px-2.5 py-2 text-left text-xs transition ${
                      isSelected
                        ? 'bg-blue-50 text-blue-900'
                        : 'text-slate-800 hover:bg-blue-50 hover:text-blue-900'
                    }`}
                  >
                    <span>
                      {action.label}{' '}
                      <span
                        className={
                          action.mono
                            ? 'font-mono font-semibold'
                            : 'font-semibold'
                        }
                      >
                        {action.highlight}
                      </span>
                    </span>
                    <ArrowRight className="h-3.5 w-3.5 text-slate-400" />
                  </button>
                )
              })}
            </div>
          )}

          <p className="px-2.5 py-1 text-[11px] font-medium text-slate-400">
            Navigation
          </p>
          {navActions.length === 0 ? (
            <p className="px-3 py-4 text-center text-xs text-slate-500">
              No matching pages.
            </p>
          ) : (
            <ul className="space-y-0.5">
              {navActions.map((action, navIdx) => {
                const flatIdx = searchActions.length + navIdx
                const isSelected = flatIdx === clampedIndex
                const Icon = action.icon
                return (
                  <li key={action.id}>
                    <button
                      type="button"
                      onMouseEnter={() => setActiveIndex(flatIdx)}
                      onClick={() => go(action.to)}
                      className={`flex w-full items-center justify-between rounded-lg px-2.5 py-2 text-left text-xs transition ${
                        isSelected
                          ? 'bg-blue-50 text-blue-900'
                          : 'text-slate-700 hover:bg-slate-100 hover:text-slate-900'
                      }`}
                    >
                      <span className="flex items-center gap-2.5">
                        {Icon && <Icon className="h-4 w-4 text-slate-400" />}
                        <span className="font-medium">{action.label}</span>
                      </span>
                      <span className="text-[11px] text-slate-400">
                        {action.section}
                      </span>
                    </button>
                  </li>
                )
              })}
            </ul>
          )}
        </div>

        <div className="flex items-center justify-between border-t border-slate-100 bg-slate-50/70 px-3.5 py-2 text-[11px] text-slate-400">
          <span>Use ↑ ↓ to navigate, Enter to open</span>
          <span>Ctrl+K / Cmd+K</span>
        </div>
      </div>
    </div>,
    document.body,
  )
}
