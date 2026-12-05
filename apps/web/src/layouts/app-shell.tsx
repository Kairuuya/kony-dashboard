import { useIsFetching } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Outlet, useLocation } from 'react-router-dom'
import { CommandPalette } from '../components/command-palette'
import { AppHeader } from '../components/header/app-header'
import { AppSidebar } from '../components/sidebar/app-sidebar'
import { useCurrentUser } from '../features/auth/use-current-user'

export function AppShell() {
  const { user } = useCurrentUser()
  const { pathname } = useLocation()
  const isFetching = useIsFetching()
  const [mobileOpen, setMobileOpen] = useState(false)
  const [paletteOpen, setPaletteOpen] = useState(false)

  useEffect(() => {
    function handleShortcut(event: KeyboardEvent) {
      if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
        event.preventDefault()
        setPaletteOpen((v) => !v)
      }
    }
    window.addEventListener('keydown', handleShortcut)
    return () => window.removeEventListener('keydown', handleShortcut)
  }, [])

  if (!user) {
    return null
  }

  return (
    <div className="flex min-h-screen overflow-x-clip bg-[#F6F7F9] text-slate-900">
      {isFetching > 0 && (
        <div
          aria-hidden="true"
          className="pointer-events-none fixed left-0 right-0 top-0 z-[80] h-0.5 overflow-hidden bg-blue-100"
        >
          <div className="animate-top-progress h-full w-1/3 rounded-full bg-blue-600" />
        </div>
      )}
      <AppSidebar
        role={user.role}
        mobileOpen={mobileOpen}
        onCloseMobile={() => setMobileOpen(false)}
      />
      <div className="flex min-w-0 flex-1 flex-col">
        <AppHeader
          user={user}
          onOpenMobileMenu={() => setMobileOpen(true)}
          onOpenCommandPalette={() => setPaletteOpen(true)}
        />
        <main className="mx-auto w-full min-w-0 max-w-[1440px] flex-1 p-4 sm:p-6 lg:p-7">
          <div key={pathname} className="animate-page-enter">
            <Outlet />
          </div>
        </main>
      </div>
      <CommandPalette
        role={user.role}
        open={paletteOpen}
        onClose={() => setPaletteOpen(false)}
      />
    </div>
  )
}
