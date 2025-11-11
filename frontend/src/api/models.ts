import http from './http'

export interface Model {
  id: number
  name: string
  provider_name: string
  base_url: string
  default_params?: string
  enabled: boolean
  notes?: string
  created_at: string
  updated_at: string
}

export const modelsApi = {
  list(): Promise<Model[]> {
    return http.get('/api/models')
  },

  create(data: Model): Promise<void> {
    return http.post('/api/models', data)
  },

  update(id: number, data: Model): Promise<void> {
    return http.patch(`/api/models/${id}`, data)
  },

  test(id: number): Promise<void> {
    return http.post(`/api/models/${id}/test`)
  },
}
