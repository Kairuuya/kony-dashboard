import { useCurrentUser } from '../features/auth/use-current-user'
import { lazy, type ReactNode, Suspense, useEffect } from 'react'
import {
  createBrowserRouter,
  Navigate,
  RouterProvider,
  useRouteError,
} from 'react-router-dom'
import { PageSkeleton } from '../components/ui/query-states'
import { ProtectedRoute } from '../features/auth/protected-route'
import { AppShell } from '../layouts/app-shell'

const AuditLogsPage = lazy(() =>
  import('../features/admin/audit-logs-page').then((m) => ({
    default: m.AuditLogsPage,
  })),
)
const SettingsPage = lazy(() =>
  import('../features/admin/settings-page').then((m) => ({
    default: m.SettingsPage,
  })),
)
const UsersPage = lazy(() =>
  import('../features/admin/users-page').then((m) => ({
    default: m.UsersPage,
  })),
)
const LoginPage = lazy(() =>
  import('../features/auth/login-page').then((m) => ({
    default: m.LoginPage,
  })),
)
const SetupPage = lazy(() =>
  import('../features/auth/setup-page').then((m) => ({
    default: m.SetupPage,
  })),
)
const AccountPage = lazy(() =>
  import('../features/auth/account-page').then((m) => ({
    default: m.AccountPage,
  })),
)
const BatchesPage = lazy(() =>
  import('../features/batches/batches-page').then((m) => ({
    default: m.BatchesPage,
  })),
)
const AnalyticsPage = lazy(() =>
  import('../features/dashboard/analytics-page').then((m) => ({
    default: m.AnalyticsPage,
  })),
)
const DashboardPage = lazy(() =>
  import('../features/dashboard/dashboard-page').then((m) => ({
    default: m.DashboardPage,
  })),
)
const FormulasPage = lazy(() =>
  import('../features/formulas/formulas-page').then((m) => ({
    default: m.FormulasPage,
  })),
)
const ImportHistoryPage = lazy(() =>
  import('../features/imports/import-history-page').then((m) => ({
    default: m.ImportHistoryPage,
  })),
)
const ImportPage = lazy(() =>
  import('../features/imports/import-page').then((m) => ({
    default: m.ImportPage,
  })),
)
const ImportPreviewPage = lazy(() =>
  import('../features/imports/import-preview-page').then((m) => ({
    default: m.ImportPreviewPage,
  })),
)
const ItemsPage = lazy(() =>
  import('../features/items/items-page').then((m) => ({
    default: m.ItemsPage,
  })),
)
const OrderDetailPage = lazy(() =>
  import('../features/production-orders/order-detail-page').then((m) => ({
    default: m.OrderDetailPage,
  })),
)
const OrdersPage = lazy(() =>
  import('../features/production-orders/orders-page').then((m) => ({
    default: m.OrdersPage,
  })),
)
const ReportsPage = lazy(() =>
  import('../features/reports/reports-page').then((m) => ({
    default: m.ReportsPage,
  })),
)
const WorkCentersPage = lazy(() =>
  import('../features/work-centers/work-centers-page').then((m) => ({
    default: m.WorkCentersPage,
  })),
)
const RepackingDashboardPage = lazy(() =>
  import('../features/repacking/repacking-dashboard-page').then((m) => ({
    default: m.RepackingDashboardPage,
  })),
)
function RepackingOrdersRoute() {
  const { user } = useCurrentUser()
  return withSuspense(
    <RepackingOrdersPage
      canManage={user?.role === 'admin' || user?.role === 'production_manager'}
    />,
  )
}

const RepackingOrdersPage = lazy(() =>
  import('../features/repacking/repacking-orders-page').then((m) => ({
    default: m.RepackingOrdersPage,
  })),
)
const RepackingActivitiesPage = lazy(() =>
  import('../features/repacking/repacking-activities-page').then((m) => ({
    default: m.RepackingActivitiesPage,
  })),
)
const RepackingMastersPage = lazy(() =>
  import('../features/repacking/repacking-masters-page').then((m) => ({
    default: m.RepackingMastersPage,
  })),
)
const RepackingImportPage = lazy(() =>
  import('../features/repacking/repacking-import-page').then((m) => ({
    default: m.RepackingImportPage,
  })),
)

function withSuspense(node: ReactNode) {
  return <Suspense fallback={<PageSkeleton />}>{node}</Suspense>
}

function RepackingOrdersError() {
  const error = useRouteError()
  useEffect(() => {
    console.error('Repacking Orders render failed', error)
  }, [error])

  return (
    <section
      role="alert"
      className="rounded-lg border border-slate-200 bg-white p-5"
    >
      <h1 className="font-semibold text-slate-900">
        Repacking Orders gagal ditampilkan
      </h1>
      <p className="mt-1 text-sm text-slate-600">
        Muat ulang halaman untuk mencoba lagi.
      </p>
      <button
        type="button"
        onClick={() => window.location.reload()}
        className="mt-4 rounded-md bg-slate-900 px-3 py-2 text-sm text-white"
      >
        Muat ulang
      </button>
    </section>
  )
}

const routes = [
  {
    path: '/login',
    element: withSuspense(<LoginPage />),
  },
  {
    path: '/setup',
    element: withSuspense(<SetupPage />),
  },
  {
    path: '/',
    element: (
      <ProtectedRoute>
        <AppShell />
      </ProtectedRoute>
    ),
    children: [
      { index: true, element: withSuspense(<DashboardPage />) },
      { path: 'orders', element: withSuspense(<OrdersPage />) },
      {
        path: 'orders/:productionCode',
        element: withSuspense(<OrderDetailPage />),
      },
      { path: 'analytics', element: withSuspense(<AnalyticsPage />) },
      { path: 'work-centers', element: withSuspense(<WorkCentersPage />) },
      { path: 'items', element: withSuspense(<ItemsPage />) },
      { path: 'batches', element: withSuspense(<BatchesPage />) },
      { path: 'reports', element: withSuspense(<ReportsPage />) },
      { path: 'repacking', element: withSuspense(<RepackingDashboardPage />) },
      {
        path: 'repacking/orders',
        element: <RepackingOrdersRoute />,
        errorElement: <RepackingOrdersError />,
      },
      {
        path: 'repacking/activities',
        element: (
          <ProtectedRoute allowedRoles={['admin', 'production_manager']}>
            {withSuspense(<RepackingActivitiesPage />)}
          </ProtectedRoute>
        ),
      },
      {
        path: 'repacking/employees',
        element: (
          <ProtectedRoute allowedRoles={['admin', 'production_manager']}>
            {withSuspense(<RepackingMastersPage mode="employees" />)}
          </ProtectedRoute>
        ),
      },
      {
        path: 'repacking/work-centers',
        element: (
          <ProtectedRoute allowedRoles={['admin', 'production_manager']}>
            {withSuspense(<RepackingMastersPage mode="work-centers" />)}
          </ProtectedRoute>
        ),
      },
      {
        path: 'repacking/cycle-times',
        element: (
          <ProtectedRoute allowedRoles={['admin', 'production_manager']}>
            {withSuspense(<RepackingMastersPage mode="cycle-times" />)}
          </ProtectedRoute>
        ),
      },
      {
        path: 'repacking/import',
        element: (
          <ProtectedRoute allowedRoles={['admin', 'production_manager']}>
            {withSuspense(<RepackingImportPage />)}
          </ProtectedRoute>
        ),
      },
      { path: 'account', element: withSuspense(<AccountPage />) },
      {
        path: 'imports',
        element: (
          <ProtectedRoute allowedRoles={['admin', 'production_manager']}>
            {withSuspense(<ImportHistoryPage />)}
          </ProtectedRoute>
        ),
      },
      {
        path: 'imports/new',
        element: (
          <ProtectedRoute allowedRoles={['admin', 'production_manager']}>
            {withSuspense(<ImportPage />)}
          </ProtectedRoute>
        ),
      },
      {
        path: 'formulas',
        element: (
          <ProtectedRoute allowedRoles={['admin', 'production_manager']}>
            {withSuspense(<FormulasPage />)}
          </ProtectedRoute>
        ),
      },
      {
        path: 'imports/:importId',
        element: (
          <ProtectedRoute allowedRoles={['admin', 'production_manager']}>
            {withSuspense(<ImportPreviewPage />)}
          </ProtectedRoute>
        ),
      },
      {
        path: 'admin/users',
        element: (
          <ProtectedRoute allowedRoles={['admin']}>
            {withSuspense(<UsersPage />)}
          </ProtectedRoute>
        ),
      },
      {
        path: 'admin/audit-logs',
        element: (
          <ProtectedRoute allowedRoles={['admin']}>
            {withSuspense(<AuditLogsPage />)}
          </ProtectedRoute>
        ),
      },
      {
        path: 'admin/settings',
        element: (
          <ProtectedRoute allowedRoles={['admin']}>
            {withSuspense(<SettingsPage />)}
          </ProtectedRoute>
        ),
      },
    ],
  },
  {
    path: '*',
    element: <Navigate to="/" replace />,
  },
]

export function AppRouter() {
  const router = createBrowserRouter(routes)
  return <RouterProvider router={router} />
}
