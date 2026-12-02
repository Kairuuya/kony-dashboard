export type UxEventName =
  | 'auth.login_success'
  | 'command_palette.open'
  | 'command_palette.select'
  | 'filter.applied'
  | 'filter.cleared'
  | 'orders.preview_opened'
  | 'import.upload_started'
  | 'import.upload_completed'
  | 'import.apply_clicked'
  | 'import.apply_completed'
  | 'ux.client_error'
  | 'ux.web_vital'

export interface UxEventRecord {
  name: UxEventName
  timestamp: string
  durationMs?: number
  meta?: Record<string, string | number | boolean>
}

const STORAGE_KEY = 'kony_ux_telemetry_v1'
const MAX_EVENTS = 100

declare global {
  interface Window {
    __konyUxMetrics?: {
      events: () => UxEventRecord[]
      clear: () => void
    }
  }
}

function readStoredEvents(): UxEventRecord[] {
  try {
    const raw = window.sessionStorage.getItem(STORAGE_KEY)
    if (!raw) return []
    const parsed: unknown = JSON.parse(raw)
    return Array.isArray(parsed) ? (parsed as UxEventRecord[]) : []
  } catch {
    return []
  }
}

function writeStoredEvents(events: UxEventRecord[]) {
  try {
    window.sessionStorage.setItem(
      STORAGE_KEY,
      JSON.stringify(events.slice(-MAX_EVENTS)),
    )
  } catch {
    // Ignore storage quota errors in restricted/private contexts.
  }
}

export function trackUxEvent(
  name: UxEventName,
  meta?: Record<string, string | number | boolean>,
  durationMs?: number,
) {
  if (typeof window === 'undefined') return
  const next: UxEventRecord = {
    name,
    timestamp: new Date().toISOString(),
    ...(durationMs !== undefined ? { durationMs } : {}),
    ...(meta ? { meta } : {}),
  }
  const updated = [...readStoredEvents(), next]
  writeStoredEvents(updated)
}

export function initUxTelemetry() {
  if (typeof window === 'undefined') return
  window.__konyUxMetrics = {
    events: readStoredEvents,
    clear: () => {
      try {
        window.sessionStorage.removeItem(STORAGE_KEY)
      } catch {
        // ignore
      }
    },
  }

  if (typeof PerformanceObserver !== 'undefined') {
    try {
      const lcpObserver = new PerformanceObserver((list) => {
        const entries = list.getEntries()
        const last = entries[entries.length - 1]
        if (last) {
          trackUxEvent(
            'ux.web_vital',
            { metric: 'LCP' },
            Math.round(last.startTime),
          )
        }
      })
      lcpObserver.observe({ type: 'largest-contentful-paint', buffered: true })
    } catch {
      // Unsupported browser metric entry type.
    }
  }
}
