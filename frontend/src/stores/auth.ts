import { defineStore } from 'pinia'
import { ref } from 'vue'
import { authApi, type UserInfo } from '@/api/auth'

export const useAuthStore = defineStore('auth', () => {
  const user = ref<UserInfo | null>(null)
  const accessToken = ref<string>('')

  async function login(email: string, password: string) {
    const response = await authApi.login({ email, password })
    user.value = response.user
    accessToken.value = response.access_token
    localStorage.setItem('access_token', response.access_token)
  }

  async function refresh() {
    try {
      const response = await authApi.refresh()
      user.value = response.user
      accessToken.value = response.access_token
      localStorage.setItem('access_token', response.access_token)
    } catch (error) {
      logout()
      throw error
    }
  }

  async function fetchUser() {
    try {
      const response = await authApi.me()
      user.value = response
    } catch (error) {
      throw error
    }
  }

  async function logout() {
    try {
      await authApi.logout()
    } catch (error) {
      console.error('Logout error:', error)
    }
    user.value = null
    accessToken.value = ''
    localStorage.removeItem('access_token')
  }

  async function init() {
    const token = localStorage.getItem('access_token')
    if (token) {
      accessToken.value = token
      await fetchUser()
    }
  }

  function isLoggedIn() {
    return !!user.value
  }

  function isAdmin() {
    return user.value?.role === 'admin'
  }

  return {
    user,
    accessToken,
    login,
    refresh,
    fetchUser,
    logout,
    init,
    isLoggedIn,
    isAdmin,
  }
})
