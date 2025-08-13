<template>
  <div class="sql-panel" :class="themeClass">
    <!-- 右键菜单 -->
    <el-popover
      v-model:visible="showContextMenu"
      :virtual-ref="virtualRef"
      virtual-triggering
      trigger="contextmenu"
      popper-class="context-menu-popover"
    >
      <template #default>
        <div class="context-menu-content">
                    <!-- 数据库节点菜单 -->
          <template v-if="currentContextTable.table === ''">
            <div class="context-menu-item" @click="handleContextMenuCommand('copyDatabase')">
              <el-icon><CopyDocument /></el-icon>
              复制数据库名
            </div>
            <el-divider style="margin: 4px 0;" />
            <div class="context-menu-item" @click="handleContextMenuCommand('exportDatabaseStructure')">
              <el-icon><Download /></el-icon>
              导出数据库表结构
              <el-icon v-if="exporting === 'databaseStructure'" class="is-loading"><Loading /></el-icon>
            </div>
            <el-divider style="margin: 4px 0;" />
            <div class="context-menu-item" @click="handleContextMenuCommand('createTable')">
              <el-icon><Plus /></el-icon>
              新增表结构
            </div>
          </template>
          
          <!-- 表节点菜单 -->
          <template v-else-if="currentContextTable.table !== '' && currentContextTable.column === ''">
            <div class="context-menu-item" @click="handleContextMenuCommand('copyTable')">
              <el-icon><CopyDocument /></el-icon>
              复制表名
            </div>
            <div class="context-menu-item" @click="handleContextMenuCommand('copyFullName')">
              <el-icon><CopyDocument /></el-icon>
              复制完整名称
            </div>
            <el-divider style="margin: 4px 0;" />
            <div class="context-menu-item" @click="handleContextMenuCommand('exportStructure')">
              <el-icon><Download /></el-icon>
              导出表结构
              <el-icon v-if="exporting === 'structure'" class="is-loading"><Loading /></el-icon>
            </div>
            <div class="context-menu-item" @click="handleContextMenuCommand('exportData')">
              <el-icon><Download /></el-icon>
              导出表数据
              <el-icon v-if="exporting === 'data'" class="is-loading"><Loading /></el-icon>
            </div>
            <div class="context-menu-item" @click="handleContextMenuCommand('exportCSV')">
              <el-icon><Download /></el-icon>
              导出表数据CSV
              <el-icon v-if="exporting === 'csv'" class="is-loading"><Loading /></el-icon>
            </div>
            <el-divider style="margin: 4px 0;" />
            <div class="context-menu-item" @click="handleContextMenuCommand('renameTable')">
              <el-icon><Edit /></el-icon>
              修改表名
            </div> 
            <div class="context-menu-item" @click="handleContextMenuCommand('editStructure')">
              <el-icon><Edit /></el-icon>
              编辑表结构
            </div>
            <el-divider style="margin: 4px 0;" />
            <div class="context-menu-item" @click="handleContextMenuCommand('deleteTable')">
              <el-icon><Delete /></el-icon>
              删除表
            </div>
            <div class="context-menu-item" @click="handleContextMenuCommand('truncateTable')">
              <el-icon><Delete /></el-icon>
              清空表
            </div>
            <el-divider style="margin: 4px 0;" />
            <div class="context-menu-item" @click="handleContextMenuCommand('copyTableStructure')">
              <el-icon><CopyDocument /></el-icon>
              复制表结构
            </div>
            <div class="context-menu-item" @click="handleContextMenuCommand('copyTableStructureAndData')">
              <el-icon><CopyDocument /></el-icon>
              复制表结构与数据
            </div>
            <el-divider style="margin: 4px 0;" />
            <div class="context-menu-item" @click="handleContextMenuCommand('showTableInfo')">
              <el-icon><InfoFilled /></el-icon>
              对象信息
            </div>
          </template>
          
          <!-- 字段节点菜单 -->
          <template v-else-if="currentContextTable.column !== ''">
            <div class="context-menu-item" @click="handleContextMenuCommand('copyColumn')">
              <el-icon><CopyDocument /></el-icon>
              复制字段名
            </div>
            <div class="context-menu-item" @click="handleContextMenuCommand('copyColumnFullName')">
              <el-icon><CopyDocument /></el-icon>
              复制完整字段名
            </div>
          </template>
        </div>
      </template>
    </el-popover>

    <!-- 左侧数据库树 -->
    <div class="left-panel" :class="{ 'collapsed': leftPanelCollapsed }">
      <div class="panel-header">
        <div class="header-title">
          <el-icon><Document /></el-icon>
          <h3>SQL面板</h3>
        </div>
        </div>
      <div class="tree-filter" v-show="!leftPanelCollapsed">
          <div class="search-container">
            <el-input
              v-model="treeFilterText"
              placeholder="输入关键词搜索..."
              :size="componentSize"
              clearable
              @keyup="handleKeyup"
              style="width: 100%;"
            >
              <template #prefix>
                <el-icon><Search /></el-icon>
              </template>
            </el-input>
            <el-button 
              type="primary" 
              :size="componentSize"
              @click="handleSearch"
              :loading="searching"
              class="search-button"
            >
              <el-icon><Search /></el-icon>
              搜索
            </el-button>
          </div>
        <div class="filter-actions">
          <el-button type="primary" link @click="openDatabaseDesigner" :size="componentSize">
            <el-icon><Plus /></el-icon>新建
          </el-button>
          <el-button type="primary" link @click="refreshDatabases" :size="componentSize">
            <el-icon><Refresh /></el-icon>刷新
          </el-button>
          <el-button v-if="isFiltering" type="warning" link @click="clearFilter" :size="componentSize">
            <el-icon><Close /></el-icon>清除筛选
          </el-button>
        </div>
      </div>
      <div class="tree-container">
        <div v-if="treeLoading" class="tree-loading">
          <el-skeleton :rows="10" animated />
        </div>
        <div v-else-if="isFiltering && filteredTreeData.length === 0" class="filter-no-results">
          <el-empty description="没有找到匹配的节点" />
        </div>
        <el-tree
          v-else
          ref="treeRef"
          :key="`${treeKey}-${isFiltering ? 'filter' : 'normal'}`"
          :props="{ label: 'label', children: 'children', isLeaf: 'isLeaf' }"
          node-key="id"
          :expand-on-click-node="true"
          :lazy="!isFiltering"
          :load="isFiltering ? undefined : loadNode"
          :data="isFiltering ? filteredTreeData : undefined"
          :show-expand-icon="showExpandIcon"
          :default-expand-all="isFiltering"
          highlight-current
          @node-click="handleNodeClick"
        >
          <template #default="{ node, data }">
                          <div class="tree-node"
              :class="{
                'is-database': data.type === 'database',
                'is-table': data.type === 'table',
                'is-column': data.type === 'column',
                'is-highlighted': isNodeHighlighted(data.id)
              }"
              @dblclick.stop="handleNodeDblClick(data, node)"
              @contextmenu.prevent="handleTreeNodeContextMenu($event, data)"
            >
              <div class="node-content">
                <el-icon v-if="data.type === 'database'"><Folder /></el-icon>
                <el-icon v-else-if="data.type === 'table'"><Document /></el-icon>
                <el-icon v-else-if="data.type === 'column'"><Grid /></el-icon>
                <span class="node-label">{{ data.label }}</span>
                <span v-if="data.comment" class="comment">({{ data.comment }})</span>
                <span v-if="data.type === 'column'" class="column-info">
                  <span class="data-type">{{ data.dataType }}</span>
                  <span v-if="data.isNullable === 'YES'" class="nullable">可空</span>
                  <span v-if="data.defaultValue" class="default-value">默认值: {{ data.defaultValue }}</span>
                </span>
                <el-icon v-if="data.loading" class="loading-icon"><Loading /></el-icon>
              </div>
            </div>
          </template>
        </el-tree>
      </div>
    </div>

    <!-- 右侧SQL编辑和执行区域 -->
    <div class="sql-main">
      <!-- SQL编辑器 -->
      <div class="sql-editor">
        <!-- 标签页工具栏 -->
        <div class="tabs-toolbar">
          <div class="toolbar-left">
            <el-button type="primary" link @click="toggleLeftPanel" :size="componentSize">
              <el-icon><ArrowLeft v-if="!leftPanelCollapsed" /><ArrowRight v-else /></el-icon>
              {{ leftPanelCollapsed ? '展开' : '收起' }}
            </el-button>
          <el-button-group>
              <el-button type="primary" @click="addNewTab" :size="componentSize">
              <el-icon><Plus /></el-icon>
              新建查询
            </el-button>
          </el-button-group>
            <el-button type="info" @click="showHistory = true" :size="componentSize">
              <el-icon><Clock /></el-icon>
              执行历史
            </el-button>
          </div>
          <div class="toolbar-right">
            <!-- 右侧工具栏预留空间，可以添加其他功能按钮 -->
          </div>
        </div>

        <!-- 标签页 -->
        <el-tabs
          v-model="activeTab"
          type="card"
          @tab-remove="removeTab"
          @tab-click="handleTabClick"
        >
          <el-tab-pane
            v-for="tab in sqlTabs"
            :key="tab.id"
            :label="tab.name"
            :name="tab.id"
            closable
          >
            <template #label>
              <span
                v-if="!tab.isRenaming"
                @dblclick.stop="startRename(tab)"
                @contextmenu.prevent="showTabContextMenu($event, tab)"
              >
                {{ tab.name }}
              </span>
              <el-input
                v-else
                v-model="tab.newName"
                size="small"
                @blur="finishRename(tab)"
                @keyup="handleTabRenameKeyup"
                @click.stop
                :ref="el => setRenameInputRef(el, tab)"
                style="width: 120px;"
              />
            </template>
            <div class="tab-content">
              <div class="tab-toolbar">
                <div class="toolbar-section">
                  <el-select filterable v-model="tab.selectedDatabase" placeholder="选择数据库" :size="componentSize" style="width: 200px;">
                    <el-option
                      v-for="db in databases"
                      :key="db.name"
                      :label="db.name"
                      :value="db.name"
                    />
                  </el-select>
                </div>
                <div class="toolbar-section">
                  <el-button type="primary" @click="handleExecuteSql(tab)" :loading="executing" :size="componentSize">
                    <el-icon><VideoPlay /></el-icon>
                    执行SQL
                  </el-button>

                </div>
              </div>
              <SqlEditor
                :key="tab.id"
                :ref="el => handleEditorRef(el, tab)"
                v-model="tab.content"
                :databases="databasesForEditor"
                @execute="(sql) => doExecuteSQL(sql, tab)"
              />
              <div style="margin-top: 12px;">
                <!-- 执行结果标签页 -->
                <el-tabs v-model="tab.activeResultTab" type="card" closable @tab-remove="removeResultTab" @tab-click="handleResultTabClick">
          <el-tab-pane
                    v-for="result in tab.results"
                    :key="result.id"
                    :label="result.name"
                    :name="result.id"
                    closable
                  >
                <SqlResultReadOnly
                  :result="result.executionResult"
                  :is-query-result="result.isQueryResult"
                  :table-data="result.tableData"
                  @cell-dblclick="handleCellDblClick"
                />
                  </el-tab-pane>
                </el-tabs>
              </div>
            </div>
          </el-tab-pane>
        </el-tabs>
      </div>

      <!-- 执行历史记录 -->
      <el-drawer
        v-model="showHistory"
        title="执行历史"
        size="50%"
        :with-header="true"
      >
        <el-table :data="sqlHistory" style="width: 100%" stripe>
          <el-table-column prop="time" label="执行时间" width="180">
            <template #default="{ row }">
              {{ new Date(row.time).toLocaleString() }}
            </template>
          </el-table-column>
          <el-table-column prop="duration" label="执行时长" width="100">
            <template #default="{ row }">
              {{ row.duration }}ms
            </template>
          </el-table-column>
          <el-table-column prop="status" label="状态" width="100">
            <template #default="{ row }">
              <el-tag :type="row.status === 'success' ? 'success' : 'danger'">
                {{ row.status === 'success' ? '成功' : '失败' }}
              </el-tag>

            </template>
          </el-table-column>
          <el-table-column prop="affectedRows" label="影响行数" width="100" />
          <el-table-column prop="sql" label="SQL语句" show-overflow-tooltip>
            <template #default="{ row }">
              <div class="sql-cell">
                {{ row.sql }}

              </div>
            </template>
          </el-table-column>
          <el-table-column prop="error" label="错误信息" show-overflow-tooltip>
            <template #default="{ row }">
              <span class="error-message">{{ row.error || '-' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button type="primary" link @click="reuseSQL(row.sql)">
                <el-icon><CopyDocument /></el-icon>
                复用
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-drawer>
    </div>

    <!-- 数据查看对话框 -->
    <el-dialog
      v-model="dataViewVisible"
      title="单元格数据查看"
      width="70%"
      :close-on-click-modal="false"
      destroy-on-close
      class="data-view-dialog"
    >
      <div class="data-view-content">
      <div v-if="isJsonData" class="json-viewer">
          <div class="viewer-header">
            <el-icon><Document /></el-icon>
            <span>JSON 数据</span>
            <div class="viewer-actions">
              <el-button size="small" @click="formatJson" :disabled="!isValidJson">
                <el-icon><Edit /></el-icon>
                格式化
              </el-button>
              <el-button size="small" @click="toggleJsonExpanded">
                <el-icon><Expand v-if="!jsonExpanded" /><Fold v-else /></el-icon>
                {{ jsonExpanded ? '收起' : '展开' }}
              </el-button>
            </div>
          </div>
          <div class="json-content">
        <JsonViewer
              :data="formattedJsonData"
              :level="jsonExpanded ? 10 : 2"
              :expanded="jsonExpanded"
            />
          </div>
      </div>
      <div v-else class="text-viewer">
          <div class="viewer-header">
            <el-icon><Document /></el-icon>
            <span>文本数据</span>
            <div class="viewer-actions">
              <el-button size="small" @click="formatText">
                <el-icon><Edit /></el-icon>
                JSON格式化
              </el-button>
            </div>
          </div>
          <div class="text-content">
            <pre>{{ formattedTextData }}</pre>
          </div>
        </div>
      </div>
      <template #footer>
        <div class="dialog-footer">
        <el-button @click="dataViewVisible = false">关闭</el-button>
          <el-button type="primary" @click="copyViewData">
            <el-icon><CopyDocument /></el-icon>
            复制内容
          </el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 表设计器对话框 -->
    <el-dialog
      v-model="showTableDesigner"
      :title="designerMode === 'create' ? '创建新表' : '编辑表结构'"
      width="90%"
      :close-on-click-modal="false"
      :destroy-on-close="true"
    >
      <TableDesigner
        v-if="showTableDesigner"
        :key="`${designerMode === 'alter' ? currentContextTable.database : (designerMode === 'create' ? currentContextTable.database : currentDatabase)}-${designerMode}-${designerTableName}`"
        :default-database="designerMode === 'alter' ? currentContextTable.database : (designerMode === 'create' ? currentContextTable.database : currentDatabase)"
        :mode="designerMode"
        :table-name="designerTableName"
        @submit="handleTableDesign"
        @cancel="showTableDesigner = false"
      />
    </el-dialog>

    <!-- 创建数据库对话框 -->
    <el-dialog
      v-model="showDatabaseDesigner"
      title="创建新数据库"
      width="500px"
      :close-on-click-modal="false"
      :destroy-on-close="true"
    >
      <el-form ref="databaseFormRef" :model="databaseForm" :rules="databaseRules" label-width="100px">
        <el-form-item label="数据库名" prop="name">
          <el-input v-model="databaseForm.name" placeholder="请输入数据库名" />
        </el-form-item>
        <el-form-item label="字符集" prop="charset">
          <el-select v-model="databaseForm.charset" placeholder="请选择字符集">
            <el-option label="utf8mb4" value="utf8mb4" />
            <el-option label="utf8" value="utf8" />
            <el-option label="latin1" value="latin1" />
          </el-select>
        </el-form-item>
        <el-form-item label="排序规则" prop="collation">
          <el-select v-model="databaseForm.collation" placeholder="请选择排序规则" style="width: 100%">
            <el-option v-if="databaseForm.charset === 'utf8mb4'" label="utf8mb4_general_ci" value="utf8mb4_general_ci" />
            <el-option v-if="databaseForm.charset === 'utf8mb4'" label="utf8mb4_unicode_ci" value="utf8mb4_unicode_ci" />
            <el-option v-if="databaseForm.charset === 'utf8'" label="utf8_general_ci" value="utf8_general_ci" />
            <el-option v-if="databaseForm.charset === 'utf8'" label="utf8_unicode_ci" value="utf8_unicode_ci" />
            <el-option v-if="databaseForm.charset === 'latin1'" label="latin1_swedish_ci" value="latin1_swedish_ci" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showDatabaseDesigner = false">取消</el-button>
        <el-button type="primary" @click="handleCreateDatabase" :loading="creatingDatabase">
          创建
        </el-button>
      </template>
    </el-dialog>

    <!-- 标签页右键菜单 -->
    <div
      v-show="contextMenuVisible"
      class="tab-context-menu"
      :style="{ left: contextMenuX + 'px', top: contextMenuY + 'px' }"
      @click.stop
    >
      <div class="context-menu-item" @click="handleRenameTab">
        <el-icon><Edit /></el-icon>
        重命名
      </div>
      <div class="context-menu-item" @click="handleCloseOtherTabs">
        <el-icon><Close /></el-icon>
        关闭其他
      </div>
      <div class="context-menu-item" @click="handleCloseAllTabs">
        <el-icon><Delete /></el-icon>
        关闭全部
      </div>
    </div>

    <!-- 重命名表对话框 -->
    <el-dialog
      v-model="renameTableDialogVisible"
      title="重命名表"
      width="30%"
      :close-on-click-modal="false"
      :destroy-on-close="true"
    >
      <el-input v-model="newTableName" placeholder="请输入新的表名" />
      <template #footer>
        <el-button @click="renameTableDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleRenameTable">确认</el-button>
      </template>
    </el-dialog>

    <!-- 复制表对话框 -->
    <el-dialog
      v-model="showCopyTableDialog"
      title="复制表"
      width="40%"
      :close-on-click-modal="false"
      :destroy-on-close="true"
    >
      <el-form :model="copyTableForm" :rules="copyTableRules" ref="copyTableFormRef">
        <el-form-item label="新表名" prop="newTableName">
          <el-input v-model="copyTableForm.newTableName" placeholder="请输入新表名" />
        </el-form-item>
        <el-form-item label="复制选项">
          <el-radio-group v-model="copyTableForm.copyData">
            <el-radio :label="false">仅复制表结构</el-radio>
            <el-radio :label="true">复制表结构与数据</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCopyTableDialog = false">取消</el-button>
        <el-button type="primary" @click="handleCopyTable">确认复制</el-button>
      </template>
    </el-dialog>

    <!-- 表信息对话框 -->
    <el-dialog
      v-model="showTableInfoDialog"
      title="表信息"
      width="80%"
      :close-on-click-modal="false"
      :destroy-on-close="true"
    >
      <div v-if="tableInfoData" class="table-info-content">
        <div class="info-header">
          <h3>{{ tableInfoData.table }}</h3>
          <p>数据库: {{ tableInfoData.database }}</p>
        </div>
        <div class="info-body">
          <h4>建表语句:</h4>
          <el-input
            v-model="tableInfoData.createTable"
            type="textarea"
            :rows="20"
            readonly
            class="create-table-sql"
          />
        </div>
      </div>
      <template #footer>
        <el-button @click="showTableInfoDialog = false">关闭</el-button>
        <el-button type="primary" @click="copyToClipboard(tableInfoData?.createTable || '')">
          复制建表语句
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, nextTick, watch, computed, onUnmounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, Folder, Document, Grid, VideoPlay, Delete, Download, CopyDocument, Plus, Edit, Loading, ArrowLeft, ArrowRight, Close, Clock, Expand, Fold, Search, InfoFilled } from '@element-plus/icons-vue'
import { getDatabases, getTables, getColumns, executeSql, type Database, type Table, type Column, type QueryResult, type ExecuteResult, exportTableStructure, exportTableData, exportTableDataCSV, exportDatabaseStructure, deleteTable, truncateTable, copyTableStructure, copyTableStructureAndData, getTableInfo } from '@/api/sql_panel'
import SqlEditor from '@/components/SqlEditor.vue'
import { sdk } from '@elasticview/plugin-sdk'
import { JsonViewer } from "@anilkumarthakur/vue3-json-viewer"
import "@anilkumarthakur/vue3-json-viewer/styles.css"
import { saveAs } from 'file-saver'
import Papa from 'papaparse'
import TableDesigner from '@/components/TableDesigner.vue'
import SqlResult from '@/components/SqlResult.vue'
import SqlResultReadOnly from '@/components/SqlResultReadOnly.vue'
import { ref as vueRef } from 'vue'

interface ResultItem {
  sql: string
  time: string
  database: string
  executionResult: any
  isQueryResult: boolean
  tableData: any[]
}

// 响应式数据
const treeRef = ref()
const treeKey = ref(0) // 用于强制重新渲染树组件
const databases = ref<Database[]>([])
const currentDatabase = ref('')
const currentTables = ref<Table[]>([])
const currentColumns = ref<Column[]>([])
const sqlContent = ref('')
const executing = ref(false)
const executionResult = ref<QueryResult | ExecuteResult | null>(null)
const isQueryResult = ref(false)
const tableData = ref<any[]>([])
const errorMessage = ref('')
const sqlHistory = ref<any[]>([])
const showHistory = ref(false)
const treeLoading = ref(false)
const leftPanelCollapsed = ref(false)

// 右键菜单相关
const contextMenuVisible = ref(false)
const contextMenuX = ref(0)
const contextMenuY = ref(0)
const contextMenuTab = ref<any>(null)

// 主题和尺寸适配
const isDark = computed(() => sdk.isDarkTheme())
const themeClass = computed(() => ({
  'dark-theme': isDark.value,
  'light-theme': !isDark.value
}))

// 获取尺寸枚举
const SizeEnum = sdk.getSizeEnum()

// 根据尺寸设置样式
const componentSize = computed(() => {
  const size = sdk.getLayoutSize()
  switch(size) {
    case SizeEnum.LARGE:
      return 'large'
    case SizeEnum.SMALL:
      return 'small'
    default:
      return 'default'
  }
})

// 控制展开图标显示
const showExpandIcon = (data: any) => {
  return data.type !== 'column';
};

// 树形数据
const treeData = ref<any[]>([])
const treeFilterText = ref('')
const filteredTreeData = ref<any[]>([])

// 缓存机制：避免重复请求
const tableCache = ref<Map<string, any[]>>(new Map())
const loadingCache = ref<Set<string>>(new Set())

// 数据查看相关
const dataViewVisible = ref(false)
const currentViewData = ref<any>(null)
const isJsonData = ref(false)
const jsonExpanded = ref(false)
const formattedJsonData = ref<any>(null)
const formattedTextData = ref<string>('')
const isValidJson = ref(false)

// 表设计器相关
const showTableDesigner = ref(false)
const designerMode = ref<'create' | 'alter'>('create')
const designerTableName = ref('')

// 新功能相关状态变量
const showTableInfoDialog = ref(false)
const tableInfoData = ref<any>(null)
const showCopyTableDialog = ref(false)
const copyTableForm = reactive({
  newTableName: '',
  copyData: false
})
const copyTableRules = {
  newTableName: [
    { required: true, message: '请输入新表名', trigger: 'blur' },
    { pattern: /^[a-zA-Z][a-zA-Z0-9_]*$/, message: '表名只能包含字母、数字和下划线，且必须以字母开头', trigger: 'blur' }
  ]
}

// 创建数据库相关
const showDatabaseDesigner = ref(false)
const databaseFormRef = ref()
const creatingDatabase = ref(false)
const databaseForm = reactive({
  name: '',
  charset: 'utf8mb4',
  collation: 'utf8mb4_general_ci'
})
const databaseRules = {
  name: [
    { required: true, message: '请输入数据库名', trigger: 'blur' },
    { pattern: /^[a-zA-Z][a-zA-Z0-9_]*$/, message: '数据库名只能包含字母、数字和下划线，且必须以字母开头', trigger: 'blur' }
  ],
  charset: [
    { required: true, message: '请选择字符集', trigger: 'change' }
  ],
  collation: [
    { required: true, message: '请选择排序规则', trigger: 'change' }
  ]
}

// 监听字符集变化，自动设置对应的排序规则
watch(() => databaseForm.charset, (newCharset) => {
  switch (newCharset) {
    case 'utf8mb4':
      databaseForm.collation = 'utf8mb4_general_ci'
      break
    case 'utf8':
      databaseForm.collation = 'utf8_general_ci'
      break
    case 'latin1':
      databaseForm.collation = 'latin1_swedish_ci'
      break
  }
})



// 懒加载节点数据
const loadNode = async (node: any, resolve: (data: any[]) => void) => {
  try {
    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      resolve([])
      return
    }

    if (node.level === 0) {
      // 根节点：加载数据库列表
      const dbResponse = await getDatabases(dataSourceId)
      if (dbResponse.code !== 0) {
        throw new Error(dbResponse.msg || '加载数据库列表失败')
      }

      databases.value = dbResponse.data || []

      const databaseNodes = (dbResponse.data || []).map((db: Database) => ({
        id: db.name,
        label: db.name,
        type: 'database',
        isLeaf: false,
        loading: false,
        children: [] // 添加空的children数组
      }))

      // 如果有数据库，自动选择第一个
      if (databases.value.length > 0 && !currentDatabase.value) {
        currentDatabase.value = databases.value[0].name
      }

      resolve(databaseNodes)
    } else if (node.data.type === 'database') {
      // 数据库节点：加载表列表
      const databaseName = node.data.label
      console.log(`开始加载数据库的表数据: ${databaseName}`)
      const cacheKey = `${dataSourceId}_${databaseName}`

      // 检查缓存
      if (tableCache.value.has(cacheKey)) {
        console.log(`使用缓存的表数据: ${databaseName}`)
        resolve(tableCache.value.get(cacheKey) || [])
        return
      }

      // 检查是否正在加载
      if (loadingCache.value.has(cacheKey)) {
        console.log(`表数据正在加载中: ${databaseName}`)
        // 等待加载完成
        const checkLoading = () => {
          if (loadingCache.value.has(cacheKey)) {
            setTimeout(checkLoading, 100)
          } else {
            resolve(tableCache.value.get(cacheKey) || [])
          }
        }
        checkLoading()
        return
      }

      // 设置加载状态
      node.data.loading = true
      loadingCache.value.add(cacheKey)

      try {
        console.log(`开始加载表数据: ${databaseName}`)
        const tablesResponse = await getTables(dataSourceId, databaseName)
        if (tablesResponse.code !== 0) {
          throw new Error(tablesResponse.msg)
        }

        const tables = (tablesResponse.data || []).map((table: Table) => ({
          id: `${databaseName}.${table.name}`,
          label: table.name,
          type: 'table',
          isLeaf: false, // 表节点不是叶子节点，可以展开显示字段
          databaseName: databaseName,
          comment: table.comment,
          loading: false
        }))

        // 缓存结果
        tableCache.value.set(cacheKey, tables)
        console.log(`表数据加载完成并缓存: ${databaseName}, 表数量: ${tables.length}`)

        resolve(tables)
      } finally {
        node.data.loading = false
        loadingCache.value.delete(cacheKey)
      }
    } else if (node.data.type === 'table') {
      // 表节点：加载字段列表
      const databaseName = node.data.databaseName
      const tableName = node.data.label
      const cacheKey = `${dataSourceId}_${databaseName}_${tableName}_columns`

      // 检查缓存
      if (tableCache.value.has(cacheKey)) {
        console.log(`使用缓存的字段数据: ${databaseName}.${tableName}`)
        resolve(tableCache.value.get(cacheKey) || [])
        return
      }

      // 检查是否正在加载
      if (loadingCache.value.has(cacheKey)) {
        console.log(`字段数据正在加载中: ${databaseName}.${tableName}`)
        // 等待加载完成
        const checkLoading = () => {
          if (loadingCache.value.has(cacheKey)) {
            setTimeout(checkLoading, 100)
          } else {
            resolve(tableCache.value.get(cacheKey) || [])
          }
        }
        checkLoading()
        return
      }

      // 设置加载状态
      node.data.loading = true
      loadingCache.value.add(cacheKey)

      try {
        console.log(`开始加载字段数据: ${databaseName}.${tableName}`)
        const columnsResponse = await getColumns(dataSourceId, databaseName, tableName)
        if (columnsResponse.code !== 0) {
          throw new Error(columnsResponse.msg)
        }

        const columns = (columnsResponse.data || []).map((column: Column) => ({
          id: `${databaseName}.${tableName}.${column.name}`,
          label: column.name,
          type: 'column',
          name: column.name,
          dataType: column.dataType,
          isNullable: column.isNullable,
          defaultValue: column.defaultValue,
          comment: column.comment,
          isLeaf: true, // 字段节点是叶子节点，不显示展开图标
          loading: false
        }))

        // 缓存结果
        tableCache.value.set(cacheKey, columns)
        console.log(`字段数据加载完成并缓存: ${databaseName}.${tableName}, 字段数量: ${columns.length}`)

        resolve(columns)
      } finally {
        node.data.loading = false
        loadingCache.value.delete(cacheKey)
      }
    } else {
      // 其他节点：不需要加载子节点
      resolve([])
    }
  } catch (error: any) {
    console.error('加载节点数据失败:', error)
    ElMessage.error(error.message || '加载数据失败')
    resolve([])
  }
}



// 修改refreshDatabases方法
const refreshDatabases = async () => {
  try {
    treeLoading.value = true
    // 清空当前树数据，重新加载
    treeData.value = []
    filteredTreeData.value = []

    // 清空缓存
    tableCache.value.clear()
    loadingCache.value.clear()

    // 通过改变key来强制重新渲染树组件
    treeKey.value++
  } catch (error: any) {
    ElMessage.error(error.message || '刷新失败')
  } finally {
    treeLoading.value = false
  }
}

// 处理树节点点击
const handleNodeClick = (data: any, node: any) => {
  console.log('点击节点:', data, node);

  if (data.type === 'database') {
    console.log('点击数据库:', data.label);
    currentDatabase.value = data.label;
  }
  // 移除表点击的处理逻辑，避免与双击事件冲突
}

// 处理树节点双击
const handleNodeDblClick = async (data: any, node: any) => {
  console.log('双击事件被触发:', data, node);
  if (data.type === 'table' && !node.loading) {
    console.log('双击表名:', data.label, '数据库:', data.databaseName);

    // 设置当前数据库
    currentDatabase.value = data.databaseName;

    // 获取当前标签页
    const currentTab = sqlTabs.value.find(tab => tab.id === activeTab.value);
    if (currentTab) {
      // 生成查询SQL，默认限制20条
      const newSql = `SELECT * FROM ${data.databaseName}.${data.label} LIMIT 20;`;
      console.log('生成新的查询SQL:', newSql);

      // 获取当前编辑器内容
      const currentContent = currentTab.content || '';
      console.log('当前编辑器内容:', currentContent);

      // 在原内容后面添加换行和新SQL
      const updatedContent = currentContent.trim()
        ? `${currentContent.trim()}\n\n${newSql}`
        : newSql;

      console.log('更新后的编辑器内容:', updatedContent);
      currentTab.content = updatedContent;
      currentTab.selectedDatabase = data.databaseName;

      // 强制更新编辑器内容
      if (currentTab.editorRef) {
        console.log('强制更新编辑器内容');
        currentTab.editorRef.setValue(updatedContent);
      } else {
        console.log('编辑器引用不存在，等待DOM更新后重试');
        // 等待DOM更新后重试
        nextTick(() => {
          if (currentTab.editorRef) {
            console.log('延迟更新编辑器内容');
            currentTab.editorRef.setValue(updatedContent);
          }
        });
      }

      // 自动执行查询
      try {
        console.log('自动执行查询:', newSql);
        await doExecuteSQL(newSql, currentTab);
        ElMessage.success('查询执行成功');
      } catch (error: any) {
        console.error('自动查询失败:', error);
        ElMessage.error('自动查询失败: ' + (error.message || '未知错误'));
      }
    }
  }
}

// 数据库变更处理
const onDatabaseChange = async (dbName: string) => {
  currentDatabase.value = dbName
  // 在懒加载模式下，不需要手动调用loadNode
  // 树组件会自动处理节点的展开和加载
}

// 添加SQL类型判断函数
const getSqlType = (sql: string): 'query' | 'exec' => {
  // 去除注释和多余空白
  const cleanSql = sql.replace(/--.*$/gm, '')  // 去除单行注释
    .replace(/\/\*[\s\S]*?\*\//gm, '')  // 去除多行注释
    .trim()
    .toUpperCase(); // 统一转换为大写

  console.log('Clean SQL:', cleanSql);

  // 获取SQL语句的前几个关键字
  const words = cleanSql.split(/\s+/);
  console.log('SQL words:', words);

  // 判断SQL类型
  const queryKeywords = ['SELECT', 'SHOW', 'DESCRIBE', 'DESC', 'EXPLAIN'];

  // 检查是否是SHOW CREATE TABLE语句
  if (words.length >= 3 &&
      words[0] === 'SHOW' &&
      words[1] === 'CREATE' &&
      words[2] === 'TABLE') {
    console.log('Detected as SHOW CREATE TABLE query');
    return 'query';
  }

  // 检查第一个关键字是否在查询关键字列表中
  const isQuery = queryKeywords.includes(words[0]);
  console.log('First word:', words[0], 'Is query:', isQuery);
  return isQuery ? 'query' : 'exec';
};

// 分割SQL语句
const splitSqlStatements = (sql: string): string[] => {
  // 移除注释
  const cleanSql = sql
    .replace(/--.*$/gm, '')  // 单行注释
    .replace(/\/\*[\s\S]*?\*\//gm, '')  // 多行注释
    .trim()

  if (!cleanSql) return []

  // 按分号分割，但需要处理字符串中的分号
  const statements: string[] = []
  let currentStatement = ''
  let inString = false
  let stringChar = ''
  let i = 0

  while (i < cleanSql.length) {
    const char = cleanSql[i]

    if (!inString && (char === "'" || char === '"')) {
      // 开始字符串
      inString = true
      stringChar = char
      currentStatement += char
    } else if (inString && char === stringChar) {
      // 检查是否是转义字符
      if (i > 0 && cleanSql[i - 1] === '\\') {
        currentStatement += char
      } else {
        // 结束字符串
        inString = false
        currentStatement += char
      }
    } else if (!inString && char === ';') {
      // 语句结束
      const trimmed = currentStatement.trim()
      if (trimmed) {
        statements.push(trimmed)
      }
      currentStatement = ''
    } else {
      currentStatement += char
    }

    i++
  }

  // 添加最后一个语句（如果没有分号结尾）
  const lastStatement = currentStatement.trim()
  if (lastStatement) {
    statements.push(lastStatement)
  }

  return statements
}

// 检查是否包含UPDATE语句
const containsUpdateStatement = (sql: string): boolean => {
  const cleanSql = sql
    .replace(/--.*$/gm, '')
    .replace(/\/\*[\s\S]*?\*\//gm, '')
    .trim()
    .toUpperCase()

  return cleanSql.includes('UPDATE ')
}

// 执行SQL按钮点击处理
const handleExecuteSql = async (tab: any) => {
  if (!tab || !tab.editorRef) {
    ElMessage.warning('编辑器未初始化')
    return
  }

  // 获取选中的SQL，如果没有选中则获取全部内容
  const selectedSql = tab.editorRef.getSelectedText()?.trim()
  const sql = selectedSql || tab.editorRef.getValue()?.trim()

  if (!sql) {
    ElMessage.warning('请输入SQL语句')
    return
  }

  const dataSourceId = sdk.GetSelectEsConnID()
  if (!dataSourceId) {
    ElMessage.warning('请先选择数据源')
    return
  }
  if (!tab.selectedDatabase) {
    ElMessage.warning('请先选择数据库')
    return
  }

  // 分割SQL语句
  const statements = splitSqlStatements(sql)

  if (statements.length === 0) {
    ElMessage.warning('没有找到有效的SQL语句')
    return
  }

  // 检查是否包含UPDATE语句
  if (containsUpdateStatement(sql)) {
    try {
      await ElMessageBox.confirm(
        `检测到UPDATE语句，将执行 ${statements.length} 条SQL语句。\n\n${statements.map((stmt, index) => `${index + 1}. ${stmt}`).join('\n')}\n\n确定要执行吗？`,
        '确认执行UPDATE语句',
        {
          confirmButtonText: '确定执行',
          cancelButtonText: '取消',
          type: 'warning',
          dangerouslyUseHTMLString: false
        }
      )
    } catch {
      ElMessage.info('已取消执行')
      return
    }
  } else if (statements.length > 1) {
    // 多条语句但不是UPDATE，给出提示
    ElMessage.info(`将执行 ${statements.length} 条SQL语句`)
  }

  // 如果是选中执行，在执行前给出提示
  if (selectedSql) {
    ElMessage.info('正在执行选中的SQL')
  }

  // 执行多条语句
  await executeMultipleStatements(statements, tab)
}

// 执行多条SQL语句
const executeMultipleStatements = async (statements: string[], currentTab: any) => {
  executing.value = true
  errorMessage.value = ''

  try {
    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    // 逐条执行SQL语句，每条语句创建单独的结果tab
    for (let i = 0; i < statements.length; i++) {
      const sql = statements[i].trim()
      if (!sql) continue

      // 为每条语句创建单独的结果
      await doExecuteSQL(sql, currentTab, `语句${i + 1}`)
    }

    ElMessage.success(`批量执行完成，共执行 ${statements.length} 条语句`)

  } catch (error: any) {
    ElMessage.error(error.message || '批量执行失败')
  } finally {
    executing.value = false
  }
}

// 执行单条SQL
const doExecuteSQL = async (sql: string, currentTab: any, customResultName?: string) => {
  if (!currentTab.selectedDatabase) {
    ElMessage.warning('请先选择数据库')
    return
  }

  const startTime = Date.now()
  executing.value = true
  errorMessage.value = ''

  try {
    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }
    const response = await executeSql(
      dataSourceId,
      currentTab.selectedDatabase,
      sql
    )

    const duration = Date.now() - startTime
    const now = new Date()
    const timeStr = `${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}:${now.getSeconds().toString().padStart(2, '0')}`

    if (response.code !== 0) {
      // 创建错误结果
      const resultId = `result_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`
      const resultName = `结果${currentTab.results.length + 1}`

      currentTab.results.push({
        id: resultId,
        name: resultName,
        executionResult: {
          error: response.msg || response.message || '执行失败'
        },
      isQueryResult: false,
      tableData: []
      })

      // 切换到新创建的结果tab
      currentTab.activeResultTab = resultId

      // 记录失败历史
      sqlHistory.value.unshift({
        time: startTime,
        duration,
        status: 'error',
        sql,
        error: response.msg || response.message || '执行失败'
      })

      throw new Error(response.msg || response.message || '执行失败')
    }

    // 创建新的结果
    const resultId = `result_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`
    const resultName = customResultName || `结果${currentTab.results.length + 1}`

    let executionResult: any
    let isQueryResult: boolean
    let tableData: any[] = []

    // 处理查询结果
    if (response.data.columns) {
      // 这是查询结果
      isQueryResult = true

      // 将二维数组转换为对象数组
      const columns = response.data.columns
      const rawData = response.data.data || []
      const convertedData = rawData.map((row: any[]) => {
        const obj: any = {}
        columns.forEach((col: string, index: number) => {
          obj[col] = row[index]
        })
        return obj
      })

      executionResult = {
        columns: response.data.columns,
        data: convertedData,
        count: response.data.count || 0
      }
      tableData = convertedData
      const rowCount = response.data.count || (tableData && tableData.length) || 0
      if (rowCount > 0) {
        ElMessage.success(`查询成功，返回 ${rowCount} 条数据`)
      }
    } else {
      // 这是执行结果
      isQueryResult = false
      const affectedRows = response.data.affectedRows
      executionResult = {
        rowsAffected: affectedRows || 0,
        message: response.data.message || '执行成功'
      }
      tableData = []
      if (typeof affectedRows === 'number' && affectedRows > 0) {
        ElMessage.success(`执行成功，影响 ${affectedRows} 行`)
      }
    }

    // 添加新结果到tab
    currentTab.results.push({
      id: resultId,
      name: resultName,
      executionResult,
      isQueryResult,
      tableData
    })

    // 切换到新创建的结果tab
    currentTab.activeResultTab = resultId

    // 记录历史
    sqlHistory.value.unshift({
      time: startTime,
      duration,
      status: 'success',
      sql,
      affectedRows: response.data.affectedRows || response.data.count || 0
    })
  } catch (error: any) {
    const duration = Date.now() - startTime
    const now = new Date()
    const timeStr = `${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}:${now.getSeconds().toString().padStart(2, '0')}`

    // 创建错误结果
    const resultId = `result_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`
    const resultName = `结果${currentTab.results.length + 1}`

    currentTab.results.push({
      id: resultId,
      name: resultName,
      executionResult: {
        error: error.message || '执行失败'
      },
      isQueryResult: false,
      tableData: []
    })

    // 切换到新创建的结果tab
    currentTab.activeResultTab = resultId

    // 记录失败历史
    sqlHistory.value.unshift({
      time: startTime,
      duration,
      status: 'error',
      sql,
      error: error.message || '执行失败'
    })
    // 显示错误信息
    errorMessage.value = error.message || '执行失败'
    ElMessage.error(errorMessage.value)
  } finally {
    executing.value = false
  }
}

// 筛选状态
const isFiltering = ref(false)
const searching = ref(false)

// 筛选数据库树 - 支持只显示匹配的节点
const filterTree = async () => {
  if (!treeFilterText.value) {
    clearHighlight();
    isFiltering.value = false;
    filteredTreeData.value = [];
    // 强制重新渲染树组件
    treeKey.value++;
    return;
  }
  
  const searchText = treeFilterText.value.toLowerCase();
  const matchedDatabases: string[] = [];
  const matchedTables: Array<{db: string, table: string}> = [];
  const dataSourceId = sdk.GetSelectEsConnID();
  
  if (!dataSourceId) {
    ElMessage.warning('请先选择数据源');
    return;
  }
  
  // 搜索数据库
  for (const db of databases.value) {
    const dbName = db.name.toLowerCase();
    if (dbName.includes(searchText)) {
      matchedDatabases.push(db.name);
    }
  }
  
  // 搜索表
  for (const db of databases.value) {
    const cacheKey = `${dataSourceId}_${db.name}`;
    const tables = tableCache.value.get(cacheKey);
    if (tables && tables.length > 0) {
      for (const table of tables) {
        const tableName = table.label.toLowerCase();
        if (tableName.includes(searchText)) {
          matchedTables.push({db: db.name, table: table.label});
        }
      }
    }
  }
  
  if (searchText.length > 0 && matchedTables.length === 0 && matchedDatabases.length === 0) {
    // 没有匹配结果
    isFiltering.value = true;
    filteredTreeData.value = [];
    clearHighlight();
    return;
  }
  
  // 设置筛选状态
  isFiltering.value = true;
  
  // 构建筛选后的树数据
  const filteredData: any[] = [];
  
  // 添加匹配的数据库节点
  for (const dbName of matchedDatabases) {
    const db = databases.value.find((d: Database) => d.name === dbName);
    if (db) {
      // 获取该数据库的所有表
      const cacheKey = `${dataSourceId}_${dbName}`;
      let tables = tableCache.value.get(cacheKey) || [];
      
      // 如果表数据还没有缓存，先加载
      if (tables.length === 0) {
        try {
          const tablesResponse = await getTables(dataSourceId, dbName);
          if (tablesResponse.code === 0 && tablesResponse.data) {
            tables = tablesResponse.data.map((table: Table) => ({
              id: `${dbName}.${table.name}`,
              label: table.name,
              type: 'table',
              isLeaf: false,
              databaseName: dbName,
              comment: table.comment,
              loading: false
            }));
            // 缓存表数据
            tableCache.value.set(cacheKey, tables);
          }
        } catch (error) {
          console.error(`加载数据库 ${dbName} 的表失败:`, error);
        }
      }
      
      const dbNode = {
        id: dbName,
        label: dbName,
        type: 'database',
        isLeaf: false,
        loading: false,
        children: tables.map((table: any) => ({
          id: `${dbName}.${table.label}`,
          label: table.label,
          type: 'table',
          isLeaf: false,
          databaseName: dbName,
          comment: table.comment || '',
          loading: false
        }))
      };
      filteredData.push(dbNode);
    }
  }
  
  // 添加匹配的表节点（包括其父数据库）
  for (const {db, table} of matchedTables) {
    // 检查数据库是否已经在列表中
    let dbNode = filteredData.find(node => node.id === db);
    if (!dbNode) {
      // 如果数据库不在列表中，添加它
      const dbData = databases.value.find((d: Database) => d.name === db);
      if (dbData) {
        dbNode = {
          id: db,
          label: db,
          type: 'database',
          isLeaf: false,
          loading: false,
          children: []
        };
        filteredData.push(dbNode);
      }
    }
    
    // 添加表节点
    if (dbNode) {
      const tableNode = {
        id: `${db}.${table}`,
        label: table,
        type: 'table',
        isLeaf: false,
        databaseName: db,
        comment: '',
        loading: false
      };
      dbNode.children.push(tableNode);
    }
  }
  
  filteredTreeData.value = filteredData;
  
  // 设置高亮
  if (matchedDatabases.length > 0) {
    setHighlight(matchedDatabases);
  }
  if (matchedTables.length > 0) {
    const tableNodeIds = matchedTables.map(({db, table}) => `${db}.${table}`);
    setHighlight(tableNodeIds);
  }
};

// 处理键盘事件
const handleKeyup = (event: KeyboardEvent) => {
  if (event.key === 'Enter') {
    handleSearch();
  }
};

// 处理标签页重命名键盘事件
const handleTabRenameKeyup = (event: KeyboardEvent) => {
  const target = event.target as HTMLInputElement;
  const tab = sqlTabs.value.find(t => t.newName !== undefined);
  if (!tab) return;
  
  if (event.key === 'Enter') {
    finishRename(tab);
  } else if (event.key === 'Escape') {
    cancelRename(tab);
  }
};

// 处理搜索
const handleSearch = async () => {
  if (!treeFilterText.value.trim()) {
    ElMessage.warning('请输入搜索关键词');
    return;
  }
  
  searching.value = true;
  try {
    await filterTree();
  } finally {
    searching.value = false;
  }
};

// 清除筛选
const clearFilter = () => {
  treeFilterText.value = '';
  isFiltering.value = false;
  filteredTreeData.value = [];
  clearHighlight();
  // 强制重新渲染树组件
  treeKey.value++;
};

// 清空标签页SQL内容
const clearTabSql = (tab: SqlTab) => {
  // 使用响应式更新方式
  const tabIndex = sqlTabs.value.findIndex(t => t.id === tab.id)
  if (tabIndex !== -1) {
    sqlTabs.value[tabIndex].content = ''
  }
  // 不清空查询结果，只清空编辑器内容
  // tab.results = []
  // tab.activeResultTab = 'result'
}

// 清空结果
const clearTabResult = (tab: any) => {
  tab.results = []
  tab.activeResultTab = ''
}

// SQL输入处理
const onSqlChange = () => {
  // 可以在这里添加实时语法检查等功能
}

// 加载字段列表
const loadColumns = async (databaseName: string, tableName: string) => {
  try {
    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }
    const response = await getColumns(dataSourceId, databaseName, tableName)
    if (response && response.data) {
      currentColumns.value = response.data
    } else {
      currentColumns.value = []
    }
  } catch (error) {
    ElMessage.error('获取字段列表失败')
    currentColumns.value = []
  }
}

// 复制内容到剪贴板
const copyContent = async (content: any) => {
  try {
    await navigator.clipboard.writeText(String(content))
    ElMessage.success('复制成功')
  } catch (error) {
    ElMessage.error('复制失败')
  }
}

// 查看单元格数据
const viewCellData = (content: any) => {
  try {
    // 尝试解析JSON
    const jsonData = JSON.parse(content)
    currentViewData.value = jsonData
    isJsonData.value = true
  } catch {
    currentViewData.value = content
    isJsonData.value = false
  }
  dataViewVisible.value = true
}

// 复制查看对话框中的数据
const copyViewData = () => {
  let copyText = '';

  if (isJsonData.value) {
    // 复制格式化后的JSON
    copyText = JSON.stringify(formattedJsonData.value, null, 2);
  } else {
    // 复制格式化后的文本
    copyText = formattedTextData.value;
  }

  navigator.clipboard.writeText(copyText).then(() => {
    ElMessage.success('复制成功');
  }).catch(() => {
    ElMessage.error('复制失败');
  });
};

// 导出数据
const exportData = (tab: SqlTab) => {
  if (!tab.isQueryResult || !tab.executionResult) {
    return
  }

  const result = tab.executionResult as QueryResult
  const csvData = Papa.unparse({
    fields: result.columns,
    data: result.data
  })

  const blob = new Blob([csvData], { type: 'text/csv;charset=utf-8;' })
  const timestamp = new Date().toISOString().replace(/[:.]/g, '-')
  saveAs(blob, `sql-export-${timestamp}.csv`)
}

// 复制数据
const copyData = (tab: SqlTab) => {
  if (!tab.executionResult || !tab.isQueryResult) return;

  const result = tab.executionResult as QueryResult;
  const headers = result.columns.join(',');
  const rows = (tab.tableData || []).map((row: any) =>
    result.columns.map((_: any, index: number) =>
      typeof row[index] === 'object' ? JSON.stringify(row[index]) : row[index]
    ).join(',')
  ).join('\n');

  const csvContent = `${headers}\n${rows}`;

  navigator.clipboard.writeText(csvContent)
    .then(() => ElMessage.success('复制成功'))
    .catch(() => ElMessage.error('复制失败'));
}

// 打开表设计器
const openTableDesigner = (database: string, tableName?: string, mode: 'create' | 'alter' = 'create') => {
  console.log('openTableDesigner called with:', { database, tableName, mode })
  currentDatabase.value = database
  console.log('currentDatabase set to:', currentDatabase.value)
  showTableDesigner.value = true
  designerMode.value = mode
  designerTableName.value = tableName || ''
}

// 监听currentDatabase变化
watch(() => currentDatabase.value, (newVal, oldVal) => {
  console.log('SQL Panel currentDatabase changed:', newVal, 'from:', oldVal)
  // 移除自动加载逻辑，因为树组件的loadNode已经处理了表数据加载
}, { immediate: true })

// 处理表单提交
const handleTableDesign = async (data: { sql: string, tableInfo: any, databaseName: string }) => {
  try {
    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }
    const response = await executeSql(
      dataSourceId,
      data.databaseName,
      data.sql
    )

    if (response.code !== 0) {
      throw new Error(response.msg || response.message || '操作失败')
    }

    ElMessage.success(designerMode.value === 'create' ? '创建表成功' : '修改表成功')
    showTableDesigner.value = false
    // 刷新数据库结构
    await refreshDatabases()
  } catch (error: any) {
    // 显示错误信息
    let errorMessage = designerMode.value === 'create' ? '创建表失败' : '修改表失败'

    if (error.response?.data?.msg) {
      // API 返回的错误信息
      errorMessage = error.response.data.msg
    } else if (error.response?.data?.message) {
      // 备选错误信息字段
      errorMessage = error.response.data.message
    } else if (error.message) {
      // Error 对象的消息
      errorMessage = error.message
    }

    // 使用 ElMessage.error 显示错误，并设置更长的显示时间
    ElMessage({
      message: errorMessage,
      type: 'error',
      duration: 5000, // 显示5秒
      showClose: true // 显示关闭按钮
    })

    // 在控制台打印完整错误信息以便调试
    console.error(designerMode.value === 'create' ? '创建表错误:' : '修改表错误:', {
      error,
      sql: data.sql,
      database: data.databaseName,
      response: error.response?.data
    })
  }
}

// 处理单元格双击事件
const handleCellDblClick = (content: any) => {
  currentViewData.value = content;
  isJsonData.value = typeof content === 'object';

  // 初始化格式化数据
  if (isJsonData.value) {
    formattedJsonData.value = content;
    isValidJson.value = true;
    jsonExpanded.value = false;
  } else {
    formattedTextData.value = String(content);
  }

  dataViewVisible.value = true;
};

// JSON格式化
const formatJson = () => {
  if (!isValidJson.value || !currentViewData.value) return;

  try {
    // 如果是字符串，先解析
    let data = currentViewData.value;
    if (typeof data === 'string') {
      data = JSON.parse(data);
    }

    // 重新格式化
    formattedJsonData.value = data;
    ElMessage.success('JSON格式化成功');
  } catch (error) {
    ElMessage.error('JSON格式化失败');
  }
};

// 切换JSON展开状态
const toggleJsonExpanded = () => {
  jsonExpanded.value = !jsonExpanded.value;
};

// 文本格式化
const formatText = () => {
  if (!currentViewData.value) return;

  try {
    const text = String(currentViewData.value);

    // 尝试检测并格式化不同类型的文本
    if (text.includes('{') && text.includes('}')) {
      // 可能是JSON字符串
      try {
        const parsed = JSON.parse(text);
        formattedTextData.value = JSON.stringify(parsed, null, 2);
        ElMessage.success('文本格式化成功');
        return;
      } catch {
        // 不是有效的JSON，按原样显示
      }
    }

    // 如果是SQL，尝试格式化
    if (text.toUpperCase().includes('SELECT') ||
        text.toUpperCase().includes('INSERT') ||
        text.toUpperCase().includes('UPDATE') ||
        text.toUpperCase().includes('DELETE')) {
      // 简单的SQL格式化
      formattedTextData.value = text
        .replace(/\b(SELECT|FROM|WHERE|INSERT|UPDATE|DELETE|CREATE|DROP|ALTER|JOIN|LEFT|RIGHT|INNER|OUTER|ON|AND|OR|NOT|IN|EXISTS|BETWEEN|LIKE|IS|NULL|ORDER|BY|GROUP|HAVING|LIMIT|OFFSET|DISTINCT|AS|UNION|ALL|CASE|WHEN|THEN|ELSE|END|IF)\b/gi, '\n$1')
        .replace(/\s+/g, ' ')
        .trim();
      ElMessage.success('SQL格式化成功');
      return;
    }

    // 默认格式化：去除多余空格，保持换行
    formattedTextData.value = text
      .replace(/\s+/g, ' ')
      .replace(/\s*,\s*/g, ', ')
      .replace(/\s*=\s*/g, ' = ')
      .trim();
    ElMessage.success('文本格式化成功');
  } catch (error) {
    ElMessage.error('文本格式化失败');
  }
};

// 打开创建数据库对话框
const openDatabaseDesigner = () => {
  showDatabaseDesigner.value = true
}

// 创建数据库
const handleCreateDatabase = async () => {
  if (!databaseFormRef.value) return

  await databaseFormRef.value.validate(async (valid: boolean) => {
    if (valid) {
      try {
        creatingDatabase.value = true
        const dataSourceId = sdk.GetSelectEsConnID()
        if (!dataSourceId) {
          ElMessage.warning('请先选择数据源')
          return
        }

        const sql = `CREATE DATABASE \`${databaseForm.name}\` CHARACTER SET ${databaseForm.charset} COLLATE ${databaseForm.collation}`

        const response = await executeSql(dataSourceId, 'mysql', sql)

        // 检查响应状态
        if (response.code !== 0) {
          throw new Error(response.msg || '创建数据库失败')
        }

        ElMessage.success('创建数据库成功')
        showDatabaseDesigner.value = false
        // 重置表单
        databaseForm.name = ''
        databaseForm.charset = 'utf8mb4'
        databaseForm.collation = 'utf8mb4_general_ci'
        refreshDatabases()
      } catch (error: any) {
        ElMessage.error(error.message || '创建数据库失败')
      } finally {
        creatingDatabase.value = false
      }
    }
  })
}

// SQL标签页相关
interface SqlTab {
  id: string
  name: string
  content: string
  isRenaming?: boolean
  newName?: string
  editorRef?: any
  executionResult?: QueryResult | ExecuteResult | null
  isQueryResult?: boolean
  tableData?: any[]
  activeSubTab: string
  selectedDatabase: string
  activeResultTab: string
  results: { id: string; name: string; executionResult: any; isQueryResult: boolean; tableData: any[] }[]
}



const sqlTabs = ref<SqlTab[]>([{
  id: 'tab1',
  name: 'SQLConsole 1',
  content: '',
  selectedDatabase: '',
  activeSubTab: 'editor',
  executionResult: null,
  isQueryResult: false,
  tableData: [],
  activeResultTab: 'result',
  results: []
}])
const activeTab = ref('tab1')
let tabIndex = 1

// 添加新标签页
const addNewTab = () => {
  tabIndex++
  const newTabId = `tab${tabIndex}`
  sqlTabs.value.push({
    id: newTabId,
    name: `SQLConsole ${tabIndex}`,
    content: '',
    selectedDatabase: databases.value[0]?.name || '',
    activeSubTab: 'editor',
    executionResult: null,
    isQueryResult: false,
    tableData: [],
    activeResultTab: 'result',
    results: []
  })
  activeTab.value = newTabId
}

// 移除标签页
const removeTab = (targetName: string | number) => {
  const targetId = String(targetName)
  if (targetId === 'results') return // 防止删除结果标签页

  const tabs = sqlTabs.value
  let activeName = activeTab.value

  // 先将要删除的标签页的编辑器引用设为null
  const tabToRemove = tabs.find(tab => tab.id === targetId)
  if (tabToRemove) {
    tabToRemove.editorRef = null
  }

  // 清理重命名输入框引用
  renameInputs.value.delete(targetId)

  if (activeName === targetId) {
    tabs.forEach((tab, index) => {
      if (tab.id === targetId) {
        const nextTab = tabs[index + 1] || tabs[index - 1]
        if (nextTab) {
          activeName = nextTab.id
        } else {
          activeName = 'results' // 如果没有其他查询标签页，切换到结果标签页
        }
      }
    })
  }

  activeTab.value = activeName
  sqlTabs.value = tabs.filter(tab => tab.id !== targetId)
}

// 重命名标签页
const renameInputs = ref<Map<string, any>>(new Map())

const setRenameInputRef = (el: any, tab: SqlTab) => {
  if (el) {
    renameInputs.value.set(tab.id, el)
  } else {
    renameInputs.value.delete(tab.id)
  }
}

const startRename = (tab: SqlTab) => {
  tab.isRenaming = true
  tab.newName = tab.name
  nextTick(() => {
    const input = renameInputs.value.get(tab.id)
    if (input?.focus) {
      input.focus()
      // 选中所有文本，方便用户直接输入新名称
      input.select()
    }
  })
}

const finishRename = (tab: SqlTab) => {
  if (tab.newName?.trim()) {
    tab.name = tab.newName.trim()
  }
  tab.isRenaming = false
  tab.newName = undefined
  // 清理引用
  renameInputs.value.delete(tab.id)
}

const cancelRename = (tab: SqlTab) => {
  tab.isRenaming = false
  tab.newName = undefined
  // 清理引用
  renameInputs.value.delete(tab.id)
}

// SQL历史记录相关
interface SqlHistory {
  time: number
  duration: number
  status: 'success' | 'error'
  sql: string
  affectedRows?: number
  error?: string
}

// 复用SQL
const reuseSQL = (sql: string) => {
  const currentTab = sqlTabs.value.find(tab => tab.id === activeTab.value)
  if (currentTab && currentTab.editorRef) {
    const currentContent = currentTab.editorRef.getValue()
    const newContent = currentContent.trim()
      ? `${currentContent}\n${sql}`
      : sql

    currentTab.editorRef.setValue(newContent)

    // 选中新添加的SQL部分
    const lines = newContent.split('\n')
    const startLine = currentContent.trim() ? lines.length : 1
    const endLine = lines.length

    currentTab.editorRef.setValueAndSelect(
      newContent,
      startLine,
      1,
      endLine,
      sql.length + 1
    )

    // 聚焦编辑器
    currentTab.editorRef.focus()
  }
  showHistory.value = false
}

// 获取当前活动的SQL编辑器
const getCurrentEditor = () => {
  const currentTab = sqlTabs.value.find(tab => tab.id === activeTab.value)
  return currentTab?.editorRef
}

// 处理表双击事件
const handleTableDoubleClick = (tableData: any) => {
  const editor = getCurrentEditor()
  if (editor) {
    const tableName = tableData.label
    const databaseName = tableData.databaseName
    const currentSql = editor.getValue()

    // 获取当前活动的tab
    const currentTab = sqlTabs.value.find(tab => tab.id === activeTab.value)
    if (currentTab) {
      // 自动选中对应的数据库
      currentTab.selectedDatabase = databaseName
    }

    // 如果当前有SQL内容，则换行添加；否则直接插入
    const newSql = currentSql.trim()
      ? `${currentSql}\nSELECT * FROM ${tableName};`
      : `SELECT * FROM ${tableName};`

    // 计算新SQL的位置
    const lines = newSql.split('\n')
    const lastLineIndex = lines.length
    const newSqlText = `SELECT * FROM ${tableName};`

    // 设置新的SQL内容并选中新插入的部分
    editor.setValueAndSelect(
      newSql,
      lastLineIndex,  // 新SQL所在行
      1,              // 从行首开始
      lastLineIndex,  // 到行尾结束
      newSqlText.length + 1  // 选中整个新SQL
    )
  }
}



// 组件挂载时加载数据
onMounted(async () => {
  // 初始化时不需要预加载，树组件会自动调用loadNode
})

const resultPanelRef = ref<HTMLElement>()

// 修改 handleTabClick 函数
const handleTabClick = () => {
  // 延迟一帧，确保DOM更新完成
  nextTick(() => {
    const currentTab = sqlTabs.value.find(tab => tab.id === activeTab.value)
    if (currentTab?.editorRef?.getMonaco?.()) {
      currentTab.editorRef.getMonaco().layout()
    }
  })
}

// 在 script setup 中添加
const setEditorRef = (tab: SqlTab) => (el: any) => {
  if (el) {
    tab.editorRef = el
  }
}

// 处理编辑器引用
const handleEditorRef = (el: any, tab: SqlTab) => {
  if (el) {
    tab.editorRef = el
  } else {
    tab.editorRef = null
  }
}

// 处理结果标签页
const removeResultTab = (targetName: string | number) => {
  const targetId = String(targetName)
  // 找到包含该结果的tab
  const currentTab = sqlTabs.value.find(tab => tab.results.some(result => result.id === targetId))
  if (!currentTab) return

  // 从results数组中移除该结果
  currentTab.results = currentTab.results.filter(result => result.id !== targetId)

  // 如果删除的是当前激活的结果tab，切换到其他结果tab
  if (currentTab.activeResultTab === targetId) {
    if (currentTab.results.length > 0) {
      // 切换到最后一个结果
      currentTab.activeResultTab = currentTab.results[currentTab.results.length - 1].id
    } else {
      // 没有结果了，清空activeResultTab
      currentTab.activeResultTab = ''
    }
  }
}

// 处理结果标签页点击
const handleResultTabClick = () => {
  // 延迟一帧，确保DOM更新完成
  nextTick(() => {
    const currentTab = sqlTabs.value.find(tab => tab.activeResultTab !== 'result')
    if (currentTab?.editorRef?.getMonaco?.()) {
      currentTab.editorRef.getMonaco().layout()
    }
  })
}

// 处理结果标签页清空
const clearResult = (tab: SqlTab, resultId: string) => {
  const result = tab.results.find(r => r.id === resultId)
  if (result) {
    result.executionResult = null
    result.isQueryResult = false
    result.tableData = []
  }
}

// 切换左侧面板显示状态
const toggleLeftPanel = () => {
  leftPanelCollapsed.value = !leftPanelCollapsed.value
}



// 高亮状态管理
const highlightedNodes = ref<Set<string>>(new Set())

// 清除高亮
const clearHighlight = () => {
  highlightedNodes.value.clear()
}

// 设置高亮
const setHighlight = (nodeIds: string[]) => {
  highlightedNodes.value.clear()
  nodeIds.forEach(id => highlightedNodes.value.add(id))
}

// 判断节点是否高亮
const isNodeHighlighted = (nodeId: string) => {
  return highlightedNodes.value.has(nodeId)
}

// 格式化数据库结构数据供编辑器使用
const databasesForEditor = computed(() => {
  // 构建完整的数据库结构数据，包括缓存的表信息和字段信息
  const result = databases.value.map((db: Database) => {
    const dbName = db.name
    const tables: any[] = []

    // 从缓存中获取该数据库的表信息
    const dataSourceId = sdk.GetSelectEsConnID()
    if (dataSourceId) {
      const cacheKey = `${dataSourceId}_${dbName}`
      const cachedTables = tableCache.value.get(cacheKey)
      if (cachedTables) {
        tables.push(...cachedTables.map((table: any) => {
          // 尝试获取该表的字段信息
          const columnsCacheKey = `${dataSourceId}_${dbName}_${table.label}_columns`
          const cachedColumns = tableCache.value.get(columnsCacheKey)

          return {
            name: table.label,
            columns: cachedColumns ? cachedColumns.map((col: any) => ({
              name: col.label,
              dataType: col.dataType
            })) : []
          }
        }))
      }
    }

    return {
      name: dbName,
      tables: tables
    }
  })

  // 调试信息
  console.log('databasesForEditor computed:', result)
  console.log('当前缓存中的表数据:', Array.from(tableCache.value.entries()))

  return result
})

// 移除loadCurrentDatabaseTables函数，因为树组件的loadNode已经处理了表数据加载

// 右键菜单相关方法
const showTabContextMenu = (event: MouseEvent, tab: any) => {
  event.preventDefault()
  contextMenuX.value = event.clientX
  contextMenuY.value = event.clientY
  contextMenuTab.value = tab
  contextMenuVisible.value = true

  // 点击其他地方关闭菜单
  const closeMenu = () => {
    contextMenuVisible.value = false
    document.removeEventListener('click', closeMenu)
  }
  setTimeout(() => {
    document.addEventListener('click', closeMenu)
  }, 0)
}

const handleRenameTab = () => {
  if (contextMenuTab.value) {
    startRename(contextMenuTab.value)
  }
  contextMenuVisible.value = false
}

const handleCloseOtherTabs = () => {
  if (contextMenuTab.value) {
    const currentTabId = contextMenuTab.value.id
    sqlTabs.value = sqlTabs.value.filter(tab => tab.id === currentTabId)
    activeTab.value = currentTabId
  }
  contextMenuVisible.value = false
}

const handleCloseAllTabs = () => {
  sqlTabs.value = []
  activeTab.value = ''
  contextMenuVisible.value = false
}

// 右键菜单相关
const showContextMenu = ref(false)
const virtualRef = ref()
const currentContextTable = reactive({
  database: '',
  table: '',
  column: ''
})

// 导出状态
const exporting = ref('')

// 处理树节点右键菜单
const handleTreeNodeContextMenu = (event: MouseEvent, data: any) => {
  // 支持数据库、表和字段节点的右键菜单
  if (data.type !== 'database' && data.type !== 'table' && data.type !== 'column') {
    return
  }

  // 设置虚拟元素位置
  virtualRef.value = {
    getBoundingClientRect() {
      return {
        width: 0,
        height: 0,
        top: event.clientY,
        left: event.clientX,
        right: event.clientX,
        bottom: event.clientY,
      }
    }
  }

  // 设置当前节点信息
  if (data.type === 'database') {
    currentContextTable.database = data.label
    currentContextTable.table = ''
  } else if (data.type === 'table') {
    currentContextTable.database = data.databaseName || data.id.split('.')[0]
    currentContextTable.table = data.label
  } else if (data.type === 'column') {
    // 字段节点：从id中提取数据库和表信息
    const idParts = data.id.split('.')
    if (idParts.length >= 3) {
      currentContextTable.database = idParts[0]
      currentContextTable.table = idParts[1]
      currentContextTable.column = data.label
    }
  }

  // 显示菜单
  showContextMenu.value = true
}

// 处理右键菜单命令
const handleContextMenuCommand = async (command: string) => {
  try {
    const { database, table } = currentContextTable

    if (command === 'exportDatabaseStructure') {
      exporting.value = 'databaseStructure'
      const structureRes = await exportDatabaseStructure(sdk.GetSelectEsConnID(), database)
      handleFileDownload(structureRes, `${database}_database_structure.sql`)
    } else if (command === 'exportStructure') {
      exporting.value = 'structure'
      const structureRes = await exportTableStructure(sdk.GetSelectEsConnID(), database, table)
      handleFileDownload(structureRes, `${table}_structure.sql`)
    } else if (command === 'exportData') {
      exporting.value = 'data'
      console.log('开始导出表数据:', { database, table, dataSourceId: sdk.GetSelectEsConnID() })
      const dataRes = await exportTableData(sdk.GetSelectEsConnID(), database, table)
      console.log('导出表数据成功，数据大小:', dataRes)
      handleFileDownload(dataRes, `${table}_data.sql`)
    } else if (command === 'exportCSV') {
      exporting.value = 'csv'
      const csvRes = await exportTableDataCSV(sdk.GetSelectEsConnID(), database, table)
      handleFileDownload(csvRes, `${table}.csv`)
    } else if (command === 'editStructure') {
      // 打开表设计器进行编辑
      designerMode.value = 'alter'
      designerTableName.value = table
      showTableDesigner.value = true
    } else if (command === 'createTable') {
      // 打开表设计器创建新表
      designerMode.value = 'create'
      designerTableName.value = ''
      showTableDesigner.value = true
    } else if (command === 'copyDatabase') {
      // 复制数据库名
      await copyToClipboard(database)
      ElMessage.success('数据库名已复制到剪贴板')
    } else if (command === 'copyTable') {
      // 复制表名
      await copyToClipboard(table)
      ElMessage.success('表名已复制到剪贴板')
    } else if (command === 'copyFullName') {
      // 复制完整名称（数据库.表名）
      const fullName = `${database}.${table}`
      await copyToClipboard(fullName)
      ElMessage.success('完整名称已复制到剪贴板')
    } else if (command === 'copyColumn') {
      // 复制字段名
      const column = currentContextTable.column
      await copyToClipboard(column)
      ElMessage.success('字段名已复制到剪贴板')
    } else if (command === 'copyColumnFullName') {
      // 复制完整字段名（数据库.表名.字段名）
      const column = currentContextTable.column
      const fullName = `${database}.${table}.${column}`
      await copyToClipboard(fullName)
      ElMessage.success('完整字段名已复制到剪贴板')
    } else if (command === 'renameTable') {
      newTableName.value = table
      renameTableDialogVisible.value = true
      return
    } else if (command === 'deleteTable') {
      // 删除表
      try {
        await ElMessageBox.confirm(
          `确定要删除表 "${table}" 吗？此操作不可恢复！`,
          '确认删除',
          {
            confirmButtonText: '确定删除',
            cancelButtonText: '取消',
            type: 'warning',
          }
        )
        
        await deleteTable(sdk.GetSelectEsConnID(), database, table)
        ElMessage.success('表删除成功')
        refreshDatabases()
      } catch (error: any) {
        if (error !== 'cancel') {
          ElMessage.error('删除表失败: ' + (error.message || '未知错误'))
        }
      }
    } else if (command === 'truncateTable') {
      // 清空表
      try {
        await ElMessageBox.confirm(
          `确定要清空表 "${table}" 吗？此操作不可恢复！`,
          '确认清空',
          {
            confirmButtonText: '确定清空',
            cancelButtonText: '取消',
            type: 'warning',
          }
        )
        
        await truncateTable(sdk.GetSelectEsConnID(), database, table)
        ElMessage.success('表清空成功')
      } catch (error: any) {
        if (error !== 'cancel') {
          ElMessage.error('清空表失败: ' + (error.message || '未知错误'))
        }
      }
    } else if (command === 'copyTableStructure') {
      // 复制表结构
      copyTableForm.newTableName = `${table}_copy`
      copyTableForm.copyData = false
      showCopyTableDialog.value = true
    } else if (command === 'copyTableStructureAndData') {
      // 复制表结构与数据
      copyTableForm.newTableName = `${table}_copy`
      copyTableForm.copyData = true
      showCopyTableDialog.value = true
    } else if (command === 'showTableInfo') {
      // 显示表信息
      try {
        const response = await getTableInfo(sdk.GetSelectEsConnID(), database, table)
        if (response.code === 0) {
          tableInfoData.value = response.data
          showTableInfoDialog.value = true
        } else {
          ElMessage.error('获取表信息失败: ' + response.msg)
        }
      } catch (error: any) {
        ElMessage.error('获取表信息失败: ' + (error.message || '未知错误'))
      }
    }
  } catch (error: any) {
    console.error('导出失败:', error)
    let errorMessage = '操作失败'

    if (error.response?.data?.msg) {
      errorMessage = error.response.data.msg
    } else if (error.response?.data?.message) {
      errorMessage = error.response.data.message
    } else if (error.message) {
      errorMessage = error.message
    }

    ElMessage.error(errorMessage)
  } finally {
    exporting.value = ''
    showContextMenu.value = false
  }
}

// 复制到剪贴板
const copyToClipboard = async (text: string) => {
  try {
    await navigator.clipboard.writeText(text)
  } catch (error) {
    // 降级方案：使用传统的复制方法
    const textArea = document.createElement('textarea')
    textArea.value = text
    document.body.appendChild(textArea)
    textArea.select()
    document.execCommand('copy')
    document.body.removeChild(textArea)
  }
}

// 处理文件下载
const handleFileDownload = (res: ArrayBuffer, filename: string) => {

  try{

    const blob = new Blob([res], { type: 'application/sql' })
    const objectUrl = URL.createObjectURL(blob)
    const link = document.createElement('a')

    link.href = objectUrl
    link.download = filename
    document.body.appendChild(link)

    link.click()

    document.body.removeChild(link)
    console.log("objectUrl",objectUrl)
    URL.revokeObjectURL(objectUrl)

  }catch (e) {
    console.log(e)
  }

}

// 点击页面其他地方时关闭菜单
onMounted(() => {
  document.addEventListener('click', (event) => {
    const target = event.target as HTMLElement
    if (!target.closest('.context-menu-content')) {
      showContextMenu.value = false
    }
  })
})

onUnmounted(() => {
  document.removeEventListener('click', () => {
    showContextMenu.value = false
  })
})

// 重命名表相关状态
const renameTableDialogVisible = ref(false)
const newTableName = ref('')

// 弹窗确认重命名表
const handleRenameTable = async () => {
  const { database, table } = currentContextTable
  if (!newTableName.value || newTableName.value === table) {
    ElMessage.warning('请输入新的表名且不能与原表名相同')
    return
  }
  try {
    // 生成RENAME SQL
    const sql = `RENAME TABLE \`${database}\`.\`${table}\` TO \`${database}\`.\`${newTableName.value}\``
    // 这里直接用 executeSql，如果有更合适的API可替换
    await executeSql(sdk.GetSelectEsConnID(), database, sql)
    ElMessage.success('表名修改成功')
    renameTableDialogVisible.value = false
    // 刷新表列表
    refreshDatabases()
  } catch (e: any) {
    ElMessage.error('表名修改失败: ' + (e.message || '未知错误'))
  }
}

// 复制表
const handleCopyTable = async () => {
  const { database, table } = currentContextTable
  if (!copyTableForm.newTableName) {
    ElMessage.warning('请输入新表名')
    return
  }
  
  try {
    if (copyTableForm.copyData) {
      // 复制表结构与数据
      await copyTableStructureAndData(sdk.GetSelectEsConnID(), database, table, copyTableForm.newTableName)
      ElMessage.success('表结构与数据复制成功')
    } else {
      // 只复制表结构
      await copyTableStructure(sdk.GetSelectEsConnID(), database, table, copyTableForm.newTableName)
      ElMessage.success('表结构复制成功')
    }
    
    showCopyTableDialog.value = false
    refreshDatabases()
  } catch (error: any) {
    ElMessage.error('复制表失败: ' + (error.message || '未知错误'))
  }
}
</script>

<style lang="scss" scoped>
.sql-panel {
  display: flex;
  height: 100%;
  background: var(--el-bg-color-page);

  .left-panel {
    width: 300px;
    min-width: 300px;
    height: calc(100vh - 100px);
    min-height: 500px;
    border-right: 1px solid var(--el-border-color-light);
    display: flex;
    flex-direction: column;
    overflow: hidden;
    transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
    background: var(--el-bg-color);
    box-shadow: 2px 0 8px rgba(0, 0, 0, 0.1);

    &.collapsed {
      width: 0;
      min-width: 0;
      padding: 0;
      border-right: none;
      box-shadow: none;

    .panel-header {
        display: none;
      }

      .tree-container {
        display: none;
      }
    }

    .panel-header {
      padding: 16px 20px;
      display: flex;
      justify-content: space-between;
      align-items: center;

      .header-title {
        display: flex;
        align-items: center;
        gap: 8px;

        .el-icon {
          font-size: 18px;
          color: var(--el-color-primary);
        }

      h3 {
        margin: 0;
        font-size: 16px;
          font-weight: 600;
        color: var(--el-text-color-primary);
        }
      }

      .header-actions {
        display: flex;
        gap: 8px;
      }
    }

    .tree-container {
      flex: 1;
      overflow-y: auto;
      overflow-x: hidden;
      padding: 8px;

      .tree-filter {
        margin-bottom: 12px;
        padding: 0 4px;
      }

      .tree-filter .el-input {
        width: 100%;
      }

      .tree-loading {
        padding: 16px;
      }

      :deep(.el-tree) {
        background: transparent;

        .el-tree-node__content {
          height: auto;
          padding: 4px 0;
        }

        .el-tree-node.is-current > .el-tree-node__content {
          background-color: var(--el-color-primary-light-9);
        }
      }
    }
  }

  .sql-main {
    flex: 1;
    padding: 24px;
    overflow: hidden;
    display: flex;
    flex-direction: column;
    min-width: 800px;
    background: var(--el-bg-color-page);

    .sql-editor {
      flex: 1;
      display: flex;
      flex-direction: column;
      min-height: 300px;
      border: 1px solid var(--el-border-color-light);
      border-radius: 8px;
      overflow: hidden;
      background: var(--el-bg-color);
      box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);

      .tabs-toolbar {
        padding: 16px 20px;
        border-bottom: 1px solid var(--el-border-color-light);
        background-color: var(--el-bg-color-page);
      display: flex;
      justify-content: space-between;
      align-items: center;

        .toolbar-left {
      display: flex;
      align-items: center;
          gap: 12px;
    }

        .toolbar-right {
      display: flex;
          align-items: center;
      gap: 8px;
    }
      }

      :deep(.el-tabs) {
        flex: 1;
        display: flex;
        flex-direction: column;

        .el-tabs__header {
          margin: 0;
          padding: 0 16px;
          background-color: var(--el-bg-color-page);
        }

        .el-tabs__content {
          flex: 1;
          padding: 16px;
          overflow: hidden;
        }

        .el-tab-pane {
          height: 100%;
        }
      }
    }

    .result-container {
      margin-top: 20px;
      border: 1px solid var(--el-border-color);
      border-radius: 4px;
      overflow: hidden;

      .result-header {
        padding: 12px 16px;
        background-color: var(--el-bg-color-page);
        border-bottom: 1px solid var(--el-border-color);
        display: flex;
        justify-content: space-between;
        align-items: center;
      }

      .result-content {
        padding: 16px;
        min-height: 200px;
        max-height: 500px;
        overflow: auto;
      }
    }
  }

  .tree-node {
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 4px 8px;

    .node-content {
      display: flex;
      align-items: center;
      gap: 4px;
      min-width: 0;
      flex: 1;

      .node-label {
        flex: 1;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
      }

      .comment {
        color: var(--el-text-color-secondary);
        font-size: 12px;
        margin-left: 4px;
      }

      .column-info {
        display: flex;
        align-items: center;
        gap: 8px;
        color: var(--el-text-color-secondary);
        font-size: 12px;

        .data-type {
          color: var(--el-color-primary);
        }

        .nullable, .default-value {
          color: var(--el-text-color-secondary);
        }
      }
    }

    .node-right {
      display: flex;
      align-items: center;
      gap: 8px;

      .node-actions {
        display: none;
      }
    }

    &:hover {
      .node-actions {
        display: flex;
        gap: 4px;
      }
    }
  }

  .sql-cell {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .error-message {
    color: var(--el-color-danger);
  }

  .query-result {
    padding: 16px;
  }

  .result-info {
    margin-bottom: 12px;
    color: #606266;
    font-size: 14px;
  }

  .execute-result {
    padding: 16px;
  }

  .cell-content {
    display: flex;
    align-items: center;
    justify-content: space-between;
    .copy-btn {
      opacity: 0;
      transition: opacity 0.2s;
    }
    &:hover {
      .copy-btn {
        opacity: 1;
      }
    }
  }

  .json-viewer {
    max-height: 60vh;
    overflow: auto;
  }

  .text-viewer {
    max-height: 60vh;
    overflow: auto;

    .viewer-header {
      display: flex;
      align-items: center;
      gap: 8px;
      margin-bottom: 12px;
      padding: 8px 12px;
      background: var(--el-bg-color-page);
      border-radius: 6px;
      border: 1px solid var(--el-border-color-lighter);

      .el-icon {
        color: var(--el-color-primary);
      }

      span {
        font-weight: 500;
        color: var(--el-text-color-primary);
      }
    }

    .text-content {
    pre {
      margin: 0;
      padding: 16px;
      background-color: var(--el-bg-color-page);
        border-radius: 6px;
        border: 1px solid var(--el-border-color-lighter);
      white-space: pre-wrap;
      word-wrap: break-word;
        font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
        font-size: 14px;
        line-height: 1.5;
        max-height: 50vh;
        overflow: auto;
      }
    }
  }

  .json-viewer {
    max-height: 60vh;
    overflow: auto;

    .viewer-header {
      display: flex;
      align-items: center;
      gap: 8px;
      margin-bottom: 12px;
      padding: 8px 12px;
      background: var(--el-bg-color-page);
      border-radius: 6px;
      border: 1px solid var(--el-border-color-lighter);

      .el-icon {
        color: var(--el-color-primary);
      }

      span {
        font-weight: 500;
        color: var(--el-text-color-primary);
      }
    }
  }
}

:deep(.el-drawer__body) {
  padding: 0;

  .el-table {
    .sql-cell {
      display: flex;
      justify-content: space-between;
      align-items: center;
      gap: 8px;

      .el-button {
        padding: 4px 8px;
      }
    }
  }
}

.tab-content {
  display: flex;
  flex-direction: column;
  height: 100%;
  gap: 16px;
  padding: 20px;

  .tab-toolbar {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 16px 20px;
    background: var(--el-bg-color-page);
    border-radius: 6px;
    border: 1px solid var(--el-border-color-lighter);

    .toolbar-section {
      display: flex;
      align-items: center;
      gap: 12px;
    }
  }
}

.result-container {
  border: 1px solid var(--el-border-color);
  border-radius: 4px;
  padding: 16px;
}

// 右键菜单样式
.tab-context-menu {
  position: fixed;
  z-index: 9999;
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color-light);
  border-radius: 6px;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.15);
  padding: 4px 0;
  min-width: 140px;

  .context-menu-item {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 10px 16px;
    cursor: pointer;
    font-size: 14px;
    color: var(--el-text-color-primary);
    transition: all 0.2s ease;

    &:hover {
      background-color: var(--el-color-primary-light-9);
      color: var(--el-color-primary);
    }

    .el-icon {
      font-size: 16px;
    }
  }
}

// 主题适配
.dark-theme {
  .sql-panel {
    background: var(--el-bg-color-page);

    .left-panel {
      background: var(--el-bg-color);
      box-shadow: 2px 0 8px rgba(0, 0, 0, 0.3);

    }

    .sql-main {
      background: var(--el-bg-color-page);

      .sql-editor {
        background: var(--el-bg-color);
        box-shadow: 0 2px 12px rgba(0, 0, 0, 0.3);

        .tabs-toolbar {
          background: var(--el-bg-color-page);
          border-bottom-color: var(--el-border-color);
        }
      }
    }
  }

  .tab-context-menu {
    background: var(--el-bg-color);
    border-color: var(--el-border-color);
    box-shadow: 0 4px 16px rgba(0, 0, 0, 0.4);
  }

  // 暗夜主题树组件点击状态样式
  :deep(.el-tree) {
    .el-tree-node.is-current > .el-tree-node__content {
      background-color: #f5f5f5 !important; /* light gray background */
      color: #ff6b35 !important; /* orange-red text */
    }

    .el-tree-node.is-current > .el-tree-node__content .node-label {
      color: #ff6b35 !important; /* orange-red text */
    }

    .el-tree-node.is-current > .el-tree-node__content .comment {
      color: #ff6b35 !important; /* orange-red text */
    }
  }
}

.light-theme {
  .sql-panel {
    background: var(--el-bg-color-page);

    .left-panel {
      background: var(--el-bg-color);
      box-shadow: 2px 0 8px rgba(0, 0, 0, 0.1);
    }

    .sql-main {
      background: var(--el-bg-color-page);

      .sql-editor {
        background: var(--el-bg-color);
        box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
      }
    }
  }

  // 白天主题树组件点击状态样式
  :deep(.el-tree) {
    .el-tree-node.is-current > .el-tree-node__content {
      background-color: #f5f5f5 !important; /* gray background */
      color: #ff6b35 !important; /* orange-red text */
    }

    .el-tree-node.is-current > .el-tree-node__content .node-label {
      color: #ff6b35 !important; /* orange-red text */
    }

    .el-tree-node.is-current > .el-tree-node__content .comment {
      color: #ff6b35 !important; /* orange-red text */
    }
  }
}

// 数据查看对话框样式
:deep(.data-view-dialog) {
  .el-dialog__body {
    padding: 20px;
  }

  .dialog-footer {
    display: flex;
    justify-content: flex-end;
    gap: 12px;
  }

  .data-view-content {
    min-height: 200px;
  }
}

.el-dropdown {
  position: fixed;
  z-index: 9999;
}

.tree-node {
  flex: 1;
  display: flex;
  align-items: center;
  padding-right: 8px;
  user-select: none;
  cursor: pointer;
  transition: all 0.3s ease;
}

.tree-node:hover {
  background-color: var(--el-tree-node-hover-bg-color);
}

.tree-node.is-highlighted {
  background-color: var(--el-color-primary-light-9) !important;
  border-left: 3px solid var(--el-color-primary);
  padding-left: 8px;
  margin-left: -8px;
  border-radius: 4px;
  box-shadow: 0 2px 8px rgba(64, 158, 255, 0.2);
}

.tree-node.is-highlighted .node-label {
  color: var(--el-color-primary) !important;
  font-weight: 600;
}

.tree-node.is-highlighted .el-icon {
  color: var(--el-color-primary) !important;
}

.context-menu-content {
  min-width: 160px;
}

.context-menu-item {
  display: flex;
  align-items: center;
  padding: 8px 16px;
  cursor: pointer;
  transition: background-color 0.3s;
  position: relative;
}

.context-menu-item:hover {
  background-color: var(--el-color-primary-light-9);
}

.context-menu-item .el-icon {
  margin-right: 8px;
  font-size: 16px;
}

:deep(.context-menu-popover) {
  padding: 0;
  min-width: 160px;
}

.context-menu-item .is-loading {
  position: absolute;
  right: 8px;
}

.loading-icon {
  font-size: 14px;
  color: var(--el-color-primary);
  animation: rotate 1s linear infinite;
}

@keyframes rotate {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}

// 隐藏字段节点的展开图标
:deep(.el-tree) {
  // 隐藏叶子节点的展开图标
  .el-tree-node__expand-icon.is-leaf {
    display: none !important;
  }
}

.left-panel .tree-filter {
  padding: 0 20px 12px 20px;
  background: var(--el-bg-color);
  border-bottom: 1px solid var(--el-border-color-light);
}
.left-panel .filter-actions {
  margin-top: 8px;
  display: flex;
  gap: 8px;
}

// 搜索容器样式
.search-container {
  display: flex;
  gap: 8px;
  align-items: center;
  
  .el-input {
    flex: 1;
  }
  
  .search-button {
    flex-shrink: 0;
    min-width: 60px;
  }
}

// 筛选相关样式
.filter-no-results {
  padding: 40px 20px;
  text-align: center;
}

.tree-container {
  position: relative;
  
  &::before {
    content: '';
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: rgba(255, 255, 255, 0.8);
    z-index: 1;
    display: none;
  }
  
  &.filtering::before {
    display: block;
  }
}

// 表信息对话框样式
.table-info-content {
  .info-header {
    margin-bottom: 20px;
    padding-bottom: 16px;
    border-bottom: 1px solid var(--el-border-color-light);
    
    h3 {
      margin: 0 0 8px 0;
      color: var(--el-text-color-primary);
      font-size: 18px;
      font-weight: 600;
    }
    
    p {
      margin: 0;
      color: var(--el-text-color-secondary);
      font-size: 14px;
    }
  }
  
  .info-body {
    h4 {
      margin: 0 0 12px 0;
      color: var(--el-text-color-primary);
      font-size: 16px;
      font-weight: 500;
    }
    
    .create-table-sql {
      font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
      font-size: 13px;
      line-height: 1.5;
    }
  }
}
</style>
