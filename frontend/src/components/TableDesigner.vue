<template>
  <div class="table-designer" :class="themeClass">

    <el-form ref="formRef" :model="tableForm" :rules="rules" label-width="120px">
      <!-- 数据库选择 -->
      <el-form-item label="数据库" prop="databaseName">
        <el-select filterable v-model="tableForm.databaseName" placeholder="请选择数据库">
          <el-option
            v-for="db in databases"
            :key="db.name"
            :label="db.name"
            :value="db.name"
          />
        </el-select>
      </el-form-item>
      <!-- 表基本信息 -->
      <el-form-item label="表名" prop="tableName">
        <el-input v-model="tableForm.tableName" placeholder="请输入表名" />
      </el-form-item>
      <el-form-item label="表注释" prop="tableComment">
        <el-input v-model="tableForm.tableComment" placeholder="请输入表注释" />
      </el-form-item>

      <!-- 字段列表 -->
      <div class="fields-container">
        <div class="fields-header">
          <h3>字段列表</h3>
          <el-button type="primary" @click="addField">
            <el-icon><Plus /></el-icon>
            添加字段
          </el-button>
        </div>

        <el-table :data="tableForm.fields" border style="width: 100%">
          <!-- 字段名 -->
          <el-table-column label="字段名" min-width="150">
            <template #default="{ row }">
              <el-input v-model="row.name" placeholder="字段名" />
            </template>
          </el-table-column>

          <!-- 数据类型 -->
          <el-table-column label="数据类型" min-width="200">
            <template #default="{ row }">
              <div class="type-config">
                <el-select v-model="row.dataType" placeholder="选择类型" @change="handleTypeChange($event, row)">
                  <el-option-group
                    v-for="group in dataTypeGroups"
                    :key="group.label"
                    :label="group.label"
                  >
                    <el-option
                      v-for="type in group.types"
                      :key="type.name"
                      :label="type.name"
                      :value="type.name"
                    />
                  </el-option-group>
                </el-select>
                <el-input
                  v-if="row.showLength"
                  v-model="row.length"
                  placeholder="长度"
                  class="length-input"
                />
                <el-input
                  v-if="row.showScale"
                  v-model="row.scale"
                  placeholder="小数位"
                  class="scale-input"
                />
              </div>
            </template>
          </el-table-column>

          <!-- 是否为空 -->
          <el-table-column label="允许为空" width="100" align="center">
            <template #default="{ row }">
              <el-switch v-model="row.nullable" />
            </template>
          </el-table-column>

          <!-- 键 -->
          <el-table-column label="键" width="120">
            <template #default="{ row }">
              <el-select v-model="row.key" placeholder="选择键类型">
                <el-option label="无" value="" />
                <el-option label="主键" value="PRI" />
                <el-option label="唯一键" value="UNI" />
                <el-option label="索引" value="MUL" />
              </el-select>
            </template>
          </el-table-column>

          <!-- 默认值 -->
          <el-table-column label="默认值" min-width="150">
            <template #default="{ row, $index }">
              <el-select
                v-if="!row.customDefault"
                v-model="row.defaultValue"
                placeholder="选择默认值"
                @change="handleDefaultChange($event, row)"
              >
                <el-option label="无" value="" />
                <el-option label="NULL" value="NULL" />
                <el-option label="空字符串" value="EMPTY_STRING" />
                <el-option label="0" value="ZERO" />
                <el-option label="自定义" value="CUSTOM" />
                <el-option
                  v-if="row.dataType.toUpperCase() === 'TIMESTAMP'"
                  label="CURRENT_TIMESTAMP"
                  value="CURRENT_TIMESTAMP"
                />
              </el-select>
              <el-input
                v-else
                v-model="row.defaultValue"
                placeholder="输入默认值"
                @input="(event) => handleCustomDefaultInput(event, $index)"
                @blur="() => handleCustomDefaultBlur($index)"
              />
            </template>
          </el-table-column>

          <!-- 注释 -->
          <el-table-column label="注释" min-width="150">
            <template #default="{ row }">
              <el-input v-model="row.comment" placeholder="字段注释" />
            </template>
          </el-table-column>

          <!-- 操作 -->
          <el-table-column label="操作" width="180" fixed="right">
            <template #default="{ row, $index }">
              <el-button
                type="primary"
                link
                @click="copyField($index)"
              >
                <el-icon><CopyDocument /></el-icon>
                复制
              </el-button>
              <el-button
                type="danger"
                link
                @click="removeField($index)"
              >
                <el-icon><Delete /></el-icon>
                删除
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <!-- 索引设置 -->
      <div class="indexes-container">
        <div class="indexes-header">
          <h3>索引设置</h3>
          <el-button type="primary" @click="addIndex">
            <el-icon><Plus /></el-icon>
            添加索引
          </el-button>
        </div>

        <el-table :data="tableForm.indexes" border style="width: 100%">
          <!-- 索引名 -->
          <el-table-column label="索引名" min-width="150">
            <template #default="{ row }">
              <el-input v-model="row.name" placeholder="索引名" />
            </template>
          </el-table-column>

          <!-- 索引类型 -->
          <el-table-column label="类型" width="120">
            <template #default="{ row }">
              <el-select v-model="row.type" placeholder="选择类型">
                <el-option label="普通" value="INDEX" />
                <el-option label="唯一" value="UNIQUE" />
                <el-option label="全文" value="FULLTEXT" />
              </el-select>
            </template>
          </el-table-column>

          <!-- 索引字段 -->
          <el-table-column label="字段" min-width="200">
            <template #default="{ row }">
              <el-select
                v-model="row.columns"
                multiple
                collapse-tags
                placeholder="选择字段"
              >
                <el-option
                  v-for="field in tableForm.fields"
                  :key="field.name"
                  :label="field.name"
                  :value="field.name"
                />
              </el-select>
            </template>
          </el-table-column>

          <!-- 操作 -->
          <el-table-column label="操作" width="120" fixed="right">
            <template #default="{ $index }">
              <el-button
                type="danger"
                link
                @click="removeIndex($index)"
              >
                删除
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </el-form>

    <!-- 预览SQL -->
    <div class="sql-preview">
      <div class="preview-header">
        <h3>SQL预览</h3>
        <el-button type="primary" @click="copySql">
          <el-icon><CopyDocument /></el-icon>
          复制SQL
        </el-button>
      </div>
      <el-input
        v-model="sqlPreview"
        type="textarea"
        :rows="10"
        readonly
      />
    </div>

    <!-- 底部按钮 -->
    <div class="form-footer">
      <el-button @click="$emit('cancel')">取消</el-button>
      <el-button type="primary" @click="handleSubmit">确定</el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, watch, onMounted, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus, CopyDocument, Delete } from '@element-plus/icons-vue'
import { getDatabases, getColumns, getTables, getIndexes, exportTableStructure, exportTableData, exportTableDataCSV, exportDatabaseStructure } from '@/api/sql_panel'
import { sdk } from '@elasticview/plugin-sdk'

// 接收props
interface Props {
  defaultDatabase?: string
  mode?: 'create' | 'alter'  // 模式：create=创建表，alter=修改表
  tableName?: string        // 要修改的表名
}

const props = withDefaults(defineProps<Props>(), {
  defaultDatabase: '',
  mode: 'create',
  tableName: ''
})

// 主题和尺寸适配
const isDark = computed(() => sdk.isDarkTheme())
const themeClass = computed(() => ({
  'dark-theme': isDark.value,
  'light-theme': !isDark.value
}))

// 调试：监听props变化
watch(() => props.defaultDatabase, (newVal) => {
  console.log('TableDesigner props.defaultDatabase changed:', newVal)
}, { immediate: true })

watch(() => props.mode, (newVal) => {
  console.log('TableDesigner props.mode changed:', newVal)
}, { immediate: true })

watch(() => props.tableName, (newVal) => {
  console.log('TableDesigner props.tableName changed:', newVal)
}, { immediate: true })

// 原始表结构（用于比较变更）
const originalFields = ref<any[]>([])
const originalIndexes = ref<any[]>([])
const originalTableComment = ref('')

// 当前正在编辑的字段
const currentFieldBeingEdited = ref<any>(null)

// 数据库列表
const databases = ref<{ name: string }[]>([])

// 加载数据库列表
const loadDatabases = async () => {
  try {
    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }
    const response = await getDatabases(dataSourceId)
    console.log('数据库列表响应:', response)
    if (response.code === 0 && response.data) {
      databases.value = response.data
      console.log('数据库列表加载成功:', response.data)

      // 数据库列表加载完成后，如果当前没有选中数据库但有默认数据库，则自动选中
      if (!tableForm.databaseName && props.defaultDatabase) {
        const exists = response.data.some(db => db.name === props.defaultDatabase)
        if (exists) {
          tableForm.databaseName = props.defaultDatabase
          console.log('数据库列表加载完成后设置默认数据库:', props.defaultDatabase)
        }
      }
    } else {
      ElMessage.error(response.msg || '获取数据库列表失败')
    }
  } catch (error) {
    console.error('加载数据库列表失败:', error)
    ElMessage.error('获取数据库列表失败')
  }
}

// 加载表结构
const loadTableStructure = async () => {
  if (props.mode !== 'alter' || !props.tableName || !tableForm.databaseName) return

  try {
    const dataSourceId = sdk.GetSelectEsConnID()
    if (!dataSourceId) {
      ElMessage.warning('请先选择数据源')
      return
    }

    // 获取表信息（包括注释）
    const tableResponse = await getTables(dataSourceId, tableForm.databaseName)
    if (tableResponse.code === 0 && tableResponse.data) {
      const tableInfo = tableResponse.data.find(t => t.name === props.tableName)
      if (tableInfo) {
        originalTableComment.value = tableInfo.comment || ''
        tableForm.tableComment = tableInfo.comment || ''
      }
    }

    const response = await getColumns(dataSourceId, tableForm.databaseName, props.tableName)
    if (response.code === 0 && response.data) {
      // 转换字段结构
      const fields = response.data.map(col => ({
        name: col.name,
        dataType: col.dataType.toLowerCase().split('(')[0], // 从类型中提取基本类型
        length: col.dataType.match(/\((\d+)\)/)?.[1] || '', // 提取长度
        scale: col.dataType.match(/\(\d+,(\d+)\)/)?.[1] || '', // 提取小数位
        nullable: col.isNullable === 'YES',
        key: col.key || '',
        defaultValue: col.defaultValue || '',
        comment: col.comment || '',
        showLength: !!col.dataType.match(/\(\d+/), // 是否显示长度输入框
        showScale: !!col.dataType.match(/\(\d+,\d+\)/), // 是否显示小数位输入框
        customDefault: col.defaultValue && col.defaultValue !== 'NULL' && col.defaultValue !== 'CURRENT_TIMESTAMP',
        isNew: false,      // 标记是否是新字段
        isModified: false  // 标记是否被修改
      }))

      // 保存原始结构
      originalFields.value = JSON.parse(JSON.stringify(fields))

      // 设置当前表单数据
      tableForm.tableName = props.tableName
      tableForm.fields = fields

      // 加载索引信息
      try {
        const indexResponse = await getIndexes(dataSourceId, tableForm.databaseName, props.tableName)
        if (indexResponse.code === 0 && indexResponse.data) {
          // 转换索引数据格式
          const indexes = indexResponse.data.map((index: any) => ({
            name: index.name,
            type: index.nonUnique ? 'INDEX' : 'UNIQUE',
            columns: index.columns || []
          }))

          // 过滤掉主键索引（主键在字段中已经处理）
          const nonPrimaryIndexes = indexes.filter((index: any) => index.name !== 'PRIMARY')

          originalIndexes.value = JSON.parse(JSON.stringify(nonPrimaryIndexes))
          tableForm.indexes = nonPrimaryIndexes

          console.log('索引加载成功:', nonPrimaryIndexes)
        } else {
          originalIndexes.value = []
          tableForm.indexes = []
          console.log('没有找到索引或加载失败')
        }
      } catch (error) {
        console.error('加载索引失败:', error)
        originalIndexes.value = []
        tableForm.indexes = []
      }
    }
  } catch (error) {
    ElMessage.error('加载表结构失败')
  }
}

// 数据类型分组
const dataTypeGroups = [
  {
    label: '数值类型',
    types: [
      { name: 'TINYINT', length: true },
      { name: 'SMALLINT', length: true },
      { name: 'MEDIUMINT', length: true },
      { name: 'INT', length: true },
      { name: 'BIGINT', length: true },
      { name: 'FLOAT', length: true, scale: true },
      { name: 'DOUBLE', length: true, scale: true },
      { name: 'DECIMAL', length: true, scale: true }
    ]
  },
  {
    label: '字符串类型',
    types: [
      { name: 'CHAR', length: true },
      { name: 'VARCHAR', length: true },
      { name: 'TINYTEXT' },
      { name: 'TEXT' },
      { name: 'MEDIUMTEXT' },
      { name: 'LONGTEXT' }
    ]
  },
  {
    label: '日期和时间类型',
    types: [
      { name: 'DATE' },
      { name: 'TIME' },
      { name: 'DATETIME' },
      { name: 'TIMESTAMP' },
      { name: 'YEAR' }
    ]
  },
  {
    label: '二进制类型',
    types: [
      { name: 'BIT', length: true },
      { name: 'BINARY', length: true },
      { name: 'VARBINARY', length: true },
      { name: 'TINYBLOB' },
      { name: 'BLOB' },
      { name: 'MEDIUMBLOB' },
      { name: 'LONGBLOB' }
    ]
  }
]

// 表单数据
const tableForm = reactive({
  databaseName: '',
  tableName: '',
  tableComment: '',
  fields: [{
    name: 'id',
    dataType: 'INT',
    length: '11',
    scale: '',
    nullable: false,
    key: 'PRI',
    defaultValue: '',
    comment: '主键ID',
    showLength: true,
    showScale: false,
    customDefault: false
  }] as any[],
  indexes: [] as any[]
})

// 监听defaultDatabase变化，自动设置数据库
watch(() => props.defaultDatabase, (newDatabase) => {
  console.log('defaultDatabase watch triggered:', newDatabase, 'current tableForm.databaseName:', tableForm.databaseName)
  if (newDatabase && newDatabase !== tableForm.databaseName) {
    tableForm.databaseName = newDatabase
    console.log('设置默认数据库:', newDatabase)
  }
}, { immediate: true })

// 监听数据库列表变化，如果当前没有选中数据库但有默认数据库，则自动选中
watch(() => databases.value, (newDatabases) => {
  console.log('databases watch triggered:', newDatabases.length, 'defaultDatabase:', props.defaultDatabase, 'current tableForm.databaseName:', tableForm.databaseName)
  if (newDatabases.length > 0 && !tableForm.databaseName && props.defaultDatabase) {
    // 检查默认数据库是否在列表中
    const exists = newDatabases.some(db => db.name === props.defaultDatabase)
    if (exists) {
      tableForm.databaseName = props.defaultDatabase
      console.log('数据库列表加载完成，设置默认数据库:', props.defaultDatabase)
    }
  }
}, { deep: true })

// 监听tableName变化，自动设置表名
watch(() => props.tableName, (newTableName) => {
  if (newTableName && newTableName !== tableForm.tableName) {
    tableForm.tableName = newTableName
  }
}, { immediate: true })

// 表单规则
const rules = {
  databaseName: [
    { required: true, message: '请选择数据库', trigger: 'change' }
  ],
  tableName: [
    { required: true, message: '请输入表名', trigger: 'blur' },
    { pattern: /^[a-zA-Z][a-zA-Z0-9_]*$/, message: '表名必须以字母开头，只能包含字母、数字和下划线', trigger: 'blur' }
  ]
}

// SQL预览
const sqlPreview = ref('')

// 添加字段
const addField = () => {
  tableForm.fields.push({
    name: '',
    dataType: '',
    length: '',
    scale: '',
    nullable: true,
    key: '',
    defaultValue: '',
    comment: '',
    showLength: false,
    showScale: false,
    customDefault: false
  })
}

// 删除字段
const removeField = (index: number) => {
  tableForm.fields.splice(index, 1)
}

// 添加索引
const addIndex = () => {
  tableForm.indexes.push({
    name: '',
    type: 'INDEX',
    columns: []
  })
}

// 删除索引
const removeIndex = (index: number) => {
  tableForm.indexes.splice(index, 1)
}

// 处理数据类型变化
const handleTypeChange = (type: string, row: any) => {
  const typeInfo = dataTypeGroups
    .flatMap(group => group.types)
    .find(t => t.name === type)

  row.showLength = typeInfo?.length || false
  row.showScale = typeInfo?.scale || false

  if (!row.showLength) {
    row.length = ''
  }
  if (!row.showScale) {
    row.scale = ''
  }
}

// 处理默认值变化
const handleDefaultChange = (value: string, row: any) => {
  if (value === 'CUSTOM') {
    row.customDefault = true
    row.defaultValue = ''
  } else {
    row.customDefault = false
    // 保持选择的值，不转换为实际值
    row.defaultValue = value
  }
}

// 处理自定义默认值输入
const handleCustomDefaultInput = (event: Event, index: number) => {
  // 添加安全检查
  if (!event || !event.target) {
    return
  }
  
  const inputValue = (event.target as HTMLInputElement).value
  const row = tableForm.fields[index]
  
  if (row && row.customDefault && inputValue === '') {
    row.customDefault = false
    row.defaultValue = ''
  }
}

// 处理自定义默认值失焦
const handleCustomDefaultBlur = (index: number) => {
  const row = tableForm.fields[index]
  
  if (row && row.customDefault && row.defaultValue === '') {
    row.customDefault = false
    row.defaultValue = ''
  }
}

// 生成修改表的SQL
const generateAlterSql = () => {
  if (props.mode !== 'alter') return generateCreateSql()

  let sql = `ALTER TABLE \`${tableForm.tableName}\`\n`
  const alterParts: string[] = []

  // 1. 修改表注释
  if (tableForm.tableComment !== originalTableComment.value) {
    alterParts.push(`  COMMENT = '${tableForm.tableComment}'`)
  }

  // 2. 处理字段变更
  tableForm.fields.forEach((field: any, index: number) => {
    const originalField = originalFields.value.find(f => f.name === field.name)

    // 新增字段
    if (!originalField) {
      let addSql = `  ADD COLUMN \`${field.name}\` ${field.dataType}`
      if (field.length) {
        if (field.scale) {
          addSql += `(${field.length},${field.scale})`
        } else {
          addSql += `(${field.length})`
        }
      }
      addSql += field.nullable ? ' NULL' : ' NOT NULL'
      if (field.defaultValue !== undefined && field.defaultValue !== null) {
        if (field.defaultValue === 'NULL') {
          addSql += ' DEFAULT NULL'
        } else if (field.defaultValue === 'CURRENT_TIMESTAMP') {
          addSql += ' DEFAULT CURRENT_TIMESTAMP'
        } else if (field.defaultValue === 'EMPTY_STRING') {
          addSql += " DEFAULT ''"
        } else if (field.defaultValue === 'ZERO') {
          addSql += ' DEFAULT 0'
        } else if (field.customDefault) {
          addSql += ` DEFAULT '${field.defaultValue}'`
        }
      }
      if (field.comment) {
        addSql += ` COMMENT '${field.comment}'`
      }

      // 添加位置
      if (index === 0) {
        addSql += ' FIRST'
      } else {
        const prevField = tableForm.fields[index - 1]
        addSql += ` AFTER \`${prevField.name}\``
      }

      alterParts.push(addSql)
    }
    // 修改字段
    else if (JSON.stringify(field) !== JSON.stringify(originalField)) {
      let modifySql = `  MODIFY COLUMN \`${field.name}\` ${field.dataType}`
      if (field.length) {
        if (field.scale) {
          modifySql += `(${field.length},${field.scale})`
        } else {
          modifySql += `(${field.length})`
        }
      }
      modifySql += field.nullable ? ' NULL' : ' NOT NULL'
      if (field.defaultValue !== undefined && field.defaultValue !== null) {
        if (field.defaultValue === 'NULL') {
          modifySql += ' DEFAULT NULL'
        } else if (field.defaultValue === 'CURRENT_TIMESTAMP') {
          modifySql += ' DEFAULT CURRENT_TIMESTAMP'
        } else if (field.defaultValue === 'EMPTY_STRING') {
          modifySql += " DEFAULT ''"
        } else if (field.defaultValue === 'ZERO') {
          modifySql += ' DEFAULT 0'
        } else if (field.customDefault) {
          modifySql += ` DEFAULT '${field.defaultValue}'`
        }
      }
      if (field.comment) {
        modifySql += ` COMMENT '${field.comment}'`
      }

      // 添加位置
      if (index === 0) {
        modifySql += ' FIRST'
      } else {
        const prevField = tableForm.fields[index - 1]
        modifySql += ` AFTER \`${prevField.name}\``
      }

      alterParts.push(modifySql)
    }
  })

  // 3. 处理删除的字段
  originalFields.value.forEach(originalField => {
    const fieldExists = tableForm.fields.some(f => f.name === originalField.name)
    if (!fieldExists) {
      alterParts.push(`  DROP COLUMN \`${originalField.name}\``)
    }
  })

  // 4. 处理主键变更
  const originalPrimaryKey = originalFields.value.find(f => f.key === 'PRI')
  const newPrimaryKey = tableForm.fields.find(f => f.key === 'PRI')
  if (originalPrimaryKey?.name !== newPrimaryKey?.name) {
    if (originalPrimaryKey) {
      alterParts.push('  DROP PRIMARY KEY')
    }
    if (newPrimaryKey) {
      alterParts.push(`  ADD PRIMARY KEY (\`${newPrimaryKey.name}\`)`)
    }
  }

  // 5. 处理索引变更
  // 处理删除的索引
  originalIndexes.value.forEach(originalIndex => {
    const indexExists = tableForm.indexes.some(i => i.name === originalIndex.name)
    if (!indexExists) {
      alterParts.push(`  DROP INDEX \`${originalIndex.name}\``)
    }
  })

  // 处理新增和修改的索引
  tableForm.indexes.forEach(index => {
    const originalIndex = originalIndexes.value.find(i => i.name === index.name)

    // 新增索引
    if (!originalIndex) {
      const indexType = index.type === 'UNIQUE' ? 'UNIQUE INDEX' :
                       index.type === 'FULLTEXT' ? 'FULLTEXT INDEX' : 'INDEX'
      const columns = index.columns.map((col: string) => `\`${col}\``).join(',')
      alterParts.push(`  ADD ${indexType} \`${index.name}\` (${columns})`)
    }
    // 修改索引
    else if (JSON.stringify(index) !== JSON.stringify(originalIndex)) {
      // 先删除旧索引
      alterParts.push(`  DROP INDEX \`${index.name}\``)
      // 再添加新索引
      const indexType = index.type === 'UNIQUE' ? 'UNIQUE INDEX' :
                       index.type === 'FULLTEXT' ? 'FULLTEXT INDEX' : 'INDEX'
      const columns = index.columns.map((col: string) => `\`${col}\``).join(',')
      alterParts.push(`  ADD ${indexType} \`${index.name}\` (${columns})`)
    }
  })

  sql += alterParts.join(',\n')
  sql += ';'
  return sql
}

// 生成创建表的SQL
const generateCreateSql = () => {
  let sql = `CREATE TABLE \`${tableForm.tableName}\` (\n`

  // 添加字段定义
  const fieldDefinitions = tableForm.fields.map(field => {
    let def = `  \`${field.name}\` ${field.dataType}`

    // 添加长度和小数位
    if (field.length) {
      if (field.scale) {
        def += `(${field.length},${field.scale})`
      } else {
        def += `(${field.length})`
      }
    }

    // 是否允许为空
    def += field.nullable ? ' NULL' : ' NOT NULL'

    // 默认值
    if (field.defaultValue !== undefined && field.defaultValue !== null) {
      if (field.defaultValue === 'NULL') {
        def += ' DEFAULT NULL'
      } else if (field.defaultValue === 'CURRENT_TIMESTAMP') {
        def += ' DEFAULT CURRENT_TIMESTAMP'
      } else if (field.defaultValue === 'EMPTY_STRING') {
        def += " DEFAULT ''"
      } else if (field.defaultValue === 'ZERO') {
        def += ' DEFAULT 0'
      } else if (field.customDefault) {
        def += ` DEFAULT '${field.defaultValue}'`
      }
    }

    // 添加注释
    if (field.comment) {
      def += ` COMMENT '${field.comment}'`
    }

    return def
  })

  // 添加主键
  const primaryKey = tableForm.fields.find(f => f.key === 'PRI')
  if (primaryKey) {
    fieldDefinitions.push(`  PRIMARY KEY (\`${primaryKey.name}\`)`)
  }

  // 添加唯一键和索引
  tableForm.indexes.forEach(index => {
    const indexType = index.type === 'UNIQUE' ? 'UNIQUE INDEX' :
                     index.type === 'FULLTEXT' ? 'FULLTEXT INDEX' : 'INDEX'
    const columns = index.columns.map((col: string) => `\`${col}\``).join(',')
    fieldDefinitions.push(`  ${indexType} \`${index.name}\` (${columns})`)
  })

  sql += fieldDefinitions.join(',\n')
  sql += '\n)'

  // 添加表注释
  if (tableForm.tableComment) {
    sql += ` COMMENT='${tableForm.tableComment}'`
  }

  sql += ';'
  return sql
}

// 监听表单变化，更新SQL预览
watch([() => tableForm.tableName, () => tableForm.tableComment, () => tableForm.fields, () => tableForm.indexes], () => {
  if (tableForm.tableName && tableForm.fields.length > 0) {
    sqlPreview.value = props.mode === 'alter' ? generateAlterSql() : generateCreateSql()
  } else {
    sqlPreview.value = ''
  }
}, { deep: true })

// 监听数据库变化，重新加载表结构
watch(() => tableForm.databaseName, () => {
  if (props.mode === 'alter' && props.tableName) {
    loadTableStructure()
  }
})

// 复制SQL
const copySql = async () => {
  if (!sqlPreview.value) {
    ElMessage.warning('没有可复制的SQL')
    return
  }

  try {
    await navigator.clipboard.writeText(sqlPreview.value)
    ElMessage.success('SQL已复制到剪贴板')
  } catch (error) {
    ElMessage.error('复制失败')
  }
}

// 复制字段
const copyField = (index: number) => {
  const sourceField = tableForm.fields[index]
  const newField = {
    ...JSON.parse(JSON.stringify(sourceField)), // 深拷贝
    name: `${sourceField.name}_copy`, // 修改字段名
    key: sourceField.key === 'PRI' ? '' : sourceField.key // 如果是主键，则清除主键标识
  }
  tableForm.fields.splice(index + 1, 0, newField) // 在原字段后插入新字段
  ElMessage.success('复制字段成功')
}

// 提交表单
const handleSubmit = () => {
  if (!tableForm.databaseName) {
    ElMessage.warning('请选择数据库')
    return
  }

  if (!tableForm.tableName) {
    ElMessage.warning('请输入表名')
    return
  }

  if (tableForm.fields.length === 0) {
    ElMessage.warning('请至少添加一个字段')
    return
  }

  // 验证字段名
  const invalidField = tableForm.fields.find(f => !f.name || !f.dataType)
  if (invalidField) {
    ElMessage.warning('请完善字段信息')
    return
  }

  // 验证索引
  const invalidIndex = tableForm.indexes.find(i => !i.name || i.columns.length === 0)
  if (invalidIndex) {
    ElMessage.warning('请完善索引信息')
    return
  }

  // 发出提交事件
  emit('submit', {
    sql: sqlPreview.value,
    tableInfo: { ...tableForm },
    databaseName: tableForm.databaseName
  })
}

// 定义事件
const emit = defineEmits<{
  (e: 'submit', data: { sql: string, tableInfo: any, databaseName: string }): void
  (e: 'cancel'): void
}>()

// 在组件挂载时加载数据
onMounted(() => {
  console.log('TableDesigner mounted, props:', {
    defaultDatabase: props.defaultDatabase,
    mode: props.mode,
    tableName: props.tableName
  })
  console.log('TableDesigner current tableForm.databaseName:', tableForm.databaseName)
  loadDatabases()
  loadTableStructure()
})

// 当前选中的节点
const currentNode = ref<any>(null)

// 处理节点点击
const handleNodeClick = (data: any, node: any) => {
  currentNode.value = node
  console.log('Selected node:', node)
}

// 处理数据库导出
const handleDatabaseExport = async () => {
  try {
    if (!currentNode.value || currentNode.value.level !== 1) return

    await exportDatabaseStructure(
      sdk.GetSelectEsConnID(),
      currentNode.value.data.name
    )
    ElMessage.success('数据库表结构导出成功')
  } catch (error) {
    console.error('Export error:', error)
    ElMessage.error('导出失败')
  }
}

// 处理表导出
const handleTableExport = async (type: 'structure' | 'data' | 'csv') => {
  try {
    if (!currentNode.value || currentNode.value.level !== 2) return

    const database = currentNode.value.parent.data.name
    const table = currentNode.value.data.name

    switch (type) {
      case 'structure':
        await exportTableStructure(sdk.GetSelectEsConnID(), database, table)
        ElMessage.success('表结构导出成功')
        break
      case 'data':
        await exportTableData(sdk.GetSelectEsConnID(), database, table)
        ElMessage.success('表数据导出成功')
        break
      case 'csv':
        await exportTableDataCSV(sdk.GetSelectEsConnID(), database, table)
        ElMessage.success('CSV导出成功')
        break
    }
  } catch (error) {
    console.error('Export error:', error)
    ElMessage.error('导出失败')
  }
}
</script>

<style scoped lang="scss">
.table-designer {
  height: 100%;
}

.el-container {
  height: 100%;
}

.el-aside {
  border-right: 1px solid #dcdfe6;
  padding: 10px;
}

.operation-area {
  padding: 20px;
}

.el-divider {
  margin: 16px 0;
}

.el-button-group {
  margin-top: 10px;
}

.el-button-group .el-button {
  margin-right: 10px;
}

.fields-container,
.indexes-container {
  margin-top: 20px;

  .fields-header,
  .indexes-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 16px;

    h3 {
      margin: 0;
    }
  }
}

.type-config {
  display: flex;
  gap: 8px;

  .length-input,
  .scale-input {
    width: 80px;
  }
}

.sql-preview {
  margin-top: 20px;

  .preview-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 16px;

    h3 {
      margin: 0;
    }
  }
}

.form-footer {
  margin-top: 20px;
  text-align: right;
}

// 主题适配
.dark-theme {
  // 暗夜主题树组件点击状态样式
  :deep(.el-tree) {
    .el-tree-node.is-current > .el-tree-node__content {
      background-color: #f5f5f5 !important; /* light gray background */
      color: #ff6b35 !important; /* orange-red text */
    }

    .el-tree-node.is-current > .el-tree-node__content .custom-tree-node {
      color: #ff6b35 !important; /* orange-red text */
    }
  }
}

.light-theme {
  // 白天主题树组件点击状态样式
  :deep(.el-tree) {
    .el-tree-node.is-current > .el-tree-node__content {
      background-color: #f5f5f5 !important; /* gray background */
      color: #ff6b35 !important; /* orange-red text */
    }

    .el-tree-node.is-current > .el-tree-node__content .custom-tree-node {
      color: #ff6b35 !important; /* orange-red text */
    }
  }
}
</style>
