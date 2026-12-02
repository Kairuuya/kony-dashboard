import { AppProviders } from './providers'
import { AppRouter } from './router'

export function App() {
  return (
    <div data-testid="app-root">
      <AppProviders>
        <AppRouter />
      </AppProviders>
    </div>
  )
}
