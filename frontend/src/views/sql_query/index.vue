<!-- SQL查询页面 -->
<template>
  <div class="sql-query-page" :class="themeClass">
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
            <div class="context-menu-item" @click="handleContextMenuCommand('exportDatabaseStructure')">
              <el-icon><Download /></el-icon>
              导出数据库表结构
              <el-icon v-if="exporting === 'databaseStructure'" class="is-loading"><Loading /></el-icon>
            </div>
          </template>

          <!-- 表节点菜单 -->
          <template v-else>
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

          </template>
        </div>
      </template>
    </el-popover>
    <!-- 左侧面板 -->
    <div class="left-panel" :class="{ 'collapsed': leftPanelCollapsed }">
      <div class="panel-header">
        <div class="header-title">
          <el-icon><Document /></el-icon>
          <h3>可视化查询</h3>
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


    <!-- 右侧查询构建器区域 -->
    <div class="right-panel">
      <!-- 工具栏 -->
      <div class="toolbar">
        <div class="toolbar-left">
          <el-button type="primary" link @click="toggleLeftPanel" :size="componentSize">
            <el-icon><ArrowLeft v-if="!leftPanelCollapsed" /><ArrowRight v-else /></el-icon>
            {{ leftPanelCollapsed ? '展开' : '收起' }}
          </el-button>
        </div>
        <div class="toolbar-right">
          <!-- 右侧工具栏预留空间 -->
        </div>
      </div>

      <!-- 标签页 -->
      <el-tabs
        v-model="activeTab"
        type="card"
        @tab-remove="removeTab"
        @tab-click="handleTabClick"
        class="query-tabs"
      >
        <el-tab-pane
          v-for="tab in queryTabs"
          :key="tab.id"
          :label="tab.name"
          :name="tab.id"
          closable
        >
          <div class="tab-content">
            <SqlQueryBuilder
              :key="tab.id"
              :ref="el => handleQueryBuilderRef(el, tab)"
              :columns="tab.columns"
              :database="tab.database"
              :table="tab.table"
            />
          </div>
        </el-tab-pane>
      </el-tabs>

      <!-- 空状态 -->
      <div v-if="queryTabs.length === 0" class="no-tabs">
        <el-empty description="请先选择数据库和表" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed, onUnmounted, reactive, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import { Refresh, Folder, Document, Search, ArrowLeft, ArrowRight, Loading, Grid, Download, Edit, Close } from '@element-plus/icons-vue'
import SqlQueryBuilder from '@/components/SqlQueryBuilder.vue'
import type { Column } from '@/types/sql'
import { getTableColumns, getDatabases, getTables } from '@/api/sql_query'
import { exportTableStructure, exportTableData, exportTableDataCSV, exportDatabaseStructure } from '@/api/sql_panel'
import { sdk } from '@elasticview/plugin-sdk'

// 主题和尺寸适配
const isDark = computed(() => sdk.isDarkTheme())
const themeClass = computed(() => ({
  'dark': isDark.value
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

// 树形数据
const treeRef = ref()
const treeKey = ref(0) // 用于强制重新渲染树组件
const treeData = ref<any[]>([])
const treeFilterText = ref('')
const filteredTreeData = ref<any[]>([])
const treeLoading = ref(false)

// 筛选状态
const isFiltering = ref(false)

// 高亮状态管理
const highlightedNodes = ref<Set<string>>(new Set())

// 缓存机制：避免重复请求
const tableCache = ref<Map<string, any[]>>(new Map())
const loadingCache = ref<Set<string>>(new Set())

// Tab相关状态
interface QueryTab {
  id: string
  name: string
  database: string
  table: string
  columns: Column[]
}

const queryTabs = ref<QueryTab[]>([])
const activeTab = ref('')
const tabCounter = ref(0)

// 防重复点击状态
const creatingTab = ref<Set<string>>(new Set())

// 查询构建器引用映射
const queryBuilderRefs = ref<Map<string, any>>(new Map())

// 左侧面板折叠状态
const leftPanelCollapsed = ref(false)

// 右键菜单相关
const showContextMenu = ref(false)
const virtualRef = ref()
const currentContextTable = reactive({
  database: '',
  table: ''
})

// 导出状态
const exporting = ref('')

// 搜索相关状态
const searching = ref(false)
const searchTimeout = ref<NodeJS.Timeout | null>(null)

// 智能筛选策略：
// 1. 搜索所有已加载的数据库名
// 2. 只搜索用户已展开过的数据库中的表（保持懒加载特性，不主动调用获取表名接口）
const filterTree = async () => {
  if (!treeFilterText.value) {
    clearHighlight();
    isFiltering.value = false;
    filteredTreeData.value = [];
    // 强制重新渲染树组件
    treeKey.value++;
    return;
  }
  
  // 只有在执行搜索时才设置筛选状态
  if (!searching.value) {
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

  // 首先确保数据库列表已加载
  if (treeData.value.length === 0) {
    try {
      const dbResponse = await getDatabases();
      if (dbResponse.code === 0) {
        treeData.value = (dbResponse.data || []).map((db: any) => ({
          id: db.name,
          label: db.name,
          type: 'database',
          isLeaf: false,
          loading: false
        }));
      }
    } catch (error) {
      console.error('加载数据库列表失败:', error);
      return;
    }
  }

  // 搜索数据库名
  for (const db of treeData.value) {
    const dbName = db.label.toLowerCase();
    if (dbName.includes(searchText)) {
      matchedDatabases.push(db.label);
    }
  }

  // 从缓存中获取所有已加载的数据库
  const loadedDatabases: string[] = [];
  for (const [cacheKey, tables] of tableCache.value.entries()) {
    if (cacheKey.startsWith(`${dataSourceId}_`) && !cacheKey.includes('_columns')) {
      const dbName = cacheKey.replace(`${dataSourceId}_`, '');
      loadedDatabases.push(dbName);
    }
  }

  // 搜索表名
  for (const dbName of loadedDatabases) {
    const cacheKey = `${dataSourceId}_${dbName}`;
    const tables = tableCache.value.get(cacheKey);
    if (tables && tables.length > 0) {
      for (const table of tables) {
        const tableName = table.label.toLowerCase();
        if (tableName.includes(searchText)) {
          matchedTables.push({db: dbName, table: table.label});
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
    const db = treeData.value.find((d: any) => d.label === dbName);
    if (db) {
      // 获取该数据库的所有表
      const cacheKey = `${dataSourceId}_${dbName}`;
      let tables = tableCache.value.get(cacheKey) || [];

      // 如果表数据还没有缓存，先加载
      if (tables.length === 0) {
        try {
          const tablesResponse = await getTables(dbName);
          if (tablesResponse.code === 0 && tablesResponse.data) {
            tables = tablesResponse.data.map((table: any) => ({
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
      const dbData = treeData.value.find((d: any) => d.label === db);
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
    handleSearch()
  }
}

// 执行搜索
const handleSearch = async () => {
  if (!treeFilterText.value.trim()) {
    ElMessage.warning('请输入搜索关键词')
    return
  }
  
  searching.value = true
  try {
    await filterTree()
  } finally {
    searching.value = false
  }
}



// 清除筛选
const clearFilter = () => {
  treeFilterText.value = ''
  isFiltering.value = false
  filteredTreeData.value = []
  clearHighlight()
  // 强制重新渲染树组件
  treeKey.value++
}

// 设置高亮节点
const setHighlight = (nodeIds: string[]) => {
  highlightedNodes.value.clear()
  nodeIds.forEach(id => highlightedNodes.value.add(id))
}

// 清除高亮
const clearHighlight = () => {
  highlightedNodes.value.clear()
}

// 检查节点是否应该被高亮显示
const isNodeHighlighted = (nodeId: string) => {
  return highlightedNodes.value.has(nodeId)
}

// 控制展开图标显示，字段节点不显示
const showExpandIcon = (data: any) => {
  return data.type !== 'column';
}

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
      const dbResponse = await getDatabases()
      if (dbResponse.code !== 0) {
        throw new Error(dbResponse.msg || '加载数据库列表失败')
      }

      const databases = (dbResponse.data || []).map((db: any) => ({
        id: db.name,
        label: db.name,
        type: 'database',
        isLeaf: false,
        loading: false
      }))

      resolve(databases)
    } else if (node.data.type === 'database') {
      // 数据库节点：加载表列表
      const databaseName = node.data.label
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
        const tablesResponse = await getTables(databaseName)
        if (tablesResponse.code !== 0) {
          throw new Error(tablesResponse.msg)
        }

        const tables = (tablesResponse.data || []).map((table: any) => ({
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
        const columnsResponse = await getTableColumns(databaseName, tableName)
        if (columnsResponse.code !== 0) {
          throw new Error(columnsResponse.msg)
        }

        const columns = (columnsResponse.data || []).map((column: any) => ({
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

// 刷新数据库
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

// 处理树节点双击
const handleNodeDblClick = async (data: any, node: any) => {
  console.log('双击事件被触发:', data, node);
  if (data.type === 'table' && !node.loading) {
    console.log('双击表名:', data.label, '数据库:', data.databaseName);

    const databaseName = data.databaseName
    const tableName = data.label
    const tabKey = `${databaseName}.${tableName}`
    
    // 检查是否正在创建该表的tab
    if (creatingTab.value.has(tabKey)) {
      console.log(`正在创建tab: ${tabKey}，跳过重复双击`)
      return
    }
    
    // 检查是否已存在该表的tab
    const existingTab = queryTabs.value.find(tab => 
      tab.database === databaseName && tab.table === tableName
    )
    
    if (existingTab) {
      // 如果已存在，切换到该tab并执行查询
      activeTab.value = existingTab.id
      await nextTick()
      const queryBuilderRef = queryBuilderRefs.value.get(existingTab.id)
      if (queryBuilderRef && queryBuilderRef.executeQueryMethod) {
        console.log('双击表后自动执行查询...')
        await queryBuilderRef.executeQueryMethod()
        ElMessage.success('双击表后自动查询执行成功')
      }
    } else {
      // 如果不存在，先创建tab，然后执行查询
      // 标记正在创建tab
      creatingTab.value.add(tabKey)
      
      try {
        const dataSourceId = sdk.GetSelectEsConnID()
        if (!dataSourceId) {
          ElMessage.warning('请先选择数据源')
          return
        }

        const cacheKey = `${dataSourceId}_${databaseName}_${tableName}_columns`
        let tableColumns: Column[] = []

        // 再次检查是否已存在该表的tab
        const existingTabAfterCheck = queryTabs.value.find(tab => 
          tab.database === databaseName && tab.table === tableName
        )
        
        if (existingTabAfterCheck) {
          // 如果已存在，切换到该tab并执行查询
          activeTab.value = existingTabAfterCheck.id
          await nextTick()
          const queryBuilderRef = queryBuilderRefs.value.get(existingTabAfterCheck.id)
          if (queryBuilderRef && queryBuilderRef.executeQueryMethod) {
            console.log('双击表后自动执行查询...')
            await queryBuilderRef.executeQueryMethod()
            ElMessage.success('双击表后自动查询执行成功')
          }
          return
        }

        // 检查缓存
        if (tableCache.value.has(cacheKey)) {
          tableColumns = tableCache.value.get(cacheKey) || []
        } else {
          // 加载字段数据
          const columnsResponse = await getTableColumns(databaseName, tableName)
          if (columnsResponse.code !== 0) {
            throw new Error(columnsResponse.msg)
          }

                  tableColumns = (columnsResponse.data || []).map((column: any) => ({
          name: column.name,
          type: column.type,
          dataType: column.type,
          isNullable: column.isNullable,
          defaultValue: column.defaultValue,
          comment: column.comment
        }))

          // 缓存字段数据
          tableCache.value.set(cacheKey, tableColumns)
        }

        // 最终检查是否已存在该表的tab
        const finalExistingTab = queryTabs.value.find(tab => 
          tab.database === databaseName && tab.table === tableName
        )
        
        if (finalExistingTab) {
          // 如果已存在，切换到该tab并执行查询
          activeTab.value = finalExistingTab.id
          await nextTick()
          const queryBuilderRef = queryBuilderRefs.value.get(finalExistingTab.id)
          if (queryBuilderRef && queryBuilderRef.executeQueryMethod) {
            console.log('双击表后自动执行查询...')
            await queryBuilderRef.executeQueryMethod()
            ElMessage.success('双击表后自动查询执行成功')
          }
          return
        }

        // 创建新的tab
        const newTab: QueryTab = {
          id: `tab-${++tabCounter.value}`,
          name: tableName,
          database: databaseName,
          table: tableName,
          columns: tableColumns
        }
        
        queryTabs.value.push(newTab)
        activeTab.value = newTab.id

        // 等待组件渲染完成后自动执行查询
        await nextTick()
        const queryBuilderRef = queryBuilderRefs.value.get(newTab.id)
        if (queryBuilderRef && queryBuilderRef.executeQueryMethod) {
          console.log('双击表后自动执行查询...')
          await queryBuilderRef.executeQueryMethod()
          ElMessage.success('双击表后自动查询执行成功')
        }
      } catch (error: any) {
        console.error('双击表后自动查询失败:', error)
        ElMessage.error('双击表后自动查询失败: ' + (error.message || '未知错误'))
      } finally {
        // 移除创建标记
        creatingTab.value.delete(tabKey)
      }
    }
  }
}

// 处理树节点点击
const handleNodeClick = async (data: any, node: any) => {
  if (data.type === 'database') {
    return;
  }

  if (data.type === 'table') {
    const databaseName = data.databaseName
    const tableName = data.label
    const tabKey = `${databaseName}.${tableName}`
    
    // 检查是否正在创建该表的tab
    if (creatingTab.value.has(tabKey)) {
      console.log(`正在创建tab: ${tabKey}，跳过重复点击`)
      return
    }
    
    // 检查是否已存在该表的tab
    const existingTab = queryTabs.value.find(tab => 
      tab.database === databaseName && tab.table === tableName
    )
    
    if (existingTab) {
      // 如果已存在，切换到该tab
      activeTab.value = existingTab.id
      return
    }
    
    // 标记正在创建tab
    creatingTab.value.add(tabKey)
    
    try {
      // 获取表字段信息
      const dataSourceId = sdk.GetSelectEsConnID()
      if (!dataSourceId) {
        ElMessage.warning('请先选择数据源')
        return
      }

      const cacheKey = `${dataSourceId}_${databaseName}_${tableName}_columns`
      let tableColumns: Column[] = []

      // 再次检查是否已存在该表的tab（防止异步操作期间的重复创建）
      const existingTabAfterCheck = queryTabs.value.find(tab => 
        tab.database === databaseName && tab.table === tableName
      )
      
      if (existingTabAfterCheck) {
        // 如果已存在，切换到该tab
        activeTab.value = existingTabAfterCheck.id
        return
      }

      // 检查缓存
      if (tableCache.value.has(cacheKey)) {
        tableColumns = tableCache.value.get(cacheKey) || []
        console.log(`从缓存加载字段数据: ${databaseName}.${tableName}, 字段数量: ${tableColumns.length}`)
      } else {
        // 加载字段数据
        console.log(`开始加载字段数据: ${databaseName}.${tableName}`)
        const columnsResponse = await getTableColumns(databaseName, tableName)
        if (columnsResponse.code !== 0) {
          throw new Error(columnsResponse.msg)
        }

        tableColumns = (columnsResponse.data || []).map((column: any) => ({
          name: column.name,
          type: column.type,
          dataType: column.type,
          isNullable: column.isNullable,
          defaultValue: column.defaultValue,
          comment: column.comment
        }))

        // 缓存字段数据
        tableCache.value.set(cacheKey, tableColumns)
        console.log(`字段数据加载完成: ${databaseName}.${tableName}, 字段数量: ${tableColumns.length}`)
      }

      // 最终检查是否已存在该表的tab
      const finalExistingTab = queryTabs.value.find(tab => 
        tab.database === databaseName && tab.table === tableName
      )
      
      if (finalExistingTab) {
        // 如果已存在，切换到该tab
        activeTab.value = finalExistingTab.id
        return
      }

      // 创建新的tab
      const newTab: QueryTab = {
        id: `tab-${++tabCounter.value}`,
        name: tableName,
        database: databaseName,
        table: tableName,
        columns: tableColumns
      }
      
      queryTabs.value.push(newTab)
      activeTab.value = newTab.id
    } catch (error: any) {
      console.error('处理表点击失败:', error)
      ElMessage.error('处理表点击失败: ' + (error.message || '未知错误'))
    } finally {
      // 移除创建标记
      creatingTab.value.delete(tabKey)
    }
  }
};

// 处理查询构建器引用
const handleQueryBuilderRef = (el: any, tab: QueryTab) => {
  if (el) {
    queryBuilderRefs.value.set(tab.id, el)
  }
}

// 移除tab
const removeTab = (targetName: string | number) => {
  const tabs = queryTabs.value
  let activeName = activeTab.value
  if (activeName === targetName) {
    tabs.forEach((tab, index) => {
      if (tab.id === targetName) {
        const nextTab = tabs[index + 1] || tabs[index - 1]
        if (nextTab) {
          activeName = nextTab.id
        }
      }
    })
  }
  
  activeTab.value = activeName
  queryTabs.value = tabs.filter(tab => tab.id !== targetName)
  queryBuilderRefs.value.delete(targetName as string)
}

// 处理tab点击
const handleTabClick = (tab: any) => {
  activeTab.value = tab.name
}

// 切换左侧面板折叠状态
const toggleLeftPanel = () => {
  leftPanelCollapsed.value = !leftPanelCollapsed.value
}

// 处理树节点右键菜单
const handleTreeNodeContextMenu = (event: MouseEvent, data: any) => {
  // 只有数据库和表节点才显示右键菜单
  if (data.type !== 'database' && data.type !== 'table') {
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
  } else {
    currentContextTable.database = data.databaseName || data.id.split('.')[0]
    currentContextTable.table = data.label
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
      const dataRes = await exportTableData(sdk.GetSelectEsConnID(), database, table)
      handleFileDownload(dataRes, `${table}_data.sql`)
    } else if (command === 'exportCSV') {
      exporting.value = 'csv'
      const csvRes = await exportTableDataCSV(sdk.GetSelectEsConnID(), database, table)
      handleFileDownload(csvRes, `${table}.csv`)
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

// 处理文件下载
const handleFileDownload = (res: ArrayBuffer, filename: string) => {
  const blob = new Blob([res], { type: 'application/sql' })
  const objectUrl = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = objectUrl
  link.download = filename
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  URL.revokeObjectURL(objectUrl)
}

// 初始化加载数据库列表
onMounted(async () => {
  // 初始化时不需要预加载，树组件会自动调用loadNode

  // 点击页面其他地方时关闭菜单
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
</script>

<style scoped>
.sql-query-page {
  height: 100vh;
  display: flex;
  background: linear-gradient(135deg, var(--el-bg-color-page) 0%, var(--el-bg-color) 100%);
  position: relative;
  overflow: hidden;
}

.sql-query-page::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 4px;
  background: linear-gradient(90deg, var(--el-color-primary) 0%, var(--el-color-success) 50%, var(--el-color-warning) 100%);
  z-index: 10;
}

.left-panel {
  width: 300px;
  background: linear-gradient(180deg, var(--el-bg-color-page) 0%, var(--el-bg-color) 100%);
  border-right: 1px solid var(--el-border-color-light);
  display: flex;
  flex-direction: column;
  transition: all 0.3s ease;
  box-shadow: 4px 0 20px rgba(0, 0, 0, 0.1);
  position: relative;
  z-index: 5;
}

.left-panel.collapsed {
  width: 0;
  overflow: hidden;
  border-right: none;
}

.panel-header {
  padding: 16px 20px;
  border-bottom: 1px solid var(--el-border-color-light);
  display: flex;
  justify-content: space-between;
  align-items: center;
  min-height: 64px;
  box-sizing: border-box;
  background: linear-gradient(135deg, var(--el-bg-color) 0%, var(--el-fill-color-light) 100%);
  box-shadow: 0 2px 16px rgba(0, 0, 0, 0.08);
  border-radius: 0 0 16px 16px;
  position: relative;
  overflow: hidden;
}

.panel-header::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 3px;
  background: linear-gradient(90deg, var(--el-color-primary) 0%, var(--el-color-success) 50%, var(--el-color-warning) 100%);
}

.header-title {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
  flex: 1;
  position: relative;
  z-index: 1;
}

.header-title h3 {
  margin: 0;
  font-size: 18px;
  font-weight: 700;
  color: var(--el-text-color-primary);
  text-shadow: 0 1px 2px rgba(0, 0, 0, 0.1);
  letter-spacing: 0.5px;
}

.header-title .el-icon {
  font-size: 22px;
  color: var(--el-color-primary);
  filter: drop-shadow(0 1px 2px rgba(0, 0, 0, 0.1));
  transition: all 0.3s ease;
}

.header-title:hover .el-icon {
  transform: scale(1.1);
  filter: drop-shadow(0 2px 4px rgba(0, 0, 0, 0.15));
}

.header-actions {
  display: flex;
  gap: 12px;
  position: relative;
  z-index: 1;
}

.header-actions .el-button {
  border-radius: 10px;
  font-weight: 600;
  transition: all 0.3s ease;
  box-shadow: 0 3px 12px rgba(0, 0, 0, 0.12);
  border: 1px solid var(--el-border-color-light);
  background: linear-gradient(135deg, var(--el-color-primary-light-9) 0%, var(--el-color-primary-light-8) 100%);
  color: var(--el-color-primary);
}

.header-actions .el-button:hover {
  transform: translateY(-2px) scale(1.02);
  box-shadow: 0 6px 20px rgba(0, 0, 0, 0.15);
  background: linear-gradient(135deg, var(--el-color-primary-light-8) 0%, var(--el-color-primary-light-7) 100%);
  border-color: var(--el-color-primary-light-6);
}

.header-actions .el-button:active {
  transform: translateY(0) scale(0.98);
}

.tree-container {
  flex: 1;
  overflow-y: auto;
  overflow-x: hidden;
  display: flex;
  flex-direction: column;
}

.tree-filter {
  padding: 0 20px 12px 20px;
  background: var(--el-bg-color);
  border-bottom: 1px solid var(--el-border-color-light);
}

.search-container {
  display: flex;
  gap: 12px;
  align-items: center;
  margin-bottom: 12px;
}

.search-container .el-input {
  flex: 1;
}

.search-button {
  flex-shrink: 0;
  border-radius: 8px;
  font-weight: 500;
  transition: all 0.3s ease;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.search-button:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.15);
}

.search-button:active {
  transform: translateY(0);
}

.clear-button {
  flex-shrink: 0;
  border-radius: 8px;
  font-weight: 500;
  transition: all 0.3s ease;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.clear-button:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.15);
}

.clear-button:active {
  transform: translateY(0);
}

.left-panel .filter-actions {
  margin-top: 8px;
  display: flex;
  gap: 8px;
  align-items: center;
}

.tree-loading {
  padding: 16px;
}

.filter-no-results {
  padding: 40px 16px;
  text-align: center;
}

.tree-node {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 4px 0;
}

.node-content {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
}

.node-label {
  font-size: 14px;
  color: var(--el-text-color-primary);
}

.comment {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.loading-icon {
  font-size: 14px;
  color: var(--el-color-primary);
  animation: rotate 1s linear infinite;
}

/* 高亮样式 */
.tree-node.is-highlighted {
  background: linear-gradient(135deg, var(--el-color-warning-light-9) 0%, var(--el-color-warning-light-8) 100%);
  border-radius: 6px;
  margin: 2px 0;
  padding: 4px 8px;
  border: 1px solid var(--el-color-warning-light-7);
  box-shadow: 0 2px 8px rgba(255, 193, 7, 0.2);
}

.tree-node.is-highlighted .node-label {
  color: var(--el-color-warning-dark-2);
  font-weight: 600;
}

.tree-node.is-highlighted .comment {
  color: var(--el-color-warning-dark-2);
}

@keyframes rotate {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}

.right-panel {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.toolbar {
  padding: 16px 20px;
  border-bottom: 1px solid var(--el-border-color-light);
  background: linear-gradient(135deg, var(--el-bg-color) 0%, var(--el-fill-color-light) 100%);
  display: flex;
  justify-content: space-between;
  align-items: center;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.08);
  border-radius: 0 0 12px 12px;
}

.toolbar-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.toolbar-left .el-button {
  border-radius: 8px;
  font-weight: 500;
  transition: all 0.3s ease;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.toolbar-left .el-button:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.15);
}

.toolbar-right {
  display: flex;
  align-items: center;
}

.current-selection {
  font-size: 14px;
  color: var(--el-text-color-primary);
  background: linear-gradient(135deg, var(--el-color-success-light-9) 0%, var(--el-color-success-light-8) 100%);
  padding: 8px 16px;
  border-radius: 8px;
  font-weight: 500;
  border: 1px solid var(--el-color-success-light-7);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.query-tabs {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.query-tabs :deep(.el-tabs__content) {
  flex: 1;
  overflow: hidden;
}

.query-tabs :deep(.el-tab-pane) {
  height: 100%;
}

.tab-content {
  height: 100%;
  padding: 16px;
  overflow: auto;
}

.no-tabs {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .left-panel {
    width: 250px;
  }

  .left-panel.collapsed {
    width: 0;
    overflow: hidden;
    border-right: none;
  }
}

/* 暗色主题适配 */
.sql-query-page.dark {
  background-color: var(--el-bg-color-page);
}

.left-panel.dark {
  background-color: var(--el-bg-color);
  border-right-color: var(--el-border-color);
}

.panel-header.dark {

}

.toolbar.dark {
  background-color: var(--el-bg-color-page);
  border-bottom-color: var(--el-border-color);
}

/* 暗夜主题树组件点击状态样式 */
.sql-query-page.dark :deep(.el-tree) {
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

/* 白天主题树组件点击状态样式 */
.sql-query-page:not(.dark) :deep(.el-tree) {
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

/* 右键菜单样式 */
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
</style>
