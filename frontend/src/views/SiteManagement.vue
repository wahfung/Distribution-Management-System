<template>
  <div>
    <el-card shadow="hover">
      <template #header>
        <div class="card-header">
          <span>站点列表</span>
          <el-button type="primary" @click="openDialog()">
            <el-icon><Plus /></el-icon>新增站点
          </el-button>
        </div>
      </template>
      <el-table :data="sites" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="ip" label="IP 地址" />
        <el-table-column prop="name" label="站点名称" />
        <el-table-column label="操作" width="200">
          <template #default="{ row }">
            <el-button size="small" @click="openDialog(row)">编辑</el-button>
            <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <SiteDialog
      v-model:visible="dialogVisible"
      :site="editingSite"
      @saved="fetchSites"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessageBox, ElMessage } from 'element-plus'
import { siteApi } from '../api'
import type { Site } from '../types'
import SiteDialog from '../components/SiteDialog.vue'

const sites = ref<Site[]>([])
const loading = ref(false)
const dialogVisible = ref(false)
const editingSite = ref<Site | null>(null)

const fetchSites = async () => {
  loading.value = true
  try {
    sites.value = await siteApi.list()
  } catch (e) {
    // handled by interceptor
  } finally {
    loading.value = false
  }
}

const openDialog = (site?: Site) => {
  editingSite.value = site ? { ...site } : null
  dialogVisible.value = true
}

const handleDelete = async (site: Site) => {
  try {
    await ElMessageBox.confirm(`确定删除站点 ${site.name}？`, '确认删除', { type: 'warning' })
    await siteApi.remove(site.id)
    ElMessage.success('删除成功')
    await fetchSites()
  } catch (e) {
    // cancelled or handled by interceptor
  }
}

onMounted(fetchSites)
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>
