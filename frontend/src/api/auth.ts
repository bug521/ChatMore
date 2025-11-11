import http from './http'

export interface LoginRequest {
  email: string
  password: string
}

export interface UserInfo {
  id: number
  email: string
  display_name: string
  role: string
  last_login_at?: string
}

export interface LoginResponse {
  access_token: string
  expires_in: number
  refresh_token: string
  user: UserInfo
}

export const authApi = {
  login(data: LoginRequest): Promise<LoginResponse> {
    return http.post('/api/auth/login', data)
  },

  refresh(): Promise<LoginResponse> {
    return http.post('/api/auth/refresh')
  },

  logout(): Promise<void> {
    return http.post('/api/auth/logout')
  },

  me(): Promise<UserInfo> {
    return http.get('/api/auth/me')
  },

  changePassword(data: { old_password: string; new_password: string }): Promise<void> {
    return http.post('/api/auth/change-password', data)
  },
}
