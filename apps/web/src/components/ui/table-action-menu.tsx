import {
  type KeyboardEvent,
  type MouseEvent,
  useEffect,
  useRef,
  useState,
} from 'react'
import { createPortal } from 'react-dom'

export interface TableAction {
  label: string
  run: () => void
  danger?: boolean
}

export function selectionMenuActions({
  canSelectAll,
  selectAll,
  selectPage,
  invertPage,
  clear,
  remove,
  reset,
}: {
  canSelectAll: boolean
  selectAll: () => void
  selectPage?: () => void
  invertPage?: () => void
  clear?: () => void
  remove?: () => void
  reset?: () => void
}): TableAction[] {
  const actions: TableAction[] = []
  if (canSelectAll)
    actions.push({ label: 'Pilih semua hasil filter', run: selectAll })
  if (selectPage) actions.push({ label: 'Pilih halaman ini', run: selectPage })
  if (invertPage)
    actions.push({ label: 'Balik pilihan halaman ini', run: invertPage })
  if (clear) actions.push({ label: 'Batal pilih', run: clear })
  if (reset)
    actions.push({ label: 'Reset aktual terpilih', run: reset, danger: true })
  if (remove)
    actions.push({ label: 'Hapus data terpilih', run: remove, danger: true })
  return actions
}

export function useTableActionMenu() {
  const [shown, setShown] = useState<{
    x: number
    y: number
    actions: TableAction[]
    trigger: HTMLElement
  } | null>(null)
  const menuRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!shown || !menuRef.current) return
    const menu = menuRef.current
    menu.style.left =
      Math.max(8, Math.min(shown.x, innerWidth - menu.offsetWidth - 8)) + 'px'
    menu.style.top =
      Math.max(8, Math.min(shown.y, innerHeight - menu.offsetHeight - 8)) + 'px'
    menu.querySelector('button')?.focus()

    const outside = (event: PointerEvent) => {
      if (event.target instanceof Node && !menu.contains(event.target))
        setShown(null)
    }
    const dismiss = () => setShown(null)
    window.addEventListener('pointerdown', outside)
    window.addEventListener('resize', dismiss)
    window.addEventListener('blur', dismiss)
    return () => {
      window.removeEventListener('pointerdown', outside)
      window.removeEventListener('resize', dismiss)
      window.removeEventListener('blur', dismiss)
    }
  }, [shown])

  function close(restoreFocus: boolean) {
    setShown(null)
    if (restoreFocus) shown?.trigger.focus()
  }

  function open(
    anchor: HTMLElement,
    actions: TableAction[],
    x?: number,
    y?: number,
  ) {
    if (!actions.length) return
    const bounds = anchor.getBoundingClientRect()
    const trigger = document.activeElement
    setShown({
      x: x ?? bounds.left,
      y: y ?? bounds.bottom,
      actions,
      trigger:
        trigger instanceof HTMLElement && anchor.contains(trigger)
          ? trigger
          : (anchor.querySelector('button') ?? anchor),
    })
  }

  function rowActions<T extends HTMLElement = HTMLTableRowElement>(
    actions: TableAction[],
  ) {
    return {
      onContextMenu(event: MouseEvent<T>) {
        if (!actions.length) return
        event.preventDefault()
        open(
          event.currentTarget,
          actions,
          event.clientX || undefined,
          event.clientY || undefined,
        )
      },
      onKeyDown(event: KeyboardEvent<T>) {
        if (
          event.key !== 'ContextMenu' &&
          !(event.shiftKey && event.key === 'F10')
        )
          return
        event.preventDefault()
        const anchor =
          event.target instanceof HTMLElement
            ? event.target
            : event.currentTarget
        open(anchor, actions)
      },
    }
  }

  const menu =
    shown &&
    createPortal(
      <div
        ref={menuRef}
        role="menu"
        aria-label="Aksi baris"
        className="fixed z-[60] w-44 max-w-[calc(100vw-1rem)] rounded-lg border border-slate-200 bg-white p-1 shadow-lg"
        onKeyDown={(event) => {
          if (event.key === 'Escape' || event.key === 'Tab') {
            if (event.key === 'Escape') event.preventDefault()
            close(true)
            return
          }
          const buttons = Array.from(
            menuRef.current?.querySelectorAll('button') ?? [],
          )
          const index = buttons.findIndex(
            (button) => button === document.activeElement,
          )
          const next = {
            ArrowDown: (index + 1) % buttons.length,
            ArrowUp: (index + buttons.length - 1) % buttons.length,
            Home: 0,
            End: buttons.length - 1,
          }[event.key]
          if (next !== undefined) {
            event.preventDefault()
            buttons[next]?.focus()
          }
        }}
      >
        {shown.actions.map((action) => (
          <button
            key={action.label}
            type="button"
            role="menuitem"
            tabIndex={-1}
            className={
              'block w-full rounded px-2.5 py-1.5 text-left text-xs outline-none hover:bg-slate-100 focus:bg-slate-100 ' +
              (action.danger ? 'text-red-700' : 'text-slate-900')
            }
            onClick={() => {
              close(true)
              action.run()
            }}
          >
            {action.label}
          </button>
        ))}
      </div>,
      document.body,
    )

  return { rowActions, open, menu }
}
