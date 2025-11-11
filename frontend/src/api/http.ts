import axios from 'axios'
import { useAuthStore } from '@/stores/auth'
import { showMessage } from '@/utils/message'
import router from '@/router'

const http = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080',
  timeout: 60000,
  withCredentials: true,
})

http.interceptors.request.use(
  config => {
    const authStore = useAuthStore()
    if (authStore.accessToken) {
      config.headers.Authorization = `Bearer ${authStore.accessToken}`
    }
    return config
  },
  error => {
    return Promise.reject(error)
  }
)

http.interceptors.response.use(
  response => {
    return response.data
  },
  async error => {
    const { response } = error

    if (response?.status === 401) {
      const authStore = useAuthStore()
      authStore.logout()
      router.push('/login')
      return Promise.reject(error)
    }

    if (response?.data?.message) {
      showMessage(response.data.message, 'error')
    } else {
      showMessage('网络请求失败', 'error')
    }

    return Promise.reject(error)
  }
)

export default http
