import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { showMessage } from '@/utils/message'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/login',
      name: 'login',
      component: () => import('@/views/LoginView.vue'),
      meta: { requiresAuth: false },
    },
    {
      path: '/',
      name: 'home',
      component: () => import('@/layouts/MainLayout.vue'),
      meta: { requiresAuth: true },
      children: [
        {
          path: '',
          name: 'conversations',
          component: () => import('@/views/ConversationsView.vue'),
        },
        {
          path: '/conversation/:id',
          name: 'conversation',
          component: () => import('@/views/ConversationView.vue'),
        },
        {
          path: '/models',
          name: 'models',
          component: () => import('@/views/ModelsView.vue'),
          meta: { requiresAdmin: true },
        },
        {
          path: '/stats',
          name: 'stats',
          component: () => import('@/views/StatsView.vue'),
        },
      ],
    },
  ],
})

router.beforeEach(async (to, from, next) => {
  const authStore = useAuthStore()

  if (!authStore.user && localStorage.getItem('access_token')) {
    try {
      await authStore.init()
    } catch (error) {
      console.error('Init auth failed:', error)
      authStore.logout()
    }
  }

  if (to.meta.requiresAuth && !authStore.isLoggedIn()) {
    next('/login')
    return
  }

  if (to.meta.requiresAdmin && !authStore.isAdmin()) {
    showMessage('没有权限访问该页面', 'error')
    next('/')
    return
  }

  if (to.path === '/login' && authStore.isLoggedIn()) {
    next('/')
    return
  }

  next()
})

export default router
