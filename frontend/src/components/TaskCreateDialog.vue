<template>
  <el-dialog
    :model-value="visible"
    title="创建升级任务"
    width="520px"
    @close="emit('update:visible', false)"
  >
    <el-form :model="form" label-width="100px">
      <el-form-item label="版本号">
        <el-input v-model="form.version" placeholder="例如: 1.0.2" />
      </el-form-item>
      <el-form-item label="应用包">
        <el-upload
          :auto-upload="false"
          :limit="1"
          :on-change="(f: any) => form.appFile = f.raw"
          :on-remove="() => form.appFile = null"
        >
          <el-button type="primary" plain>选择文件</el-button>
          <template #tip>
            <div class="el-upload__tip">上传应用安装包（可选）</div>
          </template>
        </el-upload>
      </el-form-item>
      <el-form-item label="SQL 文件">
        <el-upload
          :auto-upload="false"
          :limit="1"
          :on-change="(f: any) => form.sqlFile = f.raw"
          :on-remove="() => form.sqlFile = null"
        >
          <el-button type="primary" plain>选择文件</el-button>
          <template #tip>
            <div class="el-upload__tip">上传 SQL 脚本文件（可选）</div>
          </template>
        </el-upload>
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="emit('update:visible', false)">取消</el-button>
      <el-button type="primary" :loading="saving" @click="handleCreate">创建</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { taskApi } from '../api'

const props = defineProps<{ visible: boolean }>()
const emit = defineEmits<{
  'update:visible': [val: boolean]
  saved: []
}>()

const saving = ref(false)
const form = ref<{ version: string; appFile: File | null; sqlFile: File | null }>({
  version: '',
  appFile: null,
  sqlFile: null
})

watch(() => props.visible, (val) => {
  if (val) {
    form.value = { version: '', appFile: null, sqlFile: null }
  }
})

const handleCreate = async () => {
  if (!form.value.version) {
    ElMessage.warning('请输入版本号')
    return
  }
  if (!form.value.appFile && !form.value.sqlFile) {
    ElMessage.warning('请至少上传应用包或SQL文件之一')
    return
  }

  saving.value = true
  try {
    const fd = new FormData()
    fd.append('version', form.value.version)
    if (form.value.appFile) fd.append('app_file', form.value.appFile)
    if (form.value.sqlFile) fd.append('sql_file', form.value.sqlFile)

    await taskApi.create(fd)
    ElMessage.success('任务创建成功')
    emit('update:visible', false)
    emit('saved')
  } catch (e) {
    // handled by interceptor
  } finally {
    saving.value = false
  }
}
</script>
