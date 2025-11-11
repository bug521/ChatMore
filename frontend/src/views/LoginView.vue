<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50">
    <n-card class="w-96">
      <template #header>
        <h2 class="text-2xl font-bold text-center">ChatMore 登录</h2>
      </template>
      <n-form ref="formRef" :model="formData" :rules="rules">
        <n-form-item path="email" label="邮箱">
          <n-input
            v-model:value="formData.email"
            placeholder="请输入邮箱"
            @keydown.enter="handleLogin"
          />
        </n-form-item>
        <n-form-item path="password" label="密码">
          <n-input
            v-model:value="formData.password"
            type="password"
            placeholder="请输入密码"
            show-password-on="click"
            @keydown.enter="handleLogin"
          />
        </n-form-item>
        <n-button
          type="primary"
          block
          :loading="loading"
          @click="handleLogin"
        >
          登录
        </n-button>
      </n-form>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { NCard, NForm, NFormItem, NInput, NButton } from 'naive-ui'
import { useAuthStore } from '@/stores/auth'
import { showMessage, setMessage } from '@/utils/message'
import type { NMessage } from 'naive-ui'

const router = useRouter()
const authStore = useAuthStore()

const formRef = ref()
const formData = ref({
  email: '',
  password: '',
})

const rules = {
  email: {
    required: true,
    message: '请输入邮箱',
    trigger: 'blur',
  },
  password: {
    required: true,
    message: '请输入密码',
    trigger: 'blur',
  },
}

const loading = ref(false)

async function handleLogin() {
  try {
    await formRef.value?.validate()
    loading.value = true
    await authStore.login(formData.value.email, formData.value.password)
    showMessage('登录成功', 'success')
    router.push('/')
  } catch (error) {
    console.error('Login error:', error)
  } finally {
    loading.value = false
  }
}

const message = (window as any).$message as NMessage
setMessage(message)
</script>

<style scoped>
</style>
