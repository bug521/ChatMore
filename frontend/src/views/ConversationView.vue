<template>
  <div class="h-[calc(100vh-120px)] flex flex-col">
    <n-card class="mb-4" v-if="currentConv">
      <div class="flex justify-between items-center">
        <h2 class="text-xl font-bold">{{ currentConv.title }}</h2>
        <n-button @click="$router.push('/')" quaternary>返回</n-button>
      </div>
    </n-card>

    <div class="flex-1 overflow-auto space-y-4">
      <n-card
        v-for="msg in messages"
        :key="msg.id"
        :title="`第${msg.seq}轮对话`"
      >
        <div class="mb-4">
          <n-alert title="用户" type="info">{{ msg.user_message }}</n-alert>
        </div>
        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          <n-card
            v-for="result in msg.results"
            :key="result.model_id"
            :title="result.model_name"
            size="small"
          >
            <template #header-extra>
              <n-tag :type="getStatusType(result.status)" size="small">
                {{ getStatusText(result.status) }}
              </n-tag>
            </template>
            <div v-if="result.status === 'error'" class="text-red-500">
              {{ result.error }}
            </div>
            <div v-else class="whitespace-pre-wrap">
              {{ result.content }}
            </div>
            <template #footer>
              <div class="text-xs text-gray-500">
                Token: {{ result.total_tokens }}, 延迟: {{ result.latency_ms }}ms
              </div>
            </template>
          </n-card>
        </div>
      </n-card>
    </div>

    <n-card class="mt-4">
      <n-input
        v-model:value="inputMessage"
        type="textarea"
        placeholder="输入消息..."
        :autosize="{ minRows: 2, maxRows: 6 }"
        @keydown.ctrl.enter="sendMessage"
      />
      <div class="mt-2 flex justify-end">
        <n-button
          type="primary"
          :loading="sending"
          :disabled="!inputMessage.trim() || isStreaming"
          @click="sendMessage"
        >
          发送 (Ctrl+Enter)
        </n-button>
      </div>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import { NCard, NAlert, NButton, NInput, NTag } from 'naive-ui'
import { useConversationsStore } from '@/stores/conversations'
import { useStreamStore } from '@/stores/stream'
import { showMessage } from '@/utils/message'

const route = useRoute()
const convStore = useConversationsStore()
const streamStore = useStreamStore()

const currentConv = computed(() => convStore.currentConversation)
const messages = computed(() => convStore.messages)
const isStreaming = computed(() => streamStore.isStreaming)

const inputMessage = ref('')
const sending = ref(false)
const currentTurnId = ref<number | null>(null)

onMounted(async () => {
  const id = Number(route.params.id)
  await convStore.fetchConversation(id)
  await convStore.fetchMessages(id)
})

async function sendMessage() {
  if (!inputMessage.value.trim()) return

  sending.value = true
  try {
    const convId = Number(route.params.id)
    const turnId = await convStore.sendMessage(convId, inputMessage.value)
    currentTurnId.value = turnId

    streamStore.clearResults()
    await streamStore.connect(String(turnId))

    await convStore.fetchMessages(convId)

    inputMessage.value = ''
    showMessage('消息发送成功', 'success')
  } catch (error) {
    console.error('Send message error:', error)
    showMessage('发送失败', 'error')
  } finally {
    sending.value = false
  }
}

function getStatusType(status: string): 'success' | 'warning' | 'error' | 'info' {
  switch (status) {
    case 'completed':
      return 'success'
    case 'streaming':
      return 'warning'
    case 'error':
      return 'error'
    default:
      return 'info'
  }
}

function getStatusText(status: string): string {
  switch (status) {
    case 'completed':
      return '已完成'
    case 'streaming':
      return '生成中'
    case 'error':
      return '错误'
    default:
      return status
  }
}
</script>

<style scoped>
</style>
