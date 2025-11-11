<template>
  <n-layout class="h-screen">
    <n-layout-header class="flex items-center justify-between px-6 py-3 border-b">
      <div class="flex items-center space-x-4">
        <h1 class="text-xl font-bold">ChatMore</h1>
        <n-space>
          <router-link to="/">
            <n-button quaternary>会话</n-button>
          </router-link>
          <router-link to="/stats">
            <n-button quaternary>统计</n-button>
          </router-link>
          <router-link v-if="authStore.isAdmin()" to="/models">
            <n-button quaternary>模型管理</n-button>
          </router-link>
        </n-space>
      </div>
      <div class="flex items-center space-x-4">
        <n-dropdown :options="userMenuOptions" @select="handleUserMenuSelect">
          <n-button quaternary>{{ authStore.user?.display_name }}</n-button>
        </n-dropdown>
      </div>
    </n-layout-header>
    <n-layout-content class="p-6">
      <router-view />
    </n-layout-content>
  </n-layout>
</template>

<script setup lang="ts">
import { h } from 'vue'
import { NLayout, NLayoutHeader, NLayoutContent, NButton, NSpace, NDropdown } from 'naive-ui'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const authStore = useAuthStore()

const userMenuOptions = [
  {
    label: '个人中心',
    key: 'profile',
  },
  {
    label: '修改密码',
    key: 'change-password',
  },
  {
    type: 'divider',
    key: 'd1',
  },
  {
    label: '退出登录',
    key: 'logout',
  },
]

function handleUserMenuSelect(key: string) {
  if (key === 'logout') {
    authStore.logout()
    router.push('/login')
  }
}
</script>

<style scoped>
</style>
