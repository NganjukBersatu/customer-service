import { api } from '../../lib/api'

export interface AuthUser {
  id: string
  username: string
}

interface SessionResponse {
  user: AuthUser
}

interface LoginResponse extends SessionResponse {
  token: string
  expires_at: string
}

export function login(username: string, password: string): Promise<LoginResponse> {
  return api<LoginResponse>('POST', '/v1/auth/login', { username, password })
}

export function fetchMe(): Promise<SessionResponse> {
  return api<SessionResponse>('GET', '/v1/auth/me')
}

export function logout(): Promise<void> {
  return api<void>('POST', '/v1/auth/logout')
}

export function updateUsername(username: string): Promise<SessionResponse> {
  return api<SessionResponse>('PATCH', '/v1/auth/me', { username })
}

export function changePassword(currentPassword: string, newPassword: string): Promise<void> {
  return api<void>('POST', '/v1/auth/me:changePassword', {
    current_password: currentPassword,
    new_password: newPassword,
  })
}