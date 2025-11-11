import http from './http'

export interface StreamTicket {
  stream_token: string
  expires_in: number
}

export const streamsApi = {
  getTicket(): Promise<StreamTicket> {
    return http.post('/streams/ticket')
  },

  getEventSource(turnId: string, streamToken: string): EventSource {
    const baseURL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'
    const url = `${baseURL}/streams/turn/${turnId}?st=${encodeURIComponent(streamToken)}`
    return new EventSource(url)
  },
}
