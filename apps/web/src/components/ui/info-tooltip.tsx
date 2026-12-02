import { useEffect, useRef, useState } from 'react'
import { Info } from 'lucide-react'

interface InfoTooltipProps {
  text: string
  label?: string
}

export function InfoTooltip({
  text,
  label = 'More information',
}: InfoTooltipProps) {
  const [open, setOpen] = useState(false)
  const containerRef = useRef<HTMLSpanElement>(null)

  useEffect(() => {
    if (!open) {
      return
    }
    function handleOutside(event: MouseEvent | KeyboardEvent) {
      if (event instanceof KeyboardEvent) {
        if (event.key === 'Escape') {
          setOpen(false)
        }
        return
      }
      if (
        containerRef.current &&
        !containerRef.current.contains(event.target as Node)
      ) {
        setOpen(false)
      }
    }
    window.addEventListener('mousedown', handleOutside)
    window.addEventListener('keydown', handleOutside)
    return () => {
      window.removeEventListener('mousedown', handleOutside)
      window.removeEventListener('keydown', handleOutside)
    }
  }, [open])

  return (
    <span
      ref={containerRef}
      className="group relative inline-flex items-center align-middle"
    >
      <span
        tabIndex={0}
        aria-label={label}
        aria-expanded={open}
        onClick={(e) => {
          e.stopPropagation()
          setOpen((v) => !v)
        }}
        onKeyDown={(e) => {
          if (e.key === 'Enter' || e.key === ' ') {
            e.preventDefault()
            e.stopPropagation()
            setOpen((v) => !v)
          }
        }}
        className="inline-flex h-4 w-4 cursor-help items-center justify-center rounded-full text-slate-400 transition hover:bg-slate-100 hover:text-slate-700 focus-visible:text-blue-600"
      >
        <Info className="h-3.5 w-3.5" />
      </span>
      <span
        role="tooltip"
        className={[
          'pointer-events-none absolute bottom-full left-1/2 z-50 mb-2 w-60 max-w-[75vw] -translate-x-1/2 rounded-lg border border-slate-800 bg-[#0F172A] px-3 py-2 text-left text-[11px] font-normal leading-relaxed text-slate-100 shadow-lg transition-all duration-150',
          open
            ? 'visible translate-y-0 opacity-100'
            : 'invisible translate-y-1 opacity-0 group-hover:visible group-hover:translate-y-0 group-hover:opacity-100 group-focus-within:visible group-focus-within:translate-y-0 group-focus-within:opacity-100',
        ].join(' ')}
      >
        {text}
      </span>
    </span>
  )
}
