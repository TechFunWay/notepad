<template>
  <span class="note-export-wrap" @click.stop>
    <el-dropdown @command="handleExport">
      <el-button
        :class="buttonClass"
        :icon="Download"
        text
        :aria-label="`导出笔记：${noteId}`"
      >
        <span v-if="!iconOnly">导出</span>
      </el-button>
      <template #dropdown>
        <el-dropdown-menu>
          <el-dropdown-item command="md">导出 Markdown</el-dropdown-item>
          <el-dropdown-item command="txt">导出 TXT</el-dropdown-item>
          <el-dropdown-item command="json">导出 JSON</el-dropdown-item>
        </el-dropdown-menu>
      </template>
    </el-dropdown>
  </span>
</template>

<script setup>
import { Download } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { exportNote } from '@/api/note'
import { downloadBlob, filenameFromDisposition } from '@/utils/download'

const props = defineProps({
  noteId: { type: [String, Number], required: true },
  iconOnly: { type: Boolean, default: false },
  buttonClass: { type: String, default: 'note-export-btn' }
})

async function handleExport(format) {
  try {
    const { data, headers } = await exportNote(props.noteId, format)
    const ext = format === 'json' ? 'json' : format === 'txt' ? 'txt' : 'md'
    downloadBlob(data, filenameFromDisposition(headers['content-disposition'], `note-${props.noteId}.${ext}`))
    ElMessage.success('已开始下载')
  } catch {
    ElMessage.error('导出失败，请重试')
  }
}
</script>
