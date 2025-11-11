import { defineStore } from 'pinia'
import { ref } from 'vue'
import { streamsApi } from '@/api/streams'

interface StreamResult {
  model_id: number
  content: string
  status: string
  error?: string
}

export const useStreamStore = defineStore('stream', () => {
  const currentResults = ref<Map<number, StreamResult>>(new Map())
  const isStreaming = ref(false)

  async function connect(turnId: string) {
    const ticket = await streamsApi.getTicket()
    const eventSource = streamsApi.getEventSource(turnId, ticket.stream_token)

    return new Promise<void>((resolve, reject) => {
      eventSource.onopen = () => {
        isStreaming.value = true
        resolve()
      }

      eventSource.onerror = (error) => {
        isStreaming.value = false
        reject(error)
      }

      eventSource.addEventListener('chunk', (event: MessageEvent) => {
        const data = JSON.parse(event.data)
        const result = currentResults.value.get(Number(data.model_id)) || {
          model_id: Number(data.model_id),
          content: '',
          status: 'streaming',
        }
        result.content += data.delta
        currentResults.value.set(Number(data.model_id), result)
      })

      eventSource.addEventListener('final', (event: MessageEvent) => {
        const data = JSON.parse(event.data)
        const result = currentResults.value.get(Number(data.model_id)) || {
          model_id: Number(data.model_id),
          content: '',
          status: 'streaming',
        }
        result.status = 'completed'
        currentResults.value.set(Number(data.model_id), result)
      })

      eventSource.addEventListener('error', (event: MessageEvent) => {
        const data = JSON.parse(event.data)
        const result = currentResults.value.get(Number(data.model_id)) || {
          model_id: Number(data.model_id),
          content: '',
          status: 'streaming',
        }
        result.status = 'error'
        result.error = data.error.message
        currentResults.value.set(Number(data.model_id), result)
      })

      eventSource.addEventListener('done', () => {
        isStreaming.value = false
        eventSource.close()
      })
    })
  }

  function clearResults() {
    currentResults.value.clear()
    isStreaming.value = false
  }

  return {
    currentResults,
    isStreaming,
    connect,
    clearResults,
  }
})
