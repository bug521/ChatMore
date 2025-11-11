<template>
  <div>
    <div class="mb-4">
      <n-button type="primary" @click="showCreateModal = true">
        添加模型
      </n-button>
    </div>

    <n-data-table
      :columns="columns"
      :data="models"
      :loading="loading"
    />

    <n-modal v-model:show="showCreateModal" preset="dialog" title="添加模型">
      <n-form>
        <n-form-item label="模型名称">
          <n-input v-model:value="newModel.name" placeholder="例如: GPT-4" />
        </n-form-item>
        <n-form-item label="提供商">
          <n-input v-model:value="newModel.provider_name" placeholder="例如: OpenAI" />
        </n-form-item>
        <n-form-item label="Base URL">
          <n-input v-model:value="newModel.base_url" placeholder="例如: https://api.openai.com" />
        </n-form-item>
        <n-form-item label="API Key">
          <n-input v-model:value="newModel.api_key_enc" type="password" placeholder="请输入API Key" />
        </n-form-item>
        <n-form-item label="启用状态">
          <n-switch v-model:value="newModel.enabled" />
        </n-form-item>
        <n-form-item label="备注">
          <n-input v-model:value="newModel.notes" type="textarea" placeholder="可选" />
        </n-form-item>
      </n-form>
      <template #action>
        <n-button @click="showCreateModal = false">取消</n-button>
        <n-button type="primary" :loading="creating" @click="createModel">确定</n-button>
      </template>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import { NButton, NDataTable, NModal, NForm, NFormItem, NInput, NSwitch, NTag, useMessage } from 'naive-ui'
import { useModelsStore, type Model } from '@/stores/models'
import { showMessage } from '@/utils/message'

const modelsStore = useModelsStore()
const models = modelsStore.models
const loading = ref(false)
const message = useMessage()

const showCreateModal = ref(false)
const creating = ref(false)
const newModel = ref<Partial<Model>>({
  name: '',
  provider_name: '',
  base_url: '',
  api_key_enc: '',
  enabled: true,
  notes: '',
})

const columns = [
  {
    title: 'ID',
    key: 'id',
    width: 80,
  },
  {
    title: '模型名称',
    key: 'name',
  },
  {
    title: '提供商',
    key: 'provider_name',
  },
  {
    title: 'Base URL',
    key: 'base_url',
  },
  {
    title: '状态',
    key: 'enabled',
    render: (row: Model) => {
      return h(
        NTag,
        {
          type: row.enabled ? 'success' : 'error',
        },
        {
          default: () => row.enabled ? '启用' : '禁用',
        }
      )
    },
  },
  {
    title: '备注',
    key: 'notes',
  },
  {
    title: '操作',
    key: 'actions',
    render: (row: Model) => {
      return h(
        NButton,
        {
          size: 'small',
          onClick: () => testModel(row.id),
        },
        {
          default: () => '测试',
        }
      )
    },
  },
]

onMounted(async () => {
  loading.value = true
  try {
    await modelsStore.fetchModels()
  } finally {
    loading.value = false
  }
})

async function createModel() {
  if (!newModel.value.name || !newModel.value.base_url) {
    showMessage('请填写必要字段', 'warning')
    return
  }

  creating.value = true
  try {
    await modelsStore.createModel(newModel.value as Model)
    showMessage('添加成功', 'success')
    showCreateModal.value = false
    newModel.value = {
      name: '',
      provider_name: '',
      base_url: '',
      api_key_enc: '',
      enabled: true,
      notes: '',
    }
  } catch (error) {
    console.error('Create model error:', error)
  } finally {
    creating.value = false
  }
}

async function testModel(id: number) {
  try {
    await modelsStore.testModel(id)
    showMessage('测试成功', 'success')
  } catch (error) {
    console.error('Test model error:', error)
    showMessage('测试失败', 'error')
  }
}
</script>

<style scoped>
</style>
