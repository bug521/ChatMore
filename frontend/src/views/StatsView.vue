<template>
  <div>
    <div class="mb-4">
      <n-space>
        <n-date-picker
          v-model:value="dateRange"
          type="daterange"
          clearable
          :is-date-disabled="(ts: number) => ts > Date.now()"
          @update:value="fetchStats"
        />
        <n-button @click="fetchStats">刷新</n-button>
      </n-space>
    </div>

    <n-grid cols="1 600:2 900:4" :x-gap="16" :y-gap="16">
      <n-grid-item>
        <n-card>
          <div class="text-center">
            <div class="text-3xl font-bold text-blue-600">{{ stats.total_requests }}</div>
            <div class="text-gray-500 mt-2">总请求数</div>
          </div>
        </n-card>
      </n-grid-item>
      <n-grid-item>
        <n-card>
          <div class="text-center">
            <div class="text-3xl font-bold text-green-600">{{ stats.success_requests }}</div>
            <div class="text-gray-500 mt-2">成功请求</div>
          </div>
        </n-card>
      </n-grid-item>
      <n-grid-item>
        <n-card>
          <div class="text-center">
            <div class="text-3xl font-bold text-red-600">{{ stats.failed_requests }}</div>
            <div class="text-gray-500 mt-2">失败请求</div>
          </div>
        </n-card>
      </n-grid-item>
      <n-grid-item>
        <n-card>
          <div class="text-center">
            <div class="text-3xl font-bold text-purple-600">{{ stats.total_tokens.toLocaleString() }}</div>
            <div class="text-gray-500 mt-2">总Token数</div>
          </div>
        </n-card>
      </n-grid-item>
    </n-grid>

    <n-card class="mt-4" title="模型统计">
      <n-data-table :columns="columns" :data="stats.by_model" />
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { NCard, NGrid, NGridItem, NSpace, NDatePicker, NButton, NDataTable, h } from 'naive-ui'
import { statsApi, type StatUsage } from '@/api/stats'

const dateRange = ref<[number, number] | null>(null)

const stats = ref({
  total_requests: 0,
  success_requests: 0,
  failed_requests: 0,
  total_tokens: 0,
  by_model: [] as StatUsage[],
})

const columns = [
  {
    title: '模型',
    key: 'model_name',
  },
  {
    title: '总请求',
    key: 'total_requests',
  },
  {
    title: '成功',
    key: 'success_requests',
  },
  {
    title: '失败',
    key: 'failed_requests',
    render: (row: StatUsage) => {
      const rate = row.total_requests > 0
        ? ((row.failed_requests / row.total_requests) * 100).toFixed(1)
        : '0.0'
      return `${row.failed_requests} (${rate}%)`
    },
  },
  {
    title: '平均延迟',
    key: 'avg_latency_ms',
    render: (row: StatUsage) => `${Math.round(row.avg_latency_ms)}ms`,
  },
  {
    title: 'Token',
    key: 'total_tokens',
    render: (row: StatUsage) => row.total_tokens.toLocaleString(),
  },
]

onMounted(async () => {
  await fetchStats()
})

async function fetchStats() {
  const params: { from?: string; to?: string } = {}
  if (dateRange.value) {
    params.from = new Date(dateRange.value[0]).toISOString()
    params.to = new Date(dateRange.value[1]).toISOString()
  }

  const response = await statsApi.getUsage(params)
  stats.value = response
}
</script>

<style scoped>
</style>
