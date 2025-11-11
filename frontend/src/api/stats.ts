import http from './http'

export interface StatUsage {
  model_id: number
  model_name: string
  total_requests: number
  success_requests: number
  failed_requests: number
  avg_latency_ms: number
  p95_latency_ms: number
  total_tokens: number
  prompt_tokens: number
  completion_tokens: number
}

export interface UsageResponse {
  total_requests: number
  success_requests: number
  failed_requests: number
  total_tokens: number
  by_model: StatUsage[]
}

export const statsApi = {
  getUsage(params?: { from?: string; to?: string }): Promise<UsageResponse> {
    return http.get('/api/stats/usage', { params })
  },
}
