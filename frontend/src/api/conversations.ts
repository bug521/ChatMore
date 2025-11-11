import http from './http'

export interface Conversation {
  id: number
  title: string
  user_id: number
  tags?: string
  metadata?: string
  archived_at?: string
  last_message_at?: string
  created_at: string
  updated_at: string
}

export interface CreateConversationRequest {
  title: string
  tags?: string[]
  model?: number
  params?: Record<string, any>
}

export interface SendMessageRequest {
  message: string
  params?: Record<string, any>
}

export interface SendMessageResponse {
  turn_id: number
}

export interface ResultView {
  model_id: number
  model_name: string
  content: string
  status: string
  prompt_tokens: number
  completion_tokens: number
  total_tokens: number
  latency_ms: number
  error?: string
  created_at: string
}

export interface MessageView {
  id: number
  seq: number
  user_message: string
  results: ResultView[]
  created_at: string
}

export const conversationsApi = {
  create(data: CreateConversationRequest): Promise<Conversation> {
    return http.post('/api/conversations', data)
  },

  list(params?: { limit?: number; offset?: number }): Promise<Conversation[]> {
    return http.get('/api/conversations', { params })
  },

  get(id: number): Promise<Conversation> {
    return http.get(`/api/conversations/${id}`)
  },

  getMessages(id: number): Promise<MessageView[]> {
    return http.get(`/api/conversations/${id}/messages`)
  },

  sendMessage(id: number, data: SendMessageRequest): Promise<SendMessageResponse> {
    return http.post(`/api/conversations/${id}/messages`, data)
  },
}
