import { AlertCircle, CheckCircle2, Info, X } from 'lucide-react'
import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useMemo,
  useState,
} from 'react'

export type ToastTone = 'success' | 'error' | 'info'

interface ToastItem {
  id: string
  tone: ToastTone
  title: string
  description?: string
}

interface ToastContextValue {
  pushToast: (toast: Omit<ToastItem, 'id'>) => void
  success: (title: string, description?: string) => void
  error: (title: string, description?: string) => void
  info: (title: string, description?: string) => void
}

const ToastContext = createContext<ToastContextValue | null>(null)

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toasts, setToasts] = useState<ToastItem[]>([])

  const dismiss = useCallback((id: string) => {
    setToasts((prev) => prev.filter((item) => item.id !== id))
  }, [])

  const pushToast = useCallback(
    (toast: Omit<ToastItem, 'id'>) => {
      const id = `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
      setToasts((prev) => [...prev.slice(-3), { ...toast, id }])
      window.setTimeout(() => {
        dismiss(id)
      }, 4200)
    },
    [dismiss],
  )

  const value = useMemo<ToastContextValue>(
    () => ({
      pushToast,
      success: (title, description) =>
        pushToast({ tone: 'success', title, description }),
      error: (title, description) =>
        pushToast({ tone: 'error', title, description }),
      info: (title, description) =>
        pushToast({ tone: 'info', title, description }),
    }),
    [pushToast],
  )

  return (
    <ToastContext.Provider value={value}>
      {children}
      <section
        aria-live="polite"
        aria-label="Notifications"
        className="pointer-events-none fixed bottom-4 right-4 z-[60] flex w-full max-w-sm flex-col gap-2 px-4 sm:px-0"
      >
        {toasts.map((item) => (
          <div
            key={item.id}
            role={item.tone === 'error' ? 'alert' : 'status'}
            className={`pointer-events-auto animate-toast-in flex items-start gap-2.5 rounded-xl border px-3.5 py-3 shadow-lg ${
              item.tone === 'success'
                ? 'border-emerald-200 bg-emerald-50 text-emerald-950'
                : item.tone === 'error'
                  ? 'border-red-200 bg-red-50 text-red-950'
                  : 'border-slate-200 bg-white text-slate-900'
            }`}
          >
            {item.tone === 'success' ? (
              <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-emerald-600" />
            ) : item.tone === 'error' ? (
              <AlertCircle className="mt-0.5 h-4 w-4 shrink-0 text-red-600" />
            ) : (
              <Info className="mt-0.5 h-4 w-4 shrink-0 text-blue-600" />
            )}
            <div className="min-w-0 flex-1">
              <p className="text-xs font-semibold">{item.title}</p>
              {item.description && (
                <p className="mt-0.5 text-[11px] opacity-85">
                  {item.description}
                </p>
              )}
            </div>
            <button
              type="button"
              onClick={() => dismiss(item.id)}
              aria-label="Dismiss notification"
              className="rounded p-0.5 opacity-60 transition hover:opacity-100"
            >
              <X className="h-3.5 w-3.5" />
            </button>
          </div>
        ))}
      </section>
    </ToastContext.Provider>
  )
}

const NOOP_TOAST: ToastContextValue = {
  pushToast: () => {},
  success: () => {},
  error: () => {},
  info: () => {},
}

export function useToast(): ToastContextValue {
  return useContext(ToastContext) ?? NOOP_TOAST
}
