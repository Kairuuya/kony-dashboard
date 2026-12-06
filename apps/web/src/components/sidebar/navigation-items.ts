import type { LucideIcon } from 'lucide-react'
import {
  BarChart3,
  Calculator,
  ClipboardList,
  Factory,
  FileSpreadsheet,
  History,
  Layers,
  LayoutDashboard,
  Package,
  PackageCheck,
  ScrollText,
  Sliders,
  Timer,
  Upload,
  UserCheck,
  Users,
} from 'lucide-react'
import type { UserRole } from '../../features/auth/types'

export interface NavigationItem {
  label: string
  to: string
  icon: LucideIcon
  roles: readonly UserRole[]
  children?: readonly NavigationItem[]
}

export interface NavigationSection {
  title: string
  items: readonly NavigationItem[]
}

const ALL_ROLES: readonly UserRole[] = ['admin', 'production_manager', 'viewer']
const IMPORT_ROLES: readonly UserRole[] = ['admin', 'production_manager']
const ADMIN_ONLY: readonly UserRole[] = ['admin']

export const NAVIGATION_SECTIONS: readonly NavigationSection[] = [
  {
    title: 'Operations',
    items: [
      { label: 'Dashboard', to: '/', icon: LayoutDashboard, roles: ALL_ROLES },
      {
        label: 'Production Orders',
        to: '/orders',
        icon: ClipboardList,
        roles: ALL_ROLES,
      },
      {
        label: 'Production Analytics',
        to: '/analytics',
        icon: BarChart3,
        roles: ALL_ROLES,
      },
      {
        label: 'Work Centers',
        to: '/work-centers',
        icon: Factory,
        roles: ALL_ROLES,
      },
      {
        label: 'Products & Items',
        to: '/items',
        icon: Package,
        roles: ALL_ROLES,
      },
      {
        label: 'Batch Tracking',
        to: '/batches',
        icon: Layers,
        roles: ALL_ROLES,
      },
      {
        label: 'Repacking',
        to: '/repacking',
        icon: PackageCheck,
        roles: ALL_ROLES,
        children: [
          {
            label: 'Dashboard',
            to: '/repacking',
            icon: LayoutDashboard,
            roles: ALL_ROLES,
          },
          {
            label: 'Repacking Orders',
            to: '/repacking/orders',
            icon: ClipboardList,
            roles: ALL_ROLES,
          },
          {
            label: 'Aktivitas Packing',
            to: '/repacking/activities',
            icon: Timer,
            roles: IMPORT_ROLES,
          },
          {
            label: 'Employee',
            to: '/repacking/employees',
            icon: UserCheck,
            roles: IMPORT_ROLES,
          },
          {
            label: 'Work Center',
            to: '/repacking/work-centers',
            icon: Factory,
            roles: IMPORT_ROLES,
          },
          {
            label: 'Cycle Time',
            to: '/repacking/cycle-times',
            icon: Timer,
            roles: IMPORT_ROLES,
          },
          {
            label: 'Import File',
            to: '/repacking/import',
            icon: Upload,
            roles: IMPORT_ROLES,
          },
        ],
      },
    ],
  },
  {
    title: 'Reports & Data',
    items: [
      {
        label: 'Reports',
        to: '/reports',
        icon: FileSpreadsheet,
        roles: ALL_ROLES,
      },
      {
        label: 'Import History',
        to: '/imports',
        icon: History,
        roles: IMPORT_ROLES,
      },
      {
        label: 'Import New File',
        to: '/imports/new',
        icon: Upload,
        roles: IMPORT_ROLES,
      },
      {
        label: 'Edit Rumus',
        to: '/formulas',
        icon: Calculator,
        roles: IMPORT_ROLES,
      },
    ],
  },
  {
    title: 'Administration',
    items: [
      { label: 'Users', to: '/admin/users', icon: Users, roles: ADMIN_ONLY },
      {
        label: 'Audit Logs',
        to: '/admin/audit-logs',
        icon: ScrollText,
        roles: ADMIN_ONLY,
      },
      {
        label: 'Settings',
        to: '/admin/settings',
        icon: Sliders,
        roles: ADMIN_ONLY,
      },
    ],
  },
]
