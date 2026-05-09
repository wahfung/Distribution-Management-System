<template>
  <el-dialog
    :model-value="visible"
    :title="isEdit ? '编辑站点' : '新增站点'"
    width="480px"
    @close="emit('update:visible', false)"
  >
    <el-form :model="form" label-width="80px">
      <el-form-item label="IP 地址">
        <el-input v-model="form.ip" placeholder="请输入 IP 地址" />
      </el-form-item>
      <el-form-item label="站点名称">
        <el-input v-model="form.name" placeholder="请输入站点名称" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="emit('update:visible', false)">取消</el-button>
      <el-button type="primary" :loading="saving" @click="handleSave">保存</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { siteApi } from '../api'
import type { Site } from '../types'

const props = defineProps<{
  visible: boolean
  site: Site | null
}>()

const emit = defineEmits<{
  'update:visible': [val: boolean]
  saved: []
}>()

const isEdit = computed(() => props.site !== null)
const saving = ref(false)
const form = ref({ ip: '', name: '' })

watch(() => props.visible, (val) => {
  if (val) {
    form.value = props.site
      ? { ip: props.site.ip, name: props.site.name }
      : { ip: '', name: '' }
  }
})

const handleSave = async () => {
  if (!form.value.ip || !form.value.name) {
    ElMessage.warning('请填写完整信息')
    return
  }
  saving.value = true
  try {
    if (isEdit.value && props.site) {
      await siteApi.update(props.site.id, form.value)
    } else {
      await siteApi.create(form.value)
    }
    ElMessage.success('保存成功')
    emit('update:visible', false)
    emit('saved')
  } catch (e) {
    // handled by interceptor
  } finally {
    saving.value = false
  }
}
</script>
