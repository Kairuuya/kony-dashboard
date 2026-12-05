import type {
  ApiErrorResponse,
  AuthProviders,
  CurrentUser,
  LoginRequest,
  SetupAdminRequest,
  SetupStatus,
} from './types'

export class ApiRequestError extends Error {
  public readonly status: number
  public readonly code: string

  constructor(status: number, code: string, message: string) {
    super(message)
    this.status = status
    this.code = code
  }
}

async function parseError(response: Response): Promise<ApiRequestError> {
  try {
    const body = (await response.json()) as Partial<ApiErrorResponse>
    if (body.error) {
      return new ApiRequestError(
        response.status,
        body.error.code,
        body.error.message,
      )
    }
  } catch {
    // Non-JSON upstream error
  }
  return new ApiRequestError(
    response.status,
    'request_failed',
    `Request failed with status ${response.status}`,
  )
}

export async function fetchCurrentUser(): Promise<CurrentUser | null> {
  const response = await fetch('/api/v1/auth/me', {
    credentials: 'same-origin',
  })
  if (response.status === 401) {
    return null
  }
  if (!response.ok) {
    throw await parseError(response)
  }
  const data = (await response.json()) as { user: CurrentUser }
  return data.user
}

export async function fetchAuthProviders(): Promise<AuthProviders> {
  const response = await fetch('/api/v1/auth/providers', {
    credentials: 'same-origin',
  })
  if (!response.ok) {
    return { localEnabled: true, googleEnabled: false }
  }
  return (await response.json()) as AuthProviders
}

export async function loginWithPassword(
  payload: LoginRequest,
): Promise<CurrentUser> {
  const response = await fetch('/api/v1/auth/login', {
    method: 'POST',
    credentials: 'same-origin',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  })
  if (!response.ok) {
    throw await parseError(response)
  }
  const data = (await response.json()) as { user: CurrentUser }
  return data.user
}

export async function logoutSession(): Promise<void> {
  const response = await fetch('/api/v1/auth/logout', {
    method: 'POST',
    credentials: 'same-origin',
  })
  if (!response.ok && response.status !== 204 && response.status !== 401) {
    throw await parseError(response)
  }
}

export async function changeOwnPassword(payload: {
  currentPassword: string
  newPassword: string
}): Promise<void> {
  const response = await fetch('/api/v1/auth/change-password', {
    method: 'POST',
    credentials: 'same-origin',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  })
  if (!response.ok && response.status !== 204) {
    throw await parseError(response)
  }
}

export function getGoogleLoginUrl(redirectTo: string): string {
  const safeTarget =
    redirectTo.startsWith('/') && !redirectTo.startsWith('//')
      ? redirectTo
      : '/'
  return `/api/v1/auth/google/start?redirectTo=${encodeURIComponent(safeTarget)}`
}

export async function fetchSetupStatus(): Promise<SetupStatus> {
  const response = await fetch('/api/v1/auth/setup', {
    credentials: 'same-origin',
  })
  if (!response.ok) {
    return { needsSetup: false, requiresToken: false, webSetupEnabled: false }
  }
  return (await response.json()) as SetupStatus
}

export async function setupInitialAdmin(
  payload: SetupAdminRequest,
): Promise<CurrentUser> {
  const response = await fetch('/api/v1/auth/setup', {
    method: 'POST',
    credentials: 'same-origin',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(payload),
  })
  if (!response.ok) {
    throw await parseError(response)
  }
  const data = (await response.json()) as { user: CurrentUser }
  return data.user
}
