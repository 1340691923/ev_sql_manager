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
        <el-button 
          v-if="hasIdColumn" 
          type="primary" 
          size="small" 
          @click="handleSelectAll"
        >
          <el-icon><Check /></el-icon>
          {{ isCurrentPageAllSelected ? '取消全选' : '全选' }}
        </el-button>
        <el-button 
          v-if="hasIdColumn && selectedRowIds.size > 0" 
          type="danger" 
          size="small" 
          @click="handleBatchDelete"
          :loading="batchDeleting"
        >
          <el-icon><Delete /></el-icon>
          批量删除 ({{ selectedRowIds.size }})
        </el-button>
        <el-button 
          v-if="hasIdColumn" 
          type="success" 
          size="small" 
          @click="handleAdd"
        >
          <el-icon><Plus /></el-icon>
          新增
        </el-button>
      </div>
    </div>
    
        <!-- 查询结果表格 -->
    <div v-if="isQueryResult" class="query-result">
      <div class="result-info">
        共 {{ (result as QueryResult)?.count || 0 }} 条记录
        <span v-if="totalPages > 1" class="page-info">
          （第 {{ currentPage }} 页，共 {{ totalPages }} 页）
        </span>
      </div>
      <div class="scroll-x-wrapper">
        <el-table 
          ref="tableRef"
          :data="tableData" 
          border 
          style="width: max-content; min-width: 100%;" 
          max-height="400" 
          :row-key="getRowKey"
          @cell-dblclick="handleCellDblClick"
          @selection-change="handleSelectionChange"
        >
          <!-- 选择列 -->
          <el-table-column
            v-if="hasIdColumn"
            type="selection"
            width="55"
            fixed="left"
            align="center"
          />
          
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
                <span>{{ formatCellValue(scope.row[column]) }}</span>
                <el-button
                  class="copy-btn"
                  size="small"
                  text
                  @click="copyContent(formatCellValue(scope.row[column]))"
                >
                  <el-icon><CopyDocument /></el-icon>
                </el-button>
              </div>
            </template>
          </el-table-column>
          
          <!-- 操作列 - 仅在存在ID列时显示 -->
          <el-table-column
            v-if="hasIdColumn"
            label="操作"
            width="120"
            fixed="right"
            align="center"
          >
            <template #default="scope">
              <el-button
                type="danger"
                size="small"
                @click="handleDelete(scope.row)"
                :loading="deletingRows.has(scope.row.id || scope.row.ID)"
              >
                <el-icon><Delete /></el-icon>
                删除
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
      
      <!-- 分页组件 -->
      <div v-if="totalPages > 1" class="pagination-wrapper">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[20, 50, 100, 200]"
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

    <!-- 新增对话框 -->
    <el-dialog
      v-model="addDialogVisible"
      title="新增数据"
      width="70%"
      :close-on-click-modal="false"
    >
      <div class="add-form">
        <el-form :model="addForm" label-width="150px">
          <el-form-item
            v-for="column in (result as QueryResult)?.columns || []"
            :key="column"
            :label="column"
            :required="column.toLowerCase() === 'id' ? false : true"
          >
            <el-input
              v-if="!shouldUseTextarea(addForm[column])"
              v-model="addForm[column]"
              :disabled="column.toLowerCase() === 'id'"
              :placeholder="`请输入${column}`"
            />
            <el-input
              v-else
              v-model="addForm[column]"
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
          <el-button @click="addDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="confirmAdd" :loading="adding">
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
import { Download, Check, Delete, Plus, CopyDocument } from '@element-plus/icons-vue'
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
  selectedRowIds?: Set<any>
}>()

const emit = defineEmits<{
  (e: 'cell-dblclick', content: any): void
  (e: 'page-change', payload: { page: number; pageSize: number }): void
  (e: 'save-changes', changes: any[]): void
  (e: 'delete-row', row: any): void
  (e: 'batch-delete', rows: any[]): void
  (e: 'add-row', data: any): void
  (e: 'selection-change', selection: any[]): void
}>()

// 分页相关状态
const currentPage = ref(1)
const pageSize = ref(20) // 默认20条为一页

// 表格引用
const tableRef = ref()

// 编辑相关状态
const editDialogVisible = ref(false)
const editForm = ref<Record<string, any>>({})
const originalRow = ref<any>(null)
const currentRowIndex = ref(-1)
const saving = ref(false)
const changes = ref<any[]>([])

// 删除相关状态
const deletingRows = ref<Set<any>>(new Set())

// 批量操作相关状态
const selectedRows = ref<any[]>([])
const internalSelectedRowIds = ref<Set<any>>(new Set()) // 内部选择状态
const batchDeleting = ref(false)
const isUpdatingSelection = ref(false) // 防止选择状态更新时的循环触发

// 使用外部传入的选择状态或内部状态
const selectedRowIds = computed(() => {
  return props.selectedRowIds || internalSelectedRowIds.value
})

// 新增相关状态
const addDialogVisible = ref(false)
const addForm = ref<Record<string, any>>({})
const adding = ref(false)

// 检查是否有ID列
const hasIdColumn = computed(() => {
  if (!props.isQueryResult || !props.result) return false
  const columns = (props.result as QueryResult)?.columns || []
  return columns.some((col: string) => col.toLowerCase() === 'id')
})

// 检查是否有变更
const hasChanges = computed(() => {
  return changes.value.length > 0
})

// 获取当前页面的选择状态
const currentPageSelection = computed(() => {
  return selectedRows.value || []
})

// 判断是否应该使用文本域
const shouldUseTextarea = (value: any) => {
  if (!value) return false
  const strValue = String(value)
  return strValue.length > 30
}

// 计算总记录数
const totalRecords = computed(() => {
  if (!props.isQueryResult || !props.result) return 0
  const count = (props.result as QueryResult)?.count || 0
  console.log('SqlResult - totalRecords computed:', count)
  console.log('SqlResult - props.result:', props.result)
  return count
})

// 计算总页数
const totalPages = computed(() => {
  const pages = Math.ceil(totalRecords.value / pageSize.value)
  console.log('SqlResult - totalPages computed:', pages, 'totalRecords:', totalRecords.value, 'pageSize:', pageSize.value)
  return pages
})

// 计算当前页面是否全选
const isCurrentPageAllSelected = computed(() => {
  if (!props.tableData || props.tableData.length === 0) return false
  return props.tableData.every(row => {
    const id = row.id || row.ID
    return id && selectedRowIds.value.has(id)
  })
})

// 处理页码变化 - 触发SQL分页查询
const handleCurrentChange = (page: number) => {
  currentPage.value = page
  // 触发父组件的分页查询事件
  emit('page-change', {
    page: page,
    pageSize: pageSize.value
  })
}

// 处理每页条数变化 - 触发SQL分页查询
const handleSizeChange = (size: number) => {
  pageSize.value = size
  currentPage.value = 1 // 重置到第一页
  // 触发父组件的分页查询事件
  emit('page-change', {
    page: 1,
    pageSize: size
  })
}

// 导出数据
const handleExport = () => {
  if (!props.isQueryResult || !props.result) {
    return
  }

  const result = props.result as QueryResult
  const csvData = Papa.unparse({
    fields: result.columns,
    data: props.tableData // 导出所有数据，不是当前页
  })

  const blob = new Blob([csvData], { type: 'text/csv;charset=utf-8;' })
  const timestamp = new Date().toISOString().replace(/[:.]/g, '-')
  saveAs(blob, `sql-export-${timestamp}.csv`)
}

// 复制单元格内容
// 格式化单元格值
const formatCellValue = (value: any): string => {
  if (value === null || value === undefined) {
    return ''
  }
  
  // 检查是否为时间格式 (ISO 8601 格式)
  if (typeof value === 'string' && /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}/.test(value)) {
    try {
      const date = new Date(value)
      if (!isNaN(date.getTime())) {
        // 格式化为 YYYY-MM-DD HH:mm:ss
        const year = date.getFullYear()
        const month = String(date.getMonth() + 1).padStart(2, '0')
        const day = String(date.getDate()).padStart(2, '0')
        const hours = String(date.getHours()).padStart(2, '0')
        const minutes = String(date.getMinutes()).padStart(2, '0')
        const seconds = String(date.getSeconds()).padStart(2, '0')
        return `${year}-${month}-${day} ${hours}:${minutes}:${seconds}`
      }
    } catch (error) {
      // 如果解析失败，返回原值
    }
  }
  
  return String(value)
}

const copyContent = async (content: any) => {
  try {
    await navigator.clipboard.writeText(String(content))
    ElMessage.success('复制成功')
  } catch (error) {
    ElMessage.error('复制失败')
  }
}

// 双击单元格
const handleCellDblClick = (row: any, column: any) => {
  const content = row[column.property]
  emit('cell-dblclick', content)
  
  // 如果有ID列，则打开编辑对话框
  if (hasIdColumn.value) {
    openEditDialog(row)
  }
}

// 打开编辑对话框
const openEditDialog = (row: any) => {
  originalRow.value = { ...row }
  editForm.value = { ...row }
  currentRowIndex.value = props.tableData.findIndex(item => item === row)
  editDialogVisible.value = true
}

// 确认编辑
const confirmEdit = () => {
  if (!originalRow.value || currentRowIndex.value === -1) return
  
  const changedFields: Record<string, any> = {}
  let hasChanges = false
  
  // 检查哪些字段发生了变化
  Object.keys(editForm.value).forEach(key => {
    if (editForm.value[key] !== originalRow.value[key]) {
      changedFields[key] = editForm.value[key]
      hasChanges = true
    }
  })
  
  if (hasChanges) {
    // 添加到变更列表
    changes.value.push({
      id: originalRow.value.id || originalRow.value.ID,
      changes: changedFields,
      rowIndex: currentRowIndex.value
    })
    
    // 更新表格数据
    props.tableData[currentRowIndex.value] = { ...editForm.value }
    
    ElMessage.success('数据已更新，请点击保存按钮提交更改')
  }
  
  editDialogVisible.value = false
}

// 保存所有变更
const handleSave = async () => {
  if (changes.value.length === 0) return
  
  saving.value = true
  try {
    emit('save-changes', changes.value)
    changes.value = [] // 清空变更列表
    ElMessage.success('数据保存成功')
  } catch (error: any) {
    ElMessage.error('保存失败：' + (error.message || '未知错误'))
  } finally {
    saving.value = false
  }
}

// 处理删除操作
const handleDelete = async (row: any) => {
  // 获取ID值（支持id和ID两种字段名）
  const idValue = row.id || row.ID
  if (!idValue) {
    ElMessage.error('无法获取记录ID，删除操作失败')
    return
  }

  try {
    // 二次确认
    await ElMessageBox.confirm(
      `确定要删除这条记录吗？\nID: ${idValue}`,
      '确认删除',
      {
        confirmButtonText: '确定删除',
        cancelButtonText: '取消',
        type: 'warning',
        dangerouslyUseHTMLString: false
      }
    )

    // 设置删除状态
    deletingRows.value.add(idValue)

    // 触发父组件的删除事件
    emit('delete-row', row)
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('删除操作失败：' + (error.message || '未知错误'))
    }
  } finally {
    // 清除删除状态 - 添加安全检查
    if (deletingRows.value) {
      deletingRows.value.delete(idValue)
    }
  }
}

// 处理选择变化
const handleSelectionChange = (selection: any[]) => {
  // 如果正在更新选择状态，跳过处理
  if (isUpdatingSelection.value) {
    console.log('SqlResult - 正在更新选择状态，跳过处理')
    return
  }
  
  console.log('SqlResult - handleSelectionChange 被调用:', selection.length, '条记录')
  
  // 添加安全检查
  if (selectedRows.value !== undefined) {
    selectedRows.value = selection || []
  }
  
  // 更新选择状态
  const newSelectedIds = new Set<any>()
  selection.forEach(row => {
    const id = row.id || row.ID
    if (id) {
      newSelectedIds.add(id)
    }
  })
  
  console.log('SqlResult - 新的选择ID:', Array.from(newSelectedIds))
  
  // 如果使用外部状态，触发事件通知父组件
  if (props.selectedRowIds) {
    console.log('SqlResult - 使用外部状态，触发事件')
    emit('selection-change', selection)
  } else {
    // 否则更新内部状态
    console.log('SqlResult - 使用内部状态')
    internalSelectedRowIds.value = newSelectedIds
  }
}

// 处理批量删除
const handleBatchDelete = async () => {
  if (!selectedRowIds.value || selectedRowIds.value.size === 0) {
    ElMessage.warning('请先选择要删除的记录')
    return
  }

  try {
    // 二次确认
    await ElMessageBox.confirm(
      `确定要删除选中的 ${selectedRowIds.value.size} 条记录吗？\n此操作不可恢复！`,
      '确认批量删除',
      {
        confirmButtonText: '确定删除',
        cancelButtonText: '取消',
        type: 'warning',
        dangerouslyUseHTMLString: false
      }
    )

    batchDeleting.value = true

    // 获取所有选中记录的完整数据
    const allSelectedRows = Array.from(selectedRowIds.value).map(id => {
      // 从当前页面数据中查找
      const currentPageRow = props.tableData.find(row => (row.id || row.ID) === id)
      if (currentPageRow) {
        return currentPageRow
      }
      // 如果当前页面没有，创建一个包含ID的对象
      return { id: id, ID: id }
    })

    // 触发父组件的批量删除事件
    emit('batch-delete', allSelectedRows)

    ElMessage.success(`批量删除 ${selectedRowIds.value.size} 条记录成功`)
    // 清空选择
    selectedRowIds.value.clear()
    selectedRows.value = []
    // 清除表格选择状态
    if (tableRef.value) {
      tableRef.value.clearSelection()
    }
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('批量删除失败：' + (error.message || '未知错误'))
    }
  } finally {
    // 添加安全检查
    if (batchDeleting) {
      batchDeleting.value = false
    }
  }
}

// 处理新增
const handleAdd = () => {
  // 添加安全检查
  if (!props.result || !addForm.value) {
    return
  }
  
  // 初始化新增表单
  const columns = (props.result as QueryResult)?.columns || []
  addForm.value = {}
  columns.forEach(column => {
    if (column.toLowerCase() !== 'id') {
      addForm.value[column] = ''
    }
  })
  
  // 添加安全检查
  if (addDialogVisible) {
    addDialogVisible.value = true
  }
}

// 获取行的唯一键
const getRowKey = (row: any) => {
  return row.id || row.ID || row
}

// 全选/取消全选
const handleSelectAll = () => {
  if (!tableRef.value || !props.tableData) return
  
  console.log('SqlResult - handleSelectAll 被调用')
  
  if (isCurrentPageAllSelected.value) {
    // 取消全选
    console.log('SqlResult - 取消全选')
    isUpdatingSelection.value = true
    
    // 只取消当前页面的选择，保留其他页面的选择
    const currentPageIds = new Set<any>()
    props.tableData.forEach(row => {
      const id = row.id || row.ID
      if (id) {
        currentPageIds.add(id)
      }
    })
    
    if (props.selectedRowIds) {
      // 使用外部状态，从选择状态中移除当前页面的ID
      const remainingSelectedRows = props.tableData.filter(row => {
        const id = row.id || row.ID
        return id && selectedRowIds.value.has(id) && !currentPageIds.has(id)
      })
      emit('selection-change', remainingSelectedRows)
    } else {
      // 使用内部状态，从选择状态中移除当前页面的ID
      currentPageIds.forEach(id => {
        internalSelectedRowIds.value.delete(id)
      })
      selectedRows.value = []
    }
    
    tableRef.value.clearSelection()
    isUpdatingSelection.value = false
  } else {
    // 全选当前页面
    console.log('SqlResult - 全选当前页面')
    isUpdatingSelection.value = true
    
    const allRows = [...props.tableData]
    
    // 添加当前页面所有行到选择状态
    props.tableData.forEach(row => {
      const id = row.id || row.ID
      if (id) {
        tableRef.value.toggleRowSelection(row, true)
      }
    })
    
    if (props.selectedRowIds) {
      // 使用外部状态，触发事件
      // 这里需要获取当前所有选中的行，包括之前页面的选择
      const allSelectedRows = [...props.tableData] // 全选当前页面所有行
      emit('selection-change', allSelectedRows)
    } else {
      // 使用内部状态
      props.tableData.forEach(row => {
        const id = row.id || row.ID
        if (id) {
          internalSelectedRowIds.value.add(id)
        }
      })
      selectedRows.value = allRows
    }
    
    isUpdatingSelection.value = false
  }
}

// 监听表格数据变化，更新选择状态
watch(() => props.tableData, async () => {
  // 如果正在更新选择状态，跳过处理
  if (isUpdatingSelection.value) {
    console.log('SqlResult - 正在更新选择状态，跳过表格数据变化监听器')
    return
  }
  
  console.log('SqlResult - 表格数据变化监听器触发')
  console.log('SqlResult - 当前选择ID:', Array.from(selectedRowIds.value))
  
  // 等待DOM更新完成
  await nextTick()
  
  // 如果有表格引用和选中ID，则更新表格的选择状态
  if (tableRef.value && selectedRowIds.value && selectedRowIds.value.size > 0) {
    console.log('SqlResult - 开始更新表格选择状态')
    
    // 设置更新标志
    isUpdatingSelection.value = true
    
    // 清除当前选择
    tableRef.value.clearSelection()
    
    // 设置当前页面中已选中行的选择状态
    let selectedCount = 0
    props.tableData.forEach(row => {
      const id = row.id || row.ID
      if (id && selectedRowIds.value.has(id)) {
        tableRef.value.toggleRowSelection(row, true)
        selectedCount++
      }
    })
    
    // 清除更新标志
    isUpdatingSelection.value = false
    
    console.log('SqlResult - 表格选择状态更新完成，选中了', selectedCount, '行')
  } else {
    console.log('SqlResult - 没有选择状态或表格引用，跳过更新')
  }
}, { deep: true })

// 监听外部选择状态变化
watch(() => props.selectedRowIds, async () => {
  // 如果正在更新选择状态，跳过处理
  if (isUpdatingSelection.value) {
    console.log('SqlResult - 正在更新选择状态，跳过外部选择状态变化监听器')
    return
  }
  
  console.log('SqlResult - 外部选择状态变化监听器触发')
  
  // 等待DOM更新完成
  await nextTick()
  
  // 如果有表格引用和选中ID，则更新表格的选择状态
  if (tableRef.value && selectedRowIds.value && selectedRowIds.value.size > 0) {
    console.log('SqlResult - 开始更新表格选择状态（外部状态变化）')
    
    // 设置更新标志
    isUpdatingSelection.value = true
    
    // 清除当前选择
    tableRef.value.clearSelection()
    
    // 设置当前页面中已选中行的选择状态
    let selectedCount = 0
    props.tableData.forEach(row => {
      const id = row.id || row.ID
      if (id && selectedRowIds.value.has(id)) {
        tableRef.value.toggleRowSelection(row, true)
        selectedCount++
      }
    })
    
    // 清除更新标志
    isUpdatingSelection.value = false
    
    console.log('SqlResult - 表格选择状态更新完成（外部状态变化），选中了', selectedCount, '行')
  } else {
    console.log('SqlResult - 没有选择状态或表格引用，跳过更新（外部状态变化）')
  }
}, { deep: true })

// 监听表格数据变化，同步选择状态到selectedRows
watch(() => props.tableData, () => {
  // 如果正在更新选择状态，跳过处理
  if (isUpdatingSelection.value) {
    console.log('SqlResult - 正在更新选择状态，跳过selectedRows同步')
    return
  }
  
  console.log('SqlResult - 表格数据变化，当前选择ID:', Array.from(selectedRowIds.value))
  
  if (selectedRowIds.value && selectedRowIds.value.size > 0) {
    // 根据ID更新selectedRows
    const currentSelectedRows = props.tableData.filter(row => {
      const id = row.id || row.ID
      return id && selectedRowIds.value.has(id)
    })
    selectedRows.value = currentSelectedRows
    console.log('SqlResult - 同步后的selectedRows:', currentSelectedRows.length, '条记录')
  } else {
    selectedRows.value = []
    console.log('SqlResult - 没有选择状态，清空selectedRows')
  }
}, { deep: true })

// 确认新增
const confirmAdd = async () => {
  try {
    // 添加安全检查
    if (adding) {
      adding.value = true
    }

    // 触发父组件的新增事件
    emit('add-row', addForm.value || {})

    ElMessage.success('新增数据成功')
    
    // 添加安全检查
    if (addDialogVisible) {
      addDialogVisible.value = false
    }
  } catch (error: any) {
    ElMessage.error('新增失败：' + (error.message || '未知错误'))
  } finally {
    // 添加安全检查
    if (adding) {
      adding.value = false
    }
  }
}

// 组件卸载时的清理
onUnmounted(() => {
  // 清理所有状态
  if (selectedRows.value) {
    selectedRows.value = []
  }
  if (deletingRows.value) {
    deletingRows.value.clear()
  }
  if (addForm.value) {
    addForm.value = {}
  }
  if (editForm.value) {
    editForm.value = {}
  }
  
  // 重置对话框状态
  if (addDialogVisible) {
    addDialogVisible.value = false
  }
  if (editDialogVisible) {
    editDialogVisible.value = false
  }
  
  // 重置加载状态
  if (batchDeleting) {
    batchDeleting.value = false
  }
  if (adding) {
    adding.value = false
  }
  if (saving) {
    saving.value = false
  }
})
</script>

<style scoped>
.result-container {
  background: transparent;
  border: 1px solid var(--el-border-color-light);
  border-radius: 12px;
  padding: 20px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
  position: relative;
  overflow: hidden;
}

.result-container::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 3px;
  background: linear-gradient(90deg, var(--el-color-primary) 0%, var(--el-color-success) 50%, var(--el-color-warning) 100%);
}

.result-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  padding: 16px 20px;
  border-radius: 10px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  border: 1px solid var(--el-border-color-light);
}

.result-header span {
  font-weight: 600;
  color: var(--el-text-color-primary);
  font-size: 16px;
}

.result-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

.result-actions .el-button {
  border-radius: 8px;
  font-weight: 500;
  transition: all 0.3s ease;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.result-actions .el-button:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.15);
}

.result-filter {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}

.result-filter .el-input {
  width: 300px;
}

.filter-info {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  white-space: nowrap;
}

.result-info {
  margin-bottom: 16px;
  padding: 12px 16px;
  background: linear-gradient(135deg, var(--el-color-info-light-9) 0%, var(--el-color-info-light-8) 100%);
  border-radius: 8px;
  color: var(--el-color-info);
  font-weight: 500;
  border: 1px solid var(--el-color-info-light-7);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.page-info {
  color: var(--el-color-primary);
  font-weight: 600;
  margin-left: 8px;
}

.cell-content {
  display: flex;
  align-items: center;
  justify-content: space-between;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 4px;
  transition: all 0.2s ease;
}

.cell-content:hover {
  background: var(--el-fill-color-light);
}

.copy-btn {
  opacity: 0;
  transition: all 0.3s ease;
  border-radius: 4px;
  padding: 4px;
}

.cell-content:hover .copy-btn {
  opacity: 1;
  background: var(--el-color-primary-light-9);
  color: var(--el-color-primary);
}

.scroll-x-wrapper {
  overflow-x: auto;
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.08);
  border: 1px solid var(--el-border-color-light);
}

.scroll-x-wrapper :deep(.el-table) {
  border-radius: 8px;
  overflow: hidden;
}

.scroll-x-wrapper :deep(.el-table__header) {
  background: linear-gradient(135deg, var(--el-color-primary-light-9) 0%, var(--el-color-primary-light-8) 100%);
}

.scroll-x-wrapper :deep(.el-table__header th) {
  background: transparent !important;
  color: var(--el-text-color-primary);
  font-weight: 600;
  border-bottom: 2px solid var(--el-color-primary-light-7);
}

.scroll-x-wrapper :deep(.el-table__row:hover) {
  background: var(--el-fill-color-light) !important;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: center;
  padding: 16px;
  background: var(--el-fill-color-light);
  border-radius: 8px;
  border: 1px solid var(--el-border-color-light);
}

/* 编辑表单样式 */
.edit-form {
  max-height: 60vh;
  overflow-y: auto;
  padding: 20px;
}

.edit-form :deep(.el-form-item) {
  margin-bottom: 20px;
}

.edit-form :deep(.el-form-item__label) {
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.edit-form :deep(.el-input__wrapper) {
  box-shadow: 0 0 0 1px var(--el-border-color) inset;
}

.edit-form :deep(.el-textarea__inner) {
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 14px;
  line-height: 1.5;
}

/* 删除按钮样式 */
.scroll-x-wrapper :deep(.el-button--danger) {
  border-radius: 6px;
  font-weight: 500;
  transition: all 0.3s ease;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.scroll-x-wrapper :deep(.el-button--danger:hover) {
  transform: translateY(-1px);
  box-shadow: 0 4px 8px rgba(0, 0, 0, 0.15);
}

.scroll-x-wrapper :deep(.el-button--danger:active) {
  transform: translateY(0);
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.1);
}

</style> 