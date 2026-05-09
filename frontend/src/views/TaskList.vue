<template>
  <div>
    <el-card shadow="hover">
      <template #header>
        <div class="card-header">
          <span>任务列表</span>
          <el-button type="primary" @click="createVisible = true">
            <el-icon><Plus /></el-icon>创建任务
          </el-button>
        </div>
      </template>
      <el-table :data="tasks" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="version" label="版本号" />
        <el-table-column label="状态" width="120">
          <template #default="{ row }">
            <el-tag :type="TaskFlagMap[row.flag]?.type as any">
              {{ TaskFlagMap[row.flag]?.label }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="创建时间" width="200">
          <template #default="{ row }">
            {{ formatTime(row.create_time) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="280">
          <template #default="{ row }">
            <el-button
              v-if="row.flag === 0"
              size="small"
              type="success"
              @click="handleComplete(row)"
            >设为完成</el-button>
            <el-button size="small" @click="viewIssues(row)">查看下发</el-button>
            <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <TaskCreateDialog
      v-model:visible="createVisible"
      @saved="fetchTasks"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessageBox, ElMessage } from 'element-plus'
import { taskApi } from '../api'
import type { Task } from '../types'
import { TaskFlagMap } from '../types'
import TaskCreateDialog from '../components/TaskCreateDialog.vue'

const router = useRouter()
const tasks = ref<Task[]>([])
const loading = ref(false)
const createVisible = ref(false)

const fetchTasks = async () => {
  loading.value = true
  try {
    tasks.value = await taskApi.list()
  } catch (e) {
    // handled by interceptor
  } finally {
    loading.value = false
  }
}

const formatTime = (t: string) => {
  if (!t) return ''
  return new Date(t).toLocaleString('zh-CN')
}

const viewIssues = (task: Task) => {
  router.push({ path: '/issues', query: { parent_id: task.id } })
}

const handleComplete = async (task: Task) => {
  try {
    await ElMessageBox.confirm(`确定将任务 ${task.version} 设为已完成？`, '确认操作', { type: 'info' })
    await taskApi.update(task.id, 1)
    ElMessage.success('已设为完成')
    await fetchTasks()
  } catch (e) {
    // cancelled or handled
  }
}

const handleDelete = async (task: Task) => {
  try {
    await ElMessageBox.confirm(`确定删除任务 ${task.version}？关联的下发记录也会被删除。`, '确认删除', { type: 'warning' })
    await taskApi.remove(task.id)
    ElMessage.success('删除成功')
    await fetchTasks()
  } catch (e) {
    // cancelled or handled
  }
}

onMounted(fetchTasks)
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>
