import { defineStore } from 'pinia'
import { ref } from 'vue'
import { modelsApi, type Model } from '@/api/models'

export const useModelsStore = defineStore('models', () => {
  const models = ref<Model[]>([])

  async function fetchModels() {
    const response = await modelsApi.list()
    models.value = response
  }

  async function createModel(model: Model) {
    await modelsApi.create(model)
    await fetchModels()
  }

  async function updateModel(id: number, model: Model) {
    await modelsApi.update(id, model)
    await fetchModels()
  }

  async function testModel(id: number) {
    await modelsApi.test(id)
  }

  return {
    models,
    fetchModels,
    createModel,
    updateModel,
    testModel,
  }
})
