import { defineStore } from 'pinia'
import { ref } from 'vue'
import { conversationsApi, type Conversation, type MessageView } from '@/api/conversations'

export const useConversationsStore = defineStore('conversations', () => {
  const conversations = ref<Conversation[]>([])
  const currentConversation = ref<Conversation | null>(null)
  const messages = ref<MessageView[]>([])

  async function fetchConversations() {
    const response = await conversationsApi.list()
    conversations.value = response
  }

  async function fetchConversation(id: number) {
    const response = await conversationsApi.get(id)
    currentConversation.value = response
  }

  async function createConversation(title: string, modelId?: number) {
    const response = await conversationsApi.create({ title, model: modelId })
    conversations.value.unshift(response)
    return response
  }

  async function fetchMessages(conversationId: number) {
    const response = await conversationsApi.getMessages(conversationId)
    messages.value = response
  }

  async function sendMessage(conversationId: number, message: string) {
    const response = await conversationsApi.sendMessage(conversationId, { message })
    return response.turn_id
  }

  function clearMessages() {
    messages.value = []
  }

  return {
    conversations,
    currentConversation,
    messages,
    fetchConversations,
    fetchConversation,
    createConversation,
    fetchMessages,
    sendMessage,
    clearMessages,
  }
})
