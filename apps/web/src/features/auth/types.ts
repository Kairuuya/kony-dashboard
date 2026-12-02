import type { components } from '../../lib/api-types'

export type UserRole = components['schemas']['Role']
export type CurrentUser = components['schemas']['UserPrincipal'] & {
  hasPassword?: boolean
  hasGoogleLinked?: boolean
}
export type AuthProviders = components['schemas']['AuthProvidersResponse']
export type LoginRequest = components['schemas']['LoginRequest']
export type ApiErrorResponse = components['schemas']['ErrorResponse']

export interface ChangePasswordRequest {
  currentPassword: string
  newPassword: string
}

export interface SetupStatus {
  needsSetup: boolean
  requiresToken: boolean
  webSetupEnabled: boolean
}

export interface SetupAdminRequest {
  email: string
  username?: string
  displayName: string
  password: string
  setupToken?: string
}
