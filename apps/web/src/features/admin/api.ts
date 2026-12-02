import { ApiRequestError } from '../auth/api'
import type {
  AdminUser,
  AdminUserPage,
  AuditLogPage,
  CreateAdminUserPayload,
  UpdateAdminUserPayload,
  WorkCenterAlias,
} from './types'

async function adminFetch<T>(url: string, init?: RequestInit): Promise<T> {
  const response = await fetch(url, {
    credentials: 'same-origin',
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers ?? {}),
    },
  })
  if (!response.ok) {
    let code = 'request_failed'
    let message = `Request failed with status ${response.status}`
    try {
      const body = (await response.json()) as {
        error?: { code: string; message: string }
      }
      if (body.error) {
        code = body.error.code
        message = body.error.message
      }
    } catch {
      // ignore non-json
    }
    throw new ApiRequestError(response.status, code, message)
  }
  if (response.status === 204) {
    return undefined as T
  }
  return (await response.json()) as T
}

export function listAdminUsers(page = 1, pageSize = 25) {
  return adminFetch<AdminUserPage>(
    `/api/v1/admin/users?page=${page}&pageSize=${pageSize}`,
  )
}

export async function createAdminUser(payload: CreateAdminUserPayload) {
  const res = await adminFetch<{ user: AdminUser }>('/api/v1/admin/users', {
    method: 'POST',
    body: JSON.stringify(payload),
  })
  return res.user
}

export async function updateAdminUser(
  userId: string,
  payload: UpdateAdminUserPayload,
) {
  const res = await adminFetch<{ user: AdminUser }>(
    `/api/v1/admin/users/${userId}`,
    {
      method: 'PATCH',
      body: JSON.stringify(payload),
    },
  )
  return res.user
}

export function resetAdminUserPassword(userId: string, newPassword: string) {
  return adminFetch<void>(`/api/v1/admin/users/${userId}/reset-password`, {
    method: 'POST',
    body: JSON.stringify({ newPassword }),
  })
}

export function listAuditLogs(page = 1, pageSize = 25) {
  return adminFetch<AuditLogPage>(
    `/api/v1/admin/audit-logs?page=${page}&pageSize=${pageSize}`,
  )
}

export async function listWorkCenterAliases(): Promise<WorkCenterAlias[]> {
  const res = await adminFetch<{ items: WorkCenterAlias[] }>(
    '/api/v1/admin/work-center-aliases',
  )
  return res.items
}

export async function replaceWorkCenterAliases(
  aliases: Array<{ rawLabel: string; canonicalKey: string }>,
): Promise<WorkCenterAlias[]> {
  const res = await adminFetch<{ items: WorkCenterAlias[] }>(
    '/api/v1/admin/work-center-aliases',
    {
      method: 'PUT',
      body: JSON.stringify({ aliases }),
    },
  )
  return res.items
}
