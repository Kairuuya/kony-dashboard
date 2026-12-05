import { ChevronDown, X } from 'lucide-react'
import { useState } from 'react'
import { NavLink, useLocation } from 'react-router-dom'
import type { UserRole } from '../../features/auth/types'
import { NAVIGATION_SECTIONS } from './navigation-items'

interface AppSidebarProps {
  role: UserRole
  mobileOpen: boolean
  onCloseMobile: () => void
}

function BrandEmblem() {
  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 28 28"
      className="h-7 w-7 shrink-0"
      fill="none"
    >
      <rect width="28" height="28" rx="7" fill="#2563EB" />
      <path
        d="M8 8.5v11M8 14l6.5-5.5M11.5 11.2 19.5 19.5"
        stroke="#FFFFFF"
        strokeWidth="2.2"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <circle cx="19.5" cy="9.5" r="2" fill="#93C5FD" />
    </svg>
  )
}

export function AppSidebar({
  role,
  mobileOpen,
  onCloseMobile,
}: AppSidebarProps) {
  const location = useLocation()
  const [expandedGroups, setExpandedGroups] = useState<Record<string, boolean>>(
    {},
  )

  function toggleGroup(key: string) {
    setExpandedGroups((prev) => ({ ...prev, [key]: !prev[key] }))
  }

  const navContent = (
    <div className="flex h-full flex-col border-r border-slate-800/80 bg-[#0F172A] text-slate-200">
      <div className="flex h-15 items-center justify-between border-b border-slate-800/90 px-4">
        <div className="flex items-center gap-2.5">
          <BrandEmblem />
          <div className="leading-tight">
            <span className="block text-sm font-semibold tracking-tight text-white">
              Kony Monitor
            </span>
            <span className="block text-[11px] font-medium text-slate-400">
              AX Snapshot
            </span>
          </div>
        </div>
        <button
          type="button"
          onClick={onCloseMobile}
          aria-label="Close navigation menu"
          className="rounded-md p-1.5 text-slate-400 transition hover:bg-slate-800 hover:text-white lg:hidden"
        >
          <X className="h-4 w-4" />
        </button>
      </div>

      <nav
        aria-label="Main navigation"
        className="flex-1 space-y-6 overflow-y-auto px-3 py-5"
      >
        {NAVIGATION_SECTIONS.map((section) => {
          const visibleItems = section.items.filter((item) =>
            item.roles.includes(role),
          )
          if (visibleItems.length === 0) {
            return null
          }
          return (
            <div key={section.title}>
              <p className="px-2.5 text-[11px] font-semibold tracking-wide text-slate-400">
                {section.title}
              </p>
              <ul className="mt-2 space-y-1">
                {visibleItems.map((item) => {
                  const Icon = item.icon
                  const visibleChildren =
                    item.children?.filter((child) =>
                      child.roles.includes(role),
                    ) ?? []

                  if (visibleChildren.length > 0) {
                    const isRouteInside = location.pathname.startsWith(item.to)
                    const isOpen = expandedGroups[item.to] ?? isRouteInside
                    return (
                      <li key={item.to}>
                        <button
                          type="button"
                          aria-expanded={isOpen}
                          onClick={() => toggleGroup(item.to)}
                          className={[
                            'group flex w-full cursor-pointer items-center justify-between gap-2.5 rounded-lg px-2.5 py-2 text-[13px] transition-colors duration-150',
                            isRouteInside
                              ? 'bg-blue-600/15 font-medium text-white'
                              : 'text-slate-300 hover:bg-slate-800/70 hover:text-white',
                          ].join(' ')}
                        >
                          <span className="flex items-center gap-2.5 truncate">
                            <Icon
                              className={[
                                'h-4 w-4 shrink-0 transition-colors',
                                isRouteInside
                                  ? 'text-blue-400'
                                  : 'text-slate-400 group-hover:text-slate-200',
                              ].join(' ')}
                              strokeWidth={1.8}
                            />
                            <span className="truncate">{item.label}</span>
                          </span>
                          <ChevronDown
                            className={`h-3.5 w-3.5 shrink-0 text-slate-400 transition-transform ${
                              isOpen ? 'rotate-180' : ''
                            }`}
                          />
                        </button>
                        {isOpen && (
                          <ul className="mt-1 space-y-0.5 border-l border-slate-800 pl-3 ml-4">
                            {visibleChildren.map((child) => {
                              const ChildIcon = child.icon
                              return (
                                <li key={child.to}>
                                  <NavLink
                                    to={child.to}
                                    end={child.to === item.to}
                                    onClick={onCloseMobile}
                                    className={({ isActive }) =>
                                      [
                                        'group flex items-center gap-2 rounded-md px-2.5 py-1.5 text-[12px] transition-colors',
                                        isActive
                                          ? 'bg-blue-600/20 font-medium text-white ring-1 ring-inset ring-blue-500/40'
                                          : 'text-slate-400 hover:bg-slate-800/70 hover:text-white',
                                      ].join(' ')
                                    }
                                  >
                                    <ChildIcon
                                      className="h-3.5 w-3.5 shrink-0"
                                      strokeWidth={1.8}
                                    />
                                    <span className="truncate">
                                      {child.label}
                                    </span>
                                  </NavLink>
                                </li>
                              )
                            })}
                          </ul>
                        )}
                      </li>
                    )
                  }

                  return (
                    <li key={item.to}>
                      <NavLink
                        to={item.to}
                        end={item.to === '/'}
                        onClick={onCloseMobile}
                        className={({ isActive }) =>
                          [
                            'group flex items-center gap-2.5 rounded-lg px-2.5 py-2 text-[13px] transition-colors duration-150',
                            isActive
                              ? 'bg-blue-600/20 font-medium text-white ring-1 ring-inset ring-blue-500/40'
                              : 'text-slate-300 hover:bg-slate-800/70 hover:text-white',
                          ].join(' ')
                        }
                      >
                        {({ isActive }) => (
                          <>
                            <Icon
                              className={[
                                'h-4 w-4 shrink-0 transition-colors',
                                isActive
                                  ? 'text-blue-400'
                                  : 'text-slate-400 group-hover:text-slate-200',
                              ].join(' ')}
                              strokeWidth={1.8}
                            />
                            <span className="truncate">{item.label}</span>
                          </>
                        )}
                      </NavLink>
                    </li>
                  )
                })}
              </ul>
            </div>
          )
        })}
      </nav>

      <div className="border-t border-slate-800/90 px-4 py-3 text-[11px] text-slate-400">
        <div className="flex items-center gap-2">
          <span className="h-2 w-2 rounded-full bg-emerald-400" />
          <span>Snapshot Synced Engine</span>
        </div>
      </div>
    </div>
  )

  return (
    <>
      <aside className="hidden w-64 shrink-0 lg:sticky lg:top-0 lg:block lg:h-screen">
        {navContent}
      </aside>
      {mobileOpen && (
        <div className="fixed inset-0 z-40 flex lg:hidden">
          <div
            className="animate-modal-backdrop fixed inset-0 bg-slate-950/50 backdrop-blur-[2px]"
            onClick={onCloseMobile}
            aria-hidden="true"
          />
          <aside className="animate-sidebar-slide relative z-50 w-68 max-w-[82vw] shadow-2xl">
            {navContent}
          </aside>
        </div>
      )}
    </>
  )
}
