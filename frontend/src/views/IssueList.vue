<template>
  <div>
    <el-card shadow="hover">
      <template #header>
        <div class="card-header">
          <span>下发列表</span>
          <div class="filters">
            <el-input
              v-model="filters.site_ip"
              placeholder="搜索 IP"
              clearable
              style="width: 200px"
              @clear="fetchIssues"
              @keyup.enter="fetchIssues"
            />
            <el-button type="primary" @click="fetchIssues">搜索</el-button>
          </div>
        </div>
      </template>
      <el-table :data="issues" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="parent_id" label="任务ID" width="100" />
        <el-table-column prop="site_ip" label="站点 IP" />
        <el-table-column label="状态" width="120">
          <template #default="{ row }">
            <el-tag :type="IssueFlagMap[row.flag]?.type as any">
              {{ IssueFlagMap[row.flag]?.label }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="240">
          <template #default="{ row }">
            <el-button
              v-if="row.flag === 0"
              size="small"
              type="warning"
              @click="markPending(row)"
            >设为待下发</el-button>
            <el-button
              v-if="row.flag === 3 || row.flag === 4"
              size="small"
              @click="viewLog(row)"
            >查看日志</el-button>
            <el-button
              v-if="row.flag === 4"
              size="small"
              type="warning"
              @click="retry(row)"
            >重试</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <LogViewDialog v-model:visible="logVisible" :log="logContent" />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { issueApi } from '../api'
import type { Issue } from '../types'
import { IssueFlagMap } from '../types'
import LogViewDialog from '../components/LogViewDialog.vue'

const route = useRoute()
const issues = ref<Issue[]>([])
const loading = ref(false)
const logVisible = ref(false)
const logContent = ref('')

const filters = ref({
  parent_id: route.query.parent_id ? Number(route.query.parent_id) : undefined,
  site_ip: ''
})

const fetchIssues = async () => {
  loading.value = true
  try {
    const params: Record<string, any> = {}
    if (filters.value.parent_id) params.parent_id = filters.value.parent_id
    if (filters.value.site_ip) params.site_ip = filters.value.site_ip
    issues.value = await issueApi.list(params)
  } catch (e) {
    // handled by interceptor
  } finally {
    loading.value = false
  }
}

const markPending = async (issue: Issue) => {
  try {
    await issueApi.updateFlag(issue.id, 1)
    ElMessage.success('已设为待下发')
    await fetchIssues()
  } catch (e) {
    // handled
  }
}

const retry = async (issue: Issue) => {
  try {
    await issueApi.updateFlag(issue.id, 1)
    ElMessage.success('已重新设为待下发')
    await fetchIssues()
  } catch (e) {
    // handled
  }
}

const viewLog = async (issue: Issue) => {
  try {
    logContent.value = await issueApi.getLog(issue.id)
    logVisible.value = true
  } catch (e) {
    // handled
  }
}

onMounted(fetchIssues)
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.filters {
  display: flex;
  gap: 8px;
}
</style>
