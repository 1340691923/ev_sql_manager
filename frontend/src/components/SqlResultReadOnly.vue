<template>
  <div v-if="result" class="result-container">

    <div class="result-header">
      <span>执行结果</span>
      <div class="result-actions">
        <el-button size="small" @click="handleExport" :disabled="!isQueryResult">
          <el-icon><Download /></el-icon>
          导出数据
        </el-button>
        <el-button 
          v-if="hasIdColumn && hasChanges" 
          type="primary" 
          size="small" 
          @click="handleSave"
          :loading="saving"
        >
          <el-icon><Check /></el-icon>
          保存
        </el-button>
      </div>
    </div>
    
        <!-- 查询结果表格 -->
    <div v-if="isQueryResult" class="query-result">
      <!-- 筛选区域 -->
      <div class="filter-section">
        <el-input
          v-model="filterText"
          placeholder="输入关键词筛选数据..."
          clearable
          style="width: 300px;"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
        <span class="filter-info" v-if="filterText">
          筛选结果：{{ filteredData.length }} / {{ (result as QueryResult)?.count || 0 }} 条
        </span>
      </div>
      
      <div class="result-info">
        共 {{ (result as QueryResult)?.count || 0 }} 条记录
        <span v-if="totalPages > 1" class="page-info">
          （第 {{ currentPage }} 页，共 {{ totalPages }} 页）
        </span>
      </div>
      <div class="scroll-x-wrapper">
        <el-table 
          ref="tableRef"
          :data="paginatedData" 
          border 
          style="width: max-content; min-width: 100%;" 
          max-height="400" 
          :row-key="getRowKey"
          @cell-dblclick="handleCellDblClick"
        >
          <el-table-column
            v-for="(column, index) in (result as QueryResult)?.columns || []"
            :key="index"
            :prop="column"
            :label="column"
            show-overflow-tooltip
            :fixed="index === 0 ? 'left' : false"
            :min-width="index === 0 ? 120 : 300"
            resizable
          >
            <template #default="scope">
              <div class="cell-content">
                <span>{{ scope.row[column] !== null && scope.row[column] !== undefined ? scope.row[column] : '' }}</span>
                <el-button
                  class="copy-btn"
                  size="small"
                  text
                  @click="copyContent(scope.row[column] !== null && scope.row[column] !== undefined ? scope.row[column] : '')"
                >
                  <el-icon><CopyDocument /></el-icon>
                </el-button>
              </div>
            </template>
          </el-table-column>
        </el-table>
      </div>
      
      <!-- 分页组件 -->
      <div v-if="totalRecords > 0" class="pagination-wrapper">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[100, 200, 500, 1000]"
          :total="totalRecords"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </div>
    
    <!-- 执行结果信息 -->
    <div v-else class="execute-result">
      <!-- 错误结果 -->
      <el-alert
        v-if="(result as any).error"
        :title="(result as any).error"
        type="error"
        show-icon
      />
      <!-- 成功结果 -->
      <el-alert
        v-else-if="(result as ExecuteResult).rowsAffected !== undefined"
        :title="`执行成功，影响 ${(result as ExecuteResult).rowsAffected} 行数据`"
        type="success"
        show-icon
      />
    </div>
    
    <!-- 编辑对话框 -->
    <el-dialog
      v-model="editDialogVisible"
      title="编辑数据"
      width="70%"
      :close-on-click-modal="false"
    >
      <div class="edit-form">
        <el-form :model="editForm" label-width="150px">
          <el-form-item
            v-for="column in (result as QueryResult)?.columns || []"
            :key="column"
            :label="column"
          >
            <el-input
              v-if="!shouldUseTextarea(editForm[column])"
              v-model="editForm[column]"
              :disabled="column.toLowerCase() === 'id'"
              :placeholder="`请输入${column}`"
            />
            <el-input
              v-else
              v-model="editForm[column]"
              type="textarea"
              :rows="4"
              :disabled="column.toLowerCase() === 'id'"
              :placeholder="`请输入${column}`"
            />
          </el-form-item>
        </el-form>
      </div>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="editDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="confirmEdit" :loading="saving">
            确定
          </el-button>
        </div>
      </template>
    </el-dialog>


  </div>
</template>

<script setup lang="ts">
import { computed, ref, onUnmounted, nextTick, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Download, Check, CopyDocument, Search } from '@element-plus/icons-vue'
import Papa from 'papaparse'
import { saveAs } from 'file-saver'

interface QueryResult {
  columns: string[]
  data: any[]
  count: number
}

interface ExecuteResult {
  rowsAffected: number
  error?: string
}

const props = defineProps<{
  result: QueryResult | ExecuteResult | null
  isQueryResult: boolean
  tableData: any[]
}>()

const emit = defineEmits<{
  (e: 'cell-dblclick', content: any): void
  (e: 'page-change', payload: { page: number; pageSize: number }): void
  (e: 'save-changes', changes: any[]): void
}>()

// 分页相关状态
const currentPage = ref(1)
const pageSize = ref(100)
const totalRecords = ref(0)
const totalPages = computed(() => Math.ceil(totalRecords.value / pageSize.value))

// 筛选相关状态
const filterText = ref('')

// 筛选后的数据
const filteredData = computed(() => {
  if (!props.tableData || props.tableData.length === 0) return []
  if (!filterText.value.trim()) return props.tableData
  
  const searchText = filterText.value.toLowerCase().trim()
  return props.tableData.filter(row => {
    // 遍历行的所有字段进行搜索
    return Object.values(row).some(value => {
      if (value === null || value === undefined) return false
      return String(value).toLowerCase().includes(searchText)
    })
  })
})

// 前端分页数据（基于筛选后的数据）
const paginatedData = computed(() => {
  if (!filteredData.value || filteredData.value.length === 0) return []
  
  const startIndex = (currentPage.value - 1) * pageSize.value
  const endIndex = startIndex + pageSize.value
  return filteredData.value.slice(startIndex, endIndex)
})

// 编辑相关状态
const editDialogVisible = ref(false)
const editForm = ref<any>({})
const editingRow = ref<any>(null)
const saving = ref(false)



// 表格引用
const tableRef = ref()

// 计算属性
const hasIdColumn = computed(() => {
  if (!props.result || !props.isQueryResult) return false
  const columns = (props.result as QueryResult).columns || []
  return columns.some(col => col.toLowerCase() === 'id')
})

const hasChanges = computed(() => {
  // 简化版本，实际应该跟踪所有修改
  return false
})

// 获取行键
const getRowKey = (row: any) => {
  return row.id || row.ID || row.id || row.Id || Math.random().toString()
}

// 处理单元格双击
const handleCellDblClick = (row: any, column: any) => {
  const content = row[column.property]
  emit('cell-dblclick', content)
}

// 处理导出
const handleExport = () => {
  if (!props.isQueryResult || !props.result) return

  const queryResult = props.result as QueryResult
  const data = filteredData.value || queryResult.data || []
  const columns = queryResult.columns || []

  // 准备CSV数据
  const csvData = [columns, ...data.map(row => columns.map(col => row[col]))]
  
  // 生成CSV
  const csv = Papa.unparse(csvData)
  const blob = new Blob(['\ufeff' + csv], { type: 'text/csv;charset=utf-8;' })
  const filename = filterText.value ? 
    `query_result_filtered_${new Date().getTime()}.csv` : 
    `query_result_${new Date().getTime()}.csv`
  saveAs(blob, filename)
  
  ElMessage.success(`导出成功${filterText.value ? '（已筛选）' : ''}`)
}

// 处理保存
const handleSave = async () => {
  if (!hasChanges.value) return
  
  try {
    saving.value = true
    // 这里应该发送修改的数据到后端
    // emit('save-changes', changes)
    ElMessage.success('保存成功')
  } catch (error: any) {
    ElMessage.error('保存失败: ' + error.message)
  } finally {
    saving.value = false
  }
}



// 处理分页大小变化
const handleSizeChange = (size: number) => {
  pageSize.value = size
  currentPage.value = 1
  emit('page-change', { page: currentPage.value, pageSize: size })
}

// 处理当前页变化
const handleCurrentChange = (page: number) => {
  currentPage.value = page
  emit('page-change', { page, pageSize: pageSize.value })
}

// 复制内容
const copyContent = (content: any) => {
  const text = content !== null && content !== undefined ? String(content) : ''
  navigator.clipboard.writeText(text).then(() => {
    ElMessage.success('复制成功')
  }).catch(() => {
    ElMessage.error('复制失败')
  })
}

// 判断是否应该使用文本域
const shouldUseTextarea = (value: any) => {
  if (!value) return false
  const str = String(value)
  return str.length > 100 || str.includes('\n')
}

// 监听数据变化，更新分页信息
watch([() => props.result, () => props.tableData, () => filteredData.value], ([newResult, newTableData, newFilteredData]) => {
  if (newResult && props.isQueryResult) {
    const queryResult = newResult as QueryResult
    totalRecords.value = queryResult.count || 0
    currentPage.value = 1
  } else if (newTableData) {
    // 如果没有result但有tableData，使用tableData的长度
    totalRecords.value = newTableData.length || 0
    currentPage.value = 1
  }
  
  // 当筛选数据变化时，更新总记录数为筛选后的数量
  if (newFilteredData !== undefined) {
    totalRecords.value = newFilteredData.length
    // 如果当前页超出范围，重置到第一页
    const maxPage = Math.ceil(newFilteredData.length / pageSize.value)
    if (currentPage.value > maxPage && maxPage > 0) {
      currentPage.value = 1
    }
  }
}, { immediate: true })

// 组件卸载时清理
onUnmounted(() => {
  // 清理工作
})
</script>

<style lang="scss" scoped>
.result-container {
  .result-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 12px;
    
    .result-actions {
      display: flex;
      gap: 8px;
    }
  }
  
  .query-result {
    .filter-section {
      display: flex;
      align-items: center;
      gap: 12px;
      margin-bottom: 12px;
      
      .filter-info {
        color: var(--el-text-color-secondary);
        font-size: 14px;
      }
    }
    
    .result-info {
      margin-bottom: 12px;
      color: var(--el-text-color-regular);
      
      .page-info {
        color: var(--el-text-color-secondary);
      }
    }
    
    .scroll-x-wrapper {
      overflow-x: auto;
      
      .el-table {
        .cell-content {
          display: flex;
          align-items: center;
          justify-content: space-between;
          
          .copy-btn {
            opacity: 0;
            transition: opacity 0.2s;
          }
          
          &:hover .copy-btn {
            opacity: 1;
          }
        }
      }
    }
    
    .pagination-wrapper {
      margin-top: 12px;
      display: flex;
      justify-content: center;
    }
  }
  
  .execute-result {
    margin-top: 12px;
  }
  
  .edit-form,
  .add-form {
    max-height: 400px;
    overflow-y: auto;
  }
  
  .dialog-footer {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
  }
}
</style> 