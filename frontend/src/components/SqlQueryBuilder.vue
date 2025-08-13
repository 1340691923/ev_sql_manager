<!-- SQL查询构建器组件 -->
<template>
  <div class="sql-query-builder" :class="themeClass">
    <!-- 数据库和表信息 -->
    <div class="table-info">
      <el-card>
        <template #header>
          <div class="card-header">
            <el-button type="primary" link @click="togglePanel" :size="componentSize">
              <el-icon><ArrowUp v-if="!panelCollapsed" /><ArrowDown v-else /></el-icon>
              {{ panelCollapsed ? '展开' : '收起' }}
            </el-button>
            <div class="header-actions">

              <el-button type="info" @click="previewSqlMethod" :loading="previewLoading" :size="componentSize">
                <el-icon><View /></el-icon>
                预览SQL
              </el-button>
              <el-button type="primary" @click="executeQueryMethod" :loading="executing" :size="componentSize">
                <el-icon><VideoPlay /></el-icon>
                执行查询
              </el-button>
            </div>
          </div>
        </template>

        <!-- Tab导航 -->
        <el-tabs v-model="activeTab" type="card" v-show="!panelCollapsed">
          <el-tab-pane label="字段" name="fields">
            <div class="tab-content">
              <div class="fields-section">
                <div class="fields-header">
                  <el-checkbox 
                    v-model="selectAllFields" 
                    @change="handleSelectAllFields"
                    :indeterminate="isIndeterminateFields"
                  >
                    全选
                  </el-checkbox>
                  <div class="fields-header-actions">
                    <el-input
                      v-model="fieldSearchText"
                      placeholder="搜索字段..."
                      :size="componentSize"
                      style="width: 200px;"
                      clearable
                    >
                      <template #prefix>
                        <el-icon><Search /></el-icon>
                      </template>
                    </el-input>
                    <el-button 
                      type="primary" 
                      link 
                      @click="resetFields"
                      :size="componentSize"
                    >
                      重置
                    </el-button>
                  </div>
                </div>
                <div class="fields-list">
                  <el-checkbox-group v-model="selectedFields" @change="handleFieldsChange" class="fields-checkbox-group">
                    <el-checkbox 
                      v-for="col in filteredColumns" 
                      :key="col.name" 
                      :label="col.name"
                      :value="col.name"
                      class="field-checkbox"
                      size="small"
                    >
                      <span class="field-label">{{ getFieldLabel(col) }}</span>
                    </el-checkbox>
                  </el-checkbox-group>
                </div>
              </div>
            </div>
          </el-tab-pane>

          <el-tab-pane label="筛选" name="filter">
            <div class="tab-content">
              <FilterGroup
                :group="filterConditions"
                :columns="columns"
                @update:group="updateFilterConditions"
              />
            </div>
          </el-tab-pane>

          <el-tab-pane label="排序" name="sort">
            <div class="tab-content">
              <div class="sort-section">
                <div class="sort-conditions">
                  <div v-if="sortConditions.length === 0" class="no-sort">
                    <el-button
                      type="primary"
                      size="small"
                      @click="addSortCondition"
                    >
                      <el-icon><Filter /></el-icon>
                      添加排序
                    </el-button>
                  </div>

                  <div v-else class="sort-list">
                    <div
                      v-for="(condition, index) in sortConditions"
                      :key="index"
                      class="sort-item"
                    >
                      <el-select
                        v-model="condition.column"
                        placeholder="字段"
                        :size="componentSize"
                        style="width: 150px;"
                      >
                        <el-option
                          v-for="col in columns"
                          :key="col.name"
                          :label="col.name"
                          :value="col.name"
                        />
                      </el-select>

                      <el-select
                        v-model="condition.order"
                        :size="componentSize"
                        style="width: 80px;"
                      >
                        <el-option label="↑" value="ASC" />
                        <el-option label="↓" value="DESC" />
                      </el-select>

                      <el-button
                        type="danger"
                        link
                        @click="removeSortCondition(index)"
                        :size="componentSize"
                        title="删除"
                      >
                        <el-icon><Delete /></el-icon>
                      </el-button>
                    </div>

                    <el-button
                      type="primary"
                      link
                      @click="addSortCondition"
                      :size="componentSize"
                    >
                      <el-icon><Plus /></el-icon>
                      添加排序
                    </el-button>
                  </div>
                </div>
              </div>
            </div>
          </el-tab-pane>
        </el-tabs>


      </el-card>
    </div>

    <!-- SQL预览抽屉 -->
    <el-drawer
      v-model="sqlPreviewVisible"
      title="SQL预览"
      direction="rtl"
      size="50%"
      :destroy-on-close="false"
    >
      <div class="sql-preview-content">
        <div class="preview-header">
          <div class="preview-info">
            <span class="table-name">{{ database }}.{{ table }}</span>
          </div>
        </div>

        <div class="sql-section">
          <SqlEditor
            v-model:value="previewSqlData.sql"
            :read="true"
            height="200"
            :databases="[]"
          />
        </div>

        <div v-if="previewSqlData.params && previewSqlData.params.length > 0" class="params-section">
          <h4>参数列表</h4>
          <el-table :data="previewSqlData.params" border style="width: 100%">
            <el-table-column prop="index" label="序号" width="80" />
            <el-table-column prop="value" label="参数值" />
            <el-table-column prop="type" label="类型" width="100" />
          </el-table>
        </div>
      </div>
    </el-drawer>

    <!-- 查询结果 -->
    <div v-if="queryResult" class="query-result">

                <SqlResult
          :result="queryResult"
          :is-query-result="true"
          :table-data="queryResult?.data || []"
          :selected-row-ids="selectedRowIds"
          @page-change="handlePageChange"
          @save-changes="handleSaveChanges"
          @delete-row="handleDeleteRow"
          @batch-delete="handleBatchDelete"
          @add-row="handleAddRow"
          @selection-change="handleSelectionChange"
        />

    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, onUnmounted, watch, computed } from 'vue'
import { Delete, Download, CopyDocument, VideoPlay, Plus, View, Filter, ArrowUp, ArrowDown, Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { Column } from '@/types/sql'
import { executeQuery, exportData, executeUpdate, previewSql, previewUpdateSql } from '@/api/sql_query'
import FilterGroup from './FilterGroup.vue'
import SqlEditor from './SqlEditor.vue'
import SqlResult from './SqlResult.vue'
import { sdk } from '@elasticview/plugin-sdk'

const props = defineProps<{
  columns: Column[]
  database: string
  table: string
}>()

// 主题和尺寸适配
const isDark = computed(() => sdk.isDarkTheme())
const themeClass = computed(() => ({
  'dark': isDark.value
}))

// 查询条件
const filterConditions = ref({
  filterType: 'COMPOUND',
  relation: '且',
  filts: [
    {
      filterType: 'SIMPLE',
      columnName: '',
      comparator: 'eq',
      ftv: ''
    }
  ]
})

// 字段选择相关状态
const selectedFields = ref<string[]>([])
const selectAllFields = ref(true)
const isIndeterminateFields = ref(false)
const fieldSearchText = ref('')

// 筛选后的字段列表
const filteredColumns = computed(() => {
  if (!fieldSearchText.value.trim()) {
    return props.columns
  }
  
  const searchText = fieldSearchText.value.toLowerCase()
  return props.columns.filter(col => {
    const name = col.name.toLowerCase()
    const comment = (col.comment || '').toLowerCase()
    return name.includes(searchText) || comment.includes(searchText)
  })
})

// 排序条件
const sortConditions = ref<Array<{ column: string; order: string }>>([])

// 查询结果
const queryResult = ref<any>(null)

// 分页参数
const currentPage = ref(1)
const pageSize = ref(20)

// 选择状态管理
const selectedRowIds = ref<Set<any>>(new Set())
const isUpdatingSelection = ref(false)
const currentPageData = ref<any[]>([])

// 执行状态
const executing = ref(false)

// 组件尺寸
const componentSize = ref('default')

// 激活的标签页
const activeTab = ref('filter')

// 面板展开收起状态
const panelCollapsed = ref(false)

// 生成SQL
const generatedSql = ref('')

// 预览SQL相关
const sqlPreviewVisible = ref(false)
const previewSqlData = ref<{
  sql: string
  params: Array<{ index: number; value: any; type: string }>
} | null>(null)
const previewLoading = ref(false)

// 复制内容到剪贴板
const copyContent = async (content: string) => {
  try {
    await navigator.clipboard.writeText(content)
    ElMessage.success('复制成功')
  } catch (err) {
    ElMessage.error('复制失败')
  }
}

// 执行查询
const handleQuery = async (page = 1, size = 20) => {
  executing.value = true
  try {
    console.log('Executing query with params:', {
      database: props.database,
      table: props.table,
      filter: filterConditions.value,
      sorts: sortConditions.value,
      fields: selectedFields.value,
      page: page,
      pageSize: size
    })

    const result = await executeQuery({
      database: props.database,
      table: props.table,
      filter: filterConditions.value,
      sorts: sortConditions.value,
      fields: selectedFields.value,
      page: page,
      pageSize: size
    })

    console.log('Query result:', result)
    console.log('Result type:', typeof result)
    console.log('Result structure:', JSON.stringify(result, null, 2))

    // 检查返回结果的结构
    if (result && result.code === 0 && result.data) {
      // 转换数据格式以匹配SqlResult组件期望的结构
      const apiData = result.data
      queryResult.value = {
        columns: apiData.cols || [],
        data: apiData.data || [],
        count: apiData.total || 0
      }
      // 更新当前页面数据
      currentPageData.value = apiData.data || []
      console.log('Query result converted to:', queryResult.value)
      console.log('当前选择状态:', Array.from(selectedRowIds.value))
    } else {
      console.error('Invalid result structure:', result)
      ElMessage.error('查询返回数据格式错误')
    }

    ElMessage.success('查询执行成功')
  } catch (error: any) {
    console.error('Query execution error:', error)
    ElMessage.error('查询执行失败：' + (error.message || '未知错误'))
  } finally {
    executing.value = false
  }
}

// 执行查询（新方法）
const executeQueryMethod = async () => {
  await handleQuery(currentPage.value, pageSize.value)
}

// 导出数据
const handleExport = async () => {
  if (!queryResult.value || !queryResult.value.data || queryResult.value.data.length === 0) {
    ElMessage.warning('没有数据可导出')
    return
  }

  try {
    await exportData({
      database: props.database,
      table: props.table,
      filter: filterConditions.value,
      sorts: sortConditions.value
    })
    ElMessage.success('导出成功')
  } catch (error: any) {
    ElMessage.error('导出失败：' + (error.message || '未知错误'))
  }
}

// 新增排序条件
const addSortCondition = () => {
  sortConditions.value.push({
    column: '',
    order: 'ASC'
  })
}

// 移除排序条件
const removeSortCondition = (index: number) => {
  sortConditions.value.splice(index, 1)
}

// 切换面板展开收起状态
const togglePanel = () => {
  console.log('togglePanel called, current state:', panelCollapsed.value)
  panelCollapsed.value = !panelCollapsed.value
  console.log('togglePanel new state:', panelCollapsed.value)
}

// 更新筛选条件
const updateFilterConditions = (newConditions: any) => {
  filterConditions.value = newConditions
  updateSql()
}

// 更新SQL
const updateSql = () => {
  // 使用选中的字段，如果没有选中任何字段则使用所有字段
  const fields = selectedFields.value.length > 0 ? selectedFields.value.join(', ') : '*'
  let sql = `SELECT ${fields} FROM ${props.database}.${props.table}`

  // 添加WHERE条件
  if (filterConditions.value.filts && filterConditions.value.filts.length > 0) {
    sql += ' WHERE ' + buildWhereClause(filterConditions.value)
  }

  // 添加ORDER BY
  if (sortConditions.value && sortConditions.value.length > 0) {
    const validSorts = sortConditions.value.filter(s => s.column && s.order)
    if (validSorts.length > 0) {
      sql += ' ORDER BY ' + validSorts.map(s => `${s.column} ${s.order}`).join(', ')
    }
  }

  generatedSql.value = sql
}

// 构建WHERE子句
const buildWhereClause = (conditionGroup: any): string => {
  if (conditionGroup.filterType === 'SIMPLE') {
    const { columnName, comparator, ftv } = conditionGroup
    
    // 处理不同的操作符
    switch (comparator) {
      case 'eq':
        return `${columnName} = '${ftv}'`
      case 'neq':
        return `${columnName} != '${ftv}'`
      case 'gt':
        return `${columnName} > '${ftv}'`
      case 'gte':
        return `${columnName} >= '${ftv}'`
      case 'lt':
        return `${columnName} < '${ftv}'`
      case 'lte':
        return `${columnName} <= '${ftv}'`
      case 'like':
        return `${columnName} LIKE '%${ftv}%'`
      case 'likeStart':
        return `${columnName} LIKE '${ftv}%'`
      case 'likeEnd':
        return `${columnName} LIKE '%${ftv}'`
      case 'in':
        // 处理包含操作符，ftv应该是数组
        if (Array.isArray(ftv) && ftv.length > 0) {
          const values = ftv.map(v => `'${v}'`).join(',')
          return `${columnName} IN (${values})`
        } else {
          return '1=0' // 如果没有值，返回永远为假的条件
        }
      case 'isNull':
        return `${columnName} IS NULL`
      case 'isNotNull':
        return `${columnName} IS NOT NULL`
      case 'range':
        // 处理范围操作符，ftv应该是数组 [min, max]
        if (Array.isArray(ftv) && ftv.length === 2) {
          const [min, max] = ftv
          let condition = ''
          if (min) condition += `${columnName} >= '${min}'`
          if (max) {
            if (condition) condition += ' AND '
            condition += `${columnName} <= '${max}'`
          }
          return condition || '1=1'
        } else {
          return '1=1' // 如果没有范围值，返回永远为真的条件
        }
      case 'datetime':
        // 处理时间范围操作符，ftv应该是数组 [start, end]
        if (Array.isArray(ftv) && ftv.length === 2) {
          const [start, end] = ftv
          let condition = ''
          if (start) condition += `${columnName} >= '${start}'`
          if (end) {
            if (condition) condition += ' AND '
            condition += `${columnName} <= '${end}'`
          }
          return condition || '1=1'
        } else {
          return '1=1' // 如果没有时间范围值，返回永远为真的条件
        }
      default:
        return `${columnName} ${comparator} '${ftv}'`
    }
  } else if (conditionGroup.filterType === 'COMPOUND') {
    const conditions = conditionGroup.filts.map((filt: any) => buildWhereClause(filt))
    return conditions.join(` ${conditionGroup.relation === '且' ? 'AND' : 'OR'} `)
  }
  return ''
}

// 预览SQL
const previewSqlMethod = async () => {
  previewLoading.value = true
  try {
    const response = await previewSql({
      database: props.database,
      table: props.table,
      filter: filterConditions.value,
      sorts: sortConditions.value,
      fields: selectedFields.value
    })

    if (response && response.code === 0 && response.data) {
      previewSqlData.value = response.data
      sqlPreviewVisible.value = true
      ElMessage.success('SQL预览生成成功')
    } else {
      ElMessage.error(response?.msg || 'SQL预览生成失败')
    }
  } catch (error: any) {
    ElMessage.error('预览失败：' + (error.message || '未知错误'))
  } finally {
    previewLoading.value = false
  }
}





// 处理分页变化
const handlePageChange = async (payload: { page: number; pageSize: number }) => {
  currentPage.value = payload.page
  pageSize.value = payload.pageSize
  await handleQuery(payload.page, payload.pageSize)
}

// 处理保存变更
const handleSaveChanges = async (changes: any[]) => {
  try {
    for (const change of changes) {
      const { id, changes: fieldChanges } = change

      // 构建UPDATE SQL
      const setClause = Object.keys(fieldChanges)
        .map(key => `${key} = ?`)
        .join(', ')

      const sql = `UPDATE ${props.database}.${props.table} SET ${setClause} WHERE id = ?`
      const params = [...Object.values(fieldChanges), id]

      // 执行更新
      await executeUpdate({
        database: props.database,
        table: props.table,
        sql,
        params
      })
    }

    ElMessage.success('数据保存成功')

    // 重新查询数据以获取最新结果
    await handleQuery(currentPage.value, pageSize.value)
  } catch (error: any) {
    ElMessage.error('保存失败：' + (error.message || '未知错误'))
    throw error
  }
}

// 处理删除行
const handleDeleteRow = async (row: any) => {
  try {
    // 获取ID值（支持id和ID两种字段名）
    const idValue = row.id || row.ID
    if (!idValue) {
      ElMessage.error('无法获取记录ID，删除操作失败')
      return
    }

    // 构建DELETE SQL
    const sql = `DELETE FROM ${props.database}.${props.table} WHERE id = ?`
    const params = [idValue]

    // 执行删除
    await executeUpdate({
      database: props.database,
      table: props.table,
      sql,
      params
    })

    ElMessage.success('删除成功')

    // 从选择状态中移除已删除的记录ID
    selectedRowIds.value.delete(idValue)
    console.log('删除后剩余选择状态:', Array.from(selectedRowIds.value))

    // 重新查询数据以获取最新结果
    await handleQuery(currentPage.value, pageSize.value)
  } catch (error: any) {
    ElMessage.error('删除失败：' + (error.message || '未知错误'))
    throw error
  }
}

// 处理批量删除
const handleBatchDelete = async (rows: any[]) => {
  try {
    // 构建批量DELETE SQL
    const idValues = rows.map(row => row.id || row.ID).filter(Boolean)
    if (idValues.length === 0) {
      ElMessage.error('无法获取记录ID，批量删除操作失败')
      return
    }

    // 构建IN条件的SQL
    const placeholders = idValues.map(() => '?').join(',')
    const sql = `DELETE FROM ${props.database}.${props.table} WHERE id IN (${placeholders})`
    const params = idValues

    // 执行批量删除
    await executeUpdate({
      database: props.database,
      table: props.table,
      sql,
      params
    })

    ElMessage.success(`批量删除 ${rows.length} 条记录成功`)

    // 从选择状态中移除已删除的记录ID
    idValues.forEach(id => {
      selectedRowIds.value.delete(id)
    })
    console.log('删除后剩余选择状态:', Array.from(selectedRowIds.value))

    // 重新查询数据以获取最新结果
    await handleQuery(currentPage.value, pageSize.value)
  } catch (error: any) {
    ElMessage.error('批量删除失败：' + (error.message || '未知错误'))
    throw error
  }
}

// 处理选择变化
const handleSelectionChange = (selection: any[]) => {
  console.log('SqlQueryBuilder - handleSelectionChange 被调用:', selection.length, '条记录')
  console.log('SqlQueryBuilder - 当前选择状态:', Array.from(selectedRowIds.value))
  
  // 如果正在更新选择状态，跳过处理
  if (isUpdatingSelection.value) {
    console.log('SqlQueryBuilder - 正在更新选择状态，跳过选择变化处理')
    return
  }
  
  // 检查是否是全选操作
  const isSelectAll = selection.length === currentPageData.value.length && selection.length > 0
  const isClearAll = selection.length === 0 && selectedRowIds.value.size > 0
  
  console.log('SqlQueryBuilder - 是否全选操作:', isSelectAll)
  console.log('SqlQueryBuilder - 是否取消全选操作:', isClearAll)
  
  // 设置更新标志
  isUpdatingSelection.value = true
  
  if (isSelectAll) {
    // 全选操作：添加当前页面所有行的ID，但不清空之前的选择
    currentPageData.value.forEach(row => {
      const id = row.id || row.ID
      if (id) {
        selectedRowIds.value.add(id)
      }
    })
    console.log('SqlQueryBuilder - 全选操作完成，选择状态:', Array.from(selectedRowIds.value))
  } else if (isClearAll) {
    // 取消全选操作：只清空当前页面的选择状态
    currentPageData.value.forEach(row => {
      const id = row.id || row.ID
      if (id) {
        selectedRowIds.value.delete(id)
      }
    })
    console.log('SqlQueryBuilder - 取消全选操作完成，选择状态:', Array.from(selectedRowIds.value))
  } else {
    // 普通选择操作：更新选择状态
    // 先清空当前页面的选择状态
    currentPageData.value.forEach(row => {
      const id = row.id || row.ID
      if (id) {
        selectedRowIds.value.delete(id)
      }
    })
    // 再添加新选择的行
    selection.forEach(row => {
      const id = row.id || row.ID
      if (id) {
        selectedRowIds.value.add(id)
      }
    })
    console.log('SqlQueryBuilder - 普通选择操作完成，选择状态:', Array.from(selectedRowIds.value))
  }
  
  console.log('SqlQueryBuilder - 选择的行数据:', selection.map(row => ({ id: row.id || row.ID, label: row.name || row.label })))
  
  // 清除更新标志
  isUpdatingSelection.value = false
}

// 处理新增行
const handleAddRow = async (data: any) => {
  try {
    // 过滤掉空值和ID字段
    const insertData = Object.entries(data).reduce((acc, [key, value]) => {
      if (value !== '' && value !== null && value !== undefined && key.toLowerCase() !== 'id') {
        acc[key] = value
      }
      return acc
    }, {} as Record<string, any>)

    if (Object.keys(insertData).length === 0) {
      ElMessage.error('请至少填写一个字段')
      return
    }

    // 构建INSERT SQL
    const columns = Object.keys(insertData)
    const values = Object.values(insertData)
    const placeholders = values.map(() => '?').join(',')
    const sql = `INSERT INTO ${props.database}.${props.table} (${columns.join(',')}) VALUES (${placeholders})`

    // 执行新增
    await executeUpdate({
      database: props.database,
      table: props.table,
      sql,
      params: values
    })

    ElMessage.success('新增数据成功')

    // 重新查询数据以获取最新结果
    await handleQuery(currentPage.value, pageSize.value)
  } catch (error: any) {
    ElMessage.error('新增失败：' + (error.message || '未知错误'))
    throw error
  }
}

// 监听排序条件变化，更新SQL
watch(sortConditions, () => {
  updateSql()
}, { deep: true })

// 监听字段选择变化，更新SQL
watch(selectedFields, () => {
  updateSql()
}, { deep: true })

// 监听筛选文本变化，更新全选状态
watch(fieldSearchText, () => {
  updateIndeterminateState()
})

// 监听数据库或表变化，清空筛选和排序条件
watch([
  () => props.database,
  () => props.table
], () => {
  filterConditions.value = {
    filterType: 'COMPOUND',
    relation: '且',
    filts: []
  }
  sortConditions.value = []
  queryResult.value = null
  generatedSql.value = ''
  currentPage.value = 1 // 重置分页
  
  // 清空选择状态
  selectedRowIds.value.clear()
  console.log('SqlQueryBuilder - 数据库或表变化，已清空选择状态')
})

// 初始化
onMounted(() => {
  // 初始化字段选择
  initFieldSelection()
})

// 组件卸载时的清理
onUnmounted(() => {
  // 清理查询结果
  if (queryResult.value) {
    queryResult.value = null
  }
  
  // 清理预览数据
  if (previewSqlData.value) {
    previewSqlData.value = null
  }
  
  // 重置加载状态
  if (executing) {
    executing.value = false
  }
  if (previewLoading) {
    previewLoading.value = false
  }
})

// 字段选择相关方法
const getFieldLabel = (column: Column): string => {
  if (column.comment && column.comment.trim()) {
    return `${column.name} / ${column.comment}`
  }
  return column.name
}

const handleSelectAllFields = (checked: any) => {
  if (checked) {
    // 只选中当前筛选显示的字段
    const currentFilteredFields = filteredColumns.value.map(col => col.name)
    selectedFields.value = [...new Set([...selectedFields.value, ...currentFilteredFields])]
  } else {
    // 只取消选中当前筛选显示的字段
    const currentFilteredFields = filteredColumns.value.map(col => col.name)
    selectedFields.value = selectedFields.value.filter(field => !currentFilteredFields.includes(field))
  }
  updateIndeterminateState()
}

const handleFieldsChange = () => {
  updateIndeterminateState()
}

const resetFields = () => {
  selectedFields.value = props.columns.map(col => col.name)
  selectAllFields.value = true
  isIndeterminateFields.value = false
  fieldSearchText.value = ''
}

const updateIndeterminateState = () => {
  const totalFields = props.columns.length
  const selectedCount = selectedFields.value.length
  
  // 如果有筛选文本，只考虑筛选后的字段
  if (fieldSearchText.value.trim()) {
    const filteredFields = filteredColumns.value.map(col => col.name)
    const selectedFilteredCount = selectedFields.value.filter(field => 
      filteredFields.includes(field)
    ).length
    
    if (selectedFilteredCount === 0) {
      selectAllFields.value = false
      isIndeterminateFields.value = false
    } else if (selectedFilteredCount === filteredFields.length) {
      selectAllFields.value = true
      isIndeterminateFields.value = false
    } else {
      selectAllFields.value = false
      isIndeterminateFields.value = true
    }
  } else {
    // 没有筛选文本时，考虑所有字段
    if (selectedCount === 0) {
      selectAllFields.value = false
      isIndeterminateFields.value = false
    } else if (selectedCount === totalFields) {
      selectAllFields.value = true
      isIndeterminateFields.value = false
    } else {
      selectAllFields.value = false
      isIndeterminateFields.value = true
    }
  }
}

// 初始化字段选择
const initFieldSelection = () => {
  selectedFields.value = props.columns.map(col => col.name)
  selectAllFields.value = true
  isIndeterminateFields.value = false
}

// 暴露方法给父组件
defineExpose({
  executeQueryMethod,
  selectedRowIds
})
</script>

<style scoped>
.sql-query-builder {
  height: 100%;
  display: flex;
  flex-direction: column;
  gap: 20px;
  background: linear-gradient(135deg, var(--el-bg-color-page) 0%, var(--el-bg-color) 100%);
  padding: 20px;
  border-radius: 12px;
}

.table-info,
.query-result {
  flex-shrink: 0;
}

.query-result {
  flex: 1;
  min-height: 0;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 20px;
  border-radius: 8px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.card-header span {
  font-weight: 600;
  color: var(--el-text-color-primary);
  font-size: 16px;
}

.header-actions {
  display: flex;
  gap: 12px;
  align-items: center;
}

.header-actions .el-button {
  border-radius: 8px;
  font-weight: 500;
  transition: all 0.3s ease;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.header-actions .el-button:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.15);
}

.collapsed-info {
  padding: 20px;
  text-align: center;
  border-top: 1px solid var(--el-border-color-light);
  background: var(--el-fill-color-light);
  border-radius: 0 0 8px 8px;
}

.tab-content {
  padding: 20px;
  background: var(--el-bg-color-page);
  border-radius: 12px;
  margin: 16px 0;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.08);
  border: 1px solid var(--el-border-color-lighter);
}

.sort-section {
  margin-bottom: 20px;
}

.sort-header {
  margin-bottom: 20px;
  padding: 16px 20px;
  background: linear-gradient(135deg, var(--el-color-success-light-9) 0%, var(--el-color-success-light-8) 100%);
  border-radius: 10px;
  border: 1px solid var(--el-color-success-light-7);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.sort-header h4 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--el-color-success);
  display: flex;
  align-items: center;
  gap: 8px;
}

.sort-header h4::before {
  content: '';
  width: 4px;
  height: 20px;
  background: var(--el-color-success);
  border-radius: 2px;
}

.initial-add-section {
  display: flex;
  justify-content: center;
  align-items: center;
  padding: 40px 0;
}

.initial-add-btn {
  background: linear-gradient(135deg, #409eff, #66b1ff);
  border: none;
  color: white;
  border-radius: 8px;
  font-weight: 500;
  box-shadow: 0 4px 8px rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
  padding: 12px 24px;
}

.initial-add-btn:hover {
  background: linear-gradient(135deg, #337ecc, #5aa0f0);
  transform: translateY(-2px);
  box-shadow: 0 6px 12px rgba(0, 0, 0, 0.15);
}



.sort-conditions {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.no-sort {
  display: flex;
  justify-content: center;
  padding: 16px 0;
}

.sort-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.sort-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px 20px;
  background: linear-gradient(135deg, var(--el-bg-color) 0%, var(--el-fill-color-light) 100%);
  border-radius: 10px;
  border: 1px solid var(--el-border-color-light);
  transition: all 0.3s ease;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
  position: relative;
  overflow: hidden;
}

.sort-item::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  width: 4px;
  height: 100%;
  background: linear-gradient(135deg, var(--el-color-primary) 0%, var(--el-color-success) 100%);
  border-radius: 0 2px 2px 0;
}

.sort-item:hover {
  background: linear-gradient(135deg, var(--el-fill-color-light) 0%, var(--el-fill-color) 100%);
  border-color: var(--el-color-primary-light-7);
  transform: translateY(-2px);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.1);
}

.sort-item .el-select {
  flex-shrink: 0;
}

.sort-item .el-select :deep(.el-input__wrapper) {
  border-radius: 4px;
  transition: all 0.2s ease;
}

.sort-item .el-button {
  flex-shrink: 0;
  padding: 4px;
  border-radius: 4px;
  transition: all 0.2s ease;
}

.result-actions {
  display: flex;
  align-items: center;
  gap: 16px;
}

.result-info {
  font-size: 14px;
  color: var(--el-text-color-regular);
  background-color: var(--el-fill-color-light);
  padding: 4px 12px;
  border-radius: 4px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .sort-item {
    flex-direction: column;
    align-items: stretch;
  }

  .result-actions {
    flex-direction: column;
    align-items: stretch;
    gap: 8px;
  }
}

/* 暗色主题适配 */
.sql-query-builder.dark .sort-item {
  background-color: var(--el-fill-color-darker);
  border-color: var(--el-border-color);
}

.sql-query-builder.dark .result-info {
  background-color: var(--el-fill-color-darker);
}

/* 字段选择样式 */
.fields-section {
  padding: 20px;
}

.fields-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  padding: 16px 20px;
  background: linear-gradient(135deg, var(--el-color-primary-light-9) 0%, var(--el-color-primary-light-8) 100%);
  border-radius: 10px;
  border: 1px solid var(--el-color-primary-light-7);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.fields-header-actions {
  display: flex;
  gap: 12px;
  align-items: center;
}

.fields-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 8px;
  padding: 16px;
  background: var(--el-bg-color-page);
  border-radius: 8px;
  border: 1px solid var(--el-border-color-light);
  width: 100%;
}

.fields-list .el-checkbox-group {
  display: contents;
  width: 100%;
}

.fields-list .el-checkbox {
  width: 100%;
  margin-right: 0;
  margin-bottom: 4px;
}

.fields-checkbox-group {
  display: contents;
  width: 100%;
}

.field-checkbox {
  width: 100%;
  margin-right: 0;
  margin-bottom: 4px;
  padding: 6px 10px;
  border-radius: 4px;
  background: var(--el-fill-color-light);
  border: 1px solid var(--el-border-color-lighter);
  transition: all 0.3s ease;
  font-size: 13px;
}

.field-checkbox:hover {
  background: var(--el-fill-color);
  border-color: var(--el-color-primary-light-7);
}

.field-checkbox.is-checked {
  background: var(--el-color-primary-light-9);
  border-color: var(--el-color-primary);
}

.field-checkbox :deep(.el-checkbox__label) {
  font-size: 13px;
  line-height: 1.4;
}

.field-checkbox :deep(.el-checkbox__input) {
  margin-right: 6px;
}

.field-label {
  font-size: 13px;
  color: var(--el-text-color-regular);
  margin-left: 4px;
  word-break: break-word;
}

/* 暗色主题适配 */
.sql-query-builder.dark .fields-header {
  background: linear-gradient(135deg, var(--el-color-primary-dark-2) 0%, var(--el-color-primary-dark-1) 100%);
  border-color: var(--el-color-primary);
}

.sql-query-builder.dark .fields-list {
  background-color: var(--el-fill-color-darker);
  border-color: var(--el-border-color);
}

.sql-query-builder.dark .field-checkbox {
  background: var(--el-fill-color-darker);
  border-color: var(--el-border-color);
}

.sql-query-builder.dark .field-checkbox:hover {
  background: var(--el-fill-color-dark);
  border-color: var(--el-color-primary);
}

.sql-query-builder.dark .field-checkbox.is-checked {
  background: var(--el-color-primary-dark-2);
  border-color: var(--el-color-primary);
}
</style>
