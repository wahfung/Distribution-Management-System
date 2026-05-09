<template>
  <el-dialog
    :model-value="visible"
    title="执行日志"
    width="600px"
    @close="emit('update:visible', false)"
  >
    <pre class="log-content">{{ log || '暂无日志' }}</pre>
    <template #footer>
      <el-button @click="emit('update:visible', false)">关闭</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
defineProps<{
  visible: boolean
  log: string
}>()

const emit = defineEmits<{
  'update:visible': [val: boolean]
}>()
</script>

<style scoped>
.log-content {
  background: #1d1e2c;
  color: #a3e635;
  padding: 16px;
  border-radius: 8px;
  font-family: 'Courier New', monospace;
  font-size: 13px;
  line-height: 1.6;
  max-height: 400px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
