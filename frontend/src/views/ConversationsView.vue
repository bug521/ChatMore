<template>
  <div>
    <div class="mb-4">
      <n-button type="primary" @click="showCreateModal = true">
        新建会话
      </n-button>
    </div>

    <n-empty v-if="conversations.length === 0" description="暂无会话记录">
      <template #extra>
        <n-button type="primary" @click="showCreateModal = true">
          创建第一个会话
        </n-button>
      </template>
    </n-empty>

    <n-grid v-else cols="1 600:2 900:3 1200:4" :x-gap="16" :y-gap="16">
      <n-grid-item v-for="conv in conversations" :key="conv.id">
        <n-card
          :title="conv.title"
          hoverable
          :class="['cursor-pointer']"
          @click="goToConversation(conv.id)"
        >
          <template #header-extra>
            <n-tag v-if="conv.last_message_at" size="small" type="info">
              {{ formatDate(conv.last_message_at) }}
            </n-tag>
          </template>
          <div class="text-sm text-gray-500">
            创建于 {{ formatDate(conv.created_at) }}
          </div>
        </n-card>
      </n-grid-item>
    </n-grid>

    <n-modal v-model:show="showCreateModal" preset="dialog" title="创建会话">
      <n-form>
        <n-form-item label="标题">
          <n-input v-model:value="newConvTitle" placeholder="请输入会话标题" />
        </n-form-item>
      </n-form>
      <template #action>
        <n-button @click="showCreateModal = false">取消</n-button>
        <n-button type="primary" @click="createConversation">确定</n-button>
      </template>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { NButton, NEmpty, NGrid, NGridItem, NCard, NTag, NModal, NForm, NFormItem, NInput } from 'naive-ui'
import { useConversationsStore } from '@/stores/conversations'
import { showMessage } from '@/utils/message'

const router = useRouter()
const convStore = useConversationsStore()

const conversations = convStore.conversations
const showCreateModal = ref(false)
const newConvTitle = ref('')

onMounted(async () => {
  await convStore.fetchConversations()
})

async function createConversation() {
  if (!newConvTitle.value.trim()) {
    showMessage('请输入会话标题', 'warning')
    return
  }

  const conv = await convStore.createConversation(newConvTitle.value)
  showMessage('创建成功', 'success')
  showCreateModal.value = false
  newConvTitle.value = ''
  router.push(`/conversation/${conv.id}`)
}

function goToConversation(id: number) {
  router.push(`/conversation/${id}`)
}

function formatDate(dateString: string) {
  const date = new Date(dateString)
  const now = new Date()
  const diff = now.getTime() - date.getTime()

  if (diff < 1000 * 60 * 60 * 24) {
    return '今天'
  } else if (diff < 1000 * 60 * 60 * 24 * 7) {
    return `${Math.floor(diff / (1000 * 60 * 60 * 24))}天前`
  } else {
    return date.toLocaleDateString()
  }
}
</script>

<style scoped>
</style>
