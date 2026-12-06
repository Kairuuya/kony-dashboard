import { useState } from 'react'

export function useTableSelection<T extends string | number>(scope: string) {
  const [state, setState] = useState<{ scope: string; ids: Set<T> }>(() => ({
    scope,
    ids: new Set<T>(),
  }))

  if (state.scope !== scope) setState({ scope, ids: new Set<T>() })
  const selected = state.scope === scope ? state.ids : new Set<T>()

  function toggle(id: T, checked: boolean) {
    setState((current) => {
      const next = new Set(current.scope === scope ? current.ids : [])
      if (checked) next.add(id)
      else next.delete(id)
      return { scope, ids: next }
    })
  }

  function toggleAll(ids: readonly T[], checked: boolean) {
    setState((current) => {
      const next = new Set(current.scope === scope ? current.ids : [])
      for (const id of ids) {
        if (checked) next.add(id)
        else next.delete(id)
      }
      return { scope, ids: next }
    })
  }

  function replace(ids: Iterable<T>) {
    setState({ scope, ids: new Set(ids) })
  }

  function invert(ids: readonly T[]) {
    setState((current) => {
      const next = new Set(current.scope === scope ? current.ids : [])
      for (const id of ids) {
        if (next.has(id)) next.delete(id)
        else next.add(id)
      }
      return { scope, ids: next }
    })
  }

  function clear() {
    setState({ scope, ids: new Set<T>() })
  }

  return {
    selected,
    toggle,
    toggleAll,
    replace,
    invert,
    clear,
    allSelected: (ids: readonly T[]) =>
      ids.length > 0 && ids.every((id) => selected.has(id)),
  }
}
