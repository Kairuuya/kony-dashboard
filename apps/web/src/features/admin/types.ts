import type { UserRole } from '../auth/types'

export interface AdminUser {
  id: string
  email: string
  username: string | null
  displayName: string
  role: UserRole
  isActive: boolean
  hasPassword: boolean
  hasGoogleLinked: boolean
  createdAt: string
  updatedAt: string
}

export interface AdminUserPage {
  items: AdminUser[]
  page: number
  pageSize: number
  totalItems: number
}

export interface CreateAdminUserPayload {
  email: string
  username?: string | null
  displayName: string
  role: UserRole
  initialPassword?: string | null
}

export interface UpdateAdminUserPayload {
  displayName?: string
  username?: string | null
  role?: UserRole
  isActive?: boolean
}

export interface AuditLogEntry {
  id: string
  actorUserId: string | null
  actorEmail: string | null
  action: string
  resourceType: string
  resourceId: string | null
  metadata: Record<string, unknown>
  createdAt: string
}

export interface AuditLogPage {
  items: AuditLogEntry[]
  page: number
  pageSize: number
  totalItems: number
}

export interface WorkCenterAlias {
  rawLabel: string
  canonicalKey: string
  updatedBy: string
  updatedAt: string
}
