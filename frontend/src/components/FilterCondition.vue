<!-- 单个过滤条件组件 -->
<template>
  <div class="filter-condition">
    <div class="condition-content">
      <el-row :gutter="12" align="middle">
        <el-col :span="8">
          <el-select 
            v-model="condition.columnName" 
            placeholder="选择字段" 
            @change="handleColumnChange"
            class="condition-select"
            filterable
          >
            <el-option 
              v-for="col in columns" 
              :key="col.name" 
              :label="getColumnLabel(col)" 
              :value="col.name"
            />
          </el-select>

        </el-col>
        <el-col :span="6">
          <el-select 
            v-model="condition.comparator" 
            placeholder="选择操作符"
            class="condition-select"
            @change="handleComparatorChange"
          >
            <el-option label="等于" value="eq" />
            <el-option label="不等于" value="neq" />
            <el-option label="包含" value="in" />
            <el-option label="模糊查询" value="like" v-if="isStringColumn || !currentColumn" />
            <el-option label="模糊查询(开头)" value="likeStart" v-if="isStringColumn || !currentColumn" />
            <el-option label="模糊查询(结尾)" value="likeEnd" v-if="isStringColumn || !currentColumn" />
            <el-option label="时间范围" value="datetime" v-if="isDateTimeColumn || !currentColumn" />
            <el-option label="大于" value="gt" v-if="isNumberOrDateColumn || !currentColumn" />
            <el-option label="大于等于" value="gte" v-if="isNumberOrDateColumn || !currentColumn" />
            <el-option label="小于" value="lt" v-if="isNumberOrDateColumn || !currentColumn" />
            <el-option label="小于等于" value="lte" v-if="isNumberOrDateColumn || !currentColumn" />
            <el-option label="为空" value="isNull" />
            <el-option label="不为空" value="isNotNull" />
            <el-option label="在范围内" value="range" v-if="isNumberOrDateColumn || !currentColumn" />
          </el-select>
        </el-col>
        <el-col :span="10">
          <!-- 普通输入框 -->
          <el-input 
            v-if="!isSpecialOperator && !isRangeOperator && !isInOperator && !isDateTimeOperator"
            v-model="condition.ftv" 
            placeholder="输入值"
            class="condition-input"
          />
          <!-- 包含操作符的多选输入 -->
          <el-select
            v-if="isInOperator"
            v-model="condition.ftv"
            multiple
            filterable
            allow-create
            default-first-option
            placeholder="输入值，按Enter添加"
            class="condition-input"
            @change="handleInValueAdd"
            @keyup.enter="handleInEnter"
            ref="inSelectRef"
          >
            <el-option
              v-for="item in condition.ftv"
              :key="item"
              :label="item"
              :value="item"
            />
          </el-select>
          <!-- 范围选择 -->
          <template v-if="isRangeOperator">
            <div class="range-input">
              <el-input v-model="condition.ftv[0]" placeholder="最小值" class="range-input-item" />
              <span class="range-separator">至</span>
              <el-input v-model="condition.ftv[1]" placeholder="最大值" class="range-input-item" />
            </div>
          </template>
          
          <!-- 时间选择器 -->
          <template v-if="isDateTimeOperator">
            <div class="datetime-input">
              <el-date-picker
                v-model="condition.ftv"
                type="datetimerange"
                range-separator="至"
                start-placeholder="开始时间"
                end-placeholder="结束时间"
                format="YYYY-MM-DD HH:mm:ss"
                value-format="YYYY-MM-DD HH:mm:ss"
                class="datetime-picker"
                @change="handleDateTimeChange"
                :clearable="false"
                :editable="false"
                :shortcuts="datetimeShortcuts"
              />
            </div>
          </template>
        </el-col>
      </el-row>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, nextTick } from 'vue'
import type { Column } from '@/types/sql'

const props = defineProps<{
  condition: {
    columnName: string
    comparator: string
    ftv: any
  }
  columns: Column[]
}>()

const emit = defineEmits<{
  (e: 'update:condition', value: any): void
}>()

// 获取当前选中的列
const currentColumn = computed(() => {
  const column = props.columns.find(col => col.name === props.condition.columnName)
  console.log('当前选中列:', props.condition.columnName, column)
  if (column) {
    console.log('字段对象完整结构:', JSON.stringify(column, null, 2))
  }
  return column
})

// 判断是否为字符串类型的列
const isStringColumn = computed(() => {
  const column = currentColumn.value
  // 尝试使用type或dataType属性
  const columnType = column?.type || column?.dataType
  const isString = column && columnType && ['varchar', 'char', 'text', 'longtext', 'mediumtext', 'tinytext'].includes(columnType.toLowerCase())
  console.log('是否为字符串类型:', isString, columnType)
  return isString
})

// 判断是否为数字或日期类型的列
const isNumberOrDateColumn = computed(() => {
  const column = currentColumn.value
  // 尝试使用type或dataType属性
  const columnType = column?.type || column?.dataType
  const isNumberOrDate = column && columnType && [
    'int', 'bigint', 'smallint', 'tinyint', 'mediumint',
    'decimal', 'float', 'double', 'numeric',
    'date', 'datetime', 'timestamp', 'time', 'year'
  ].includes(columnType.toLowerCase())
  console.log('是否为数字或日期类型:', isNumberOrDate, columnType)
  return isNumberOrDate
})

// 判断是否为时间类型的列
const isDateTimeColumn = computed(() => {
  const column = currentColumn.value
  // 尝试使用type或dataType属性
  const columnType = column?.type || column?.dataType
  const isDateTime = column && columnType && [
    'date', 'datetime', 'timestamp', 'time'
  ].includes(columnType.toLowerCase())
  console.log('是否为时间类型:', isDateTime, columnType)
  return isDateTime
})

// 判断是否为特殊操作符（不需要值的操作符）
const isSpecialOperator = computed(() => {
  return ['isNull', 'isNotNull'].includes(props.condition.comparator)
})

// 判断是否为范围操作符
const isRangeOperator = computed(() => {
  return ['range'].includes(props.condition.comparator)
})

// 判断是否为包含操作符
const isInOperator = computed(() => {
  return ['in'].includes(props.condition.comparator)
})

// 判断是否为时间操作符
const isDateTimeOperator = computed(() => {
  return ['datetime'].includes(props.condition.comparator)
})

// 处理列变更
const handleColumnChange = () => {
  console.log('字段变更:', props.condition.columnName)
  console.log('当前操作符:', props.condition.comparator)
  console.log('是否为字符串类型:', isStringColumn.value)
  console.log('是否为数字或日期类型:', isNumberOrDateColumn.value)
  console.log('是否为时间类型:', isDateTimeColumn.value)
  
  // 重置值
  if (isRangeOperator.value) {
    props.condition.ftv = ['', '']
  } else if (isInOperator.value) {
    props.condition.ftv = []
  } else if (isDateTimeOperator.value) {
    // 设置默认最近7天
    const endDate = new Date()
    const startDate = new Date()
    startDate.setDate(endDate.getDate() - 7)
    
    // 格式化为 YYYY-MM-DD HH:mm:ss
    const formatDate = (date: Date) => {
      const year = date.getFullYear()
      const month = String(date.getMonth() + 1).padStart(2, '0')
      const day = String(date.getDate()).padStart(2, '0')
      const hours = String(date.getHours()).padStart(2, '0')
      const minutes = String(date.getMinutes()).padStart(2, '0')
      const seconds = String(date.getSeconds()).padStart(2, '0')
      return `${year}-${month}-${day} ${hours}:${minutes}:${seconds}`
    }
    
    props.condition.ftv = [
      formatDate(startDate),
      formatDate(endDate)
    ]
  } else {
    props.condition.ftv = ''
  }
  
  // 检查当前操作符是否适合新的字段类型，如果不适合则调整
  const currentComparator = props.condition.comparator
  let shouldChangeComparator = false
  
  if (isStringColumn.value) {
    // 字符串类型：如果当前操作符是数字相关的，需要调整
    if (['gt', 'gte', 'lt', 'lte', 'range', 'datetime'].includes(currentComparator)) {
      shouldChangeComparator = true
      props.condition.comparator = 'like'
      console.log('字符串类型：调整操作符为 like')
    }
  } else if (isDateTimeColumn.value) {
    // 时间类型：设置为时间范围操作符
    if (!['datetime'].includes(currentComparator)) {
      shouldChangeComparator = true
      props.condition.comparator = 'datetime'
      console.log('时间类型：调整操作符为 datetime')
    }
  } else if (isNumberOrDateColumn.value) {
    // 数字/日期类型：如果当前操作符是字符串相关的，需要调整
    if (['like', 'likeStart', 'likeEnd', 'datetime'].includes(currentComparator)) {
      shouldChangeComparator = true
      props.condition.comparator = 'eq'
      console.log('数字/日期类型：调整操作符为 eq')
    }
  } else {
    // 其他类型：默认使用等于
    if (['like', 'likeStart', 'likeEnd', 'gt', 'gte', 'lt', 'lte', 'range', 'datetime'].includes(currentComparator)) {
      shouldChangeComparator = true
      props.condition.comparator = 'eq'
      console.log('其他类型：调整操作符为 eq')
    }
  }
  
  // 如果是首次设置或者需要调整操作符
  if (!currentComparator || shouldChangeComparator) {
    if (isStringColumn.value) {
      props.condition.comparator = 'like'
    } else if (isDateTimeColumn.value) {
      props.condition.comparator = 'datetime'
    } else if (isNumberOrDateColumn.value) {
      props.condition.comparator = 'eq'
    } else {
      props.condition.comparator = 'eq'
    }
  }
  
  console.log('最终操作符:', props.condition.comparator)
  
  // 触发更新事件
  emit('update:condition', { ...props.condition })
}

// 监听操作符变化
const handleComparatorChange = () => {
  // 当操作符变为包含时，确保ftv是数组
  if (isInOperator.value && !Array.isArray(props.condition.ftv)) {
    props.condition.ftv = []
  } else if (isRangeOperator.value && !Array.isArray(props.condition.ftv)) {
    props.condition.ftv = ['', '']
  } else if (isDateTimeOperator.value && !Array.isArray(props.condition.ftv)) {
    // 设置默认最近7天
    const endDate = new Date()
    const startDate = new Date()
    startDate.setDate(endDate.getDate() - 7)
    
    // 格式化为 YYYY-MM-DD HH:mm:ss
    const formatDate = (date: Date) => {
      const year = date.getFullYear()
      const month = String(date.getMonth() + 1).padStart(2, '0')
      const day = String(date.getDate()).padStart(2, '0')
      const hours = String(date.getHours()).padStart(2, '0')
      const minutes = String(date.getMinutes()).padStart(2, '0')
      const seconds = String(date.getSeconds()).padStart(2, '0')
      return `${year}-${month}-${day} ${hours}:${minutes}:${seconds}`
    }
    
    props.condition.ftv = [
      formatDate(startDate),
      formatDate(endDate)
    ]
  } else if (!isInOperator.value && !isRangeOperator.value && !isDateTimeOperator.value && !isSpecialOperator.value && Array.isArray(props.condition.ftv)) {
    props.condition.ftv = ''
  }
  
  // 触发更新事件
  emit('update:condition', { ...props.condition })
}

// 引用
const inSelectRef = ref()

// 时间选择器快捷选项
const datetimeShortcuts = [
  {
    text: '最近1小时',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setTime(start.getTime() - 3600 * 1000)
      return [start, end]
    }
  },
  {
    text: '最近24小时',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setTime(start.getTime() - 3600 * 1000 * 24)
      return [start, end]
    }
  },
  {
    text: '最近7天',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setDate(start.getDate() - 7)
      return [start, end]
    }
  },
  {
    text: '最近30天',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setDate(start.getDate() - 30)
      return [start, end]
    }
  },
  {
    text: '最近3个月',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setMonth(start.getMonth() - 3)
      return [start, end]
    }
  },
  {
    text: '最近6个月',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setMonth(start.getMonth() - 6)
      return [start, end]
    }
  },
  {
    text: '最近1年',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setFullYear(start.getFullYear() - 1)
      return [start, end]
    }
  },
  {
    text: '今天',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setHours(0, 0, 0, 0)
      end.setHours(23, 59, 59, 999)
      return [start, end]
    }
  },
  {
    text: '昨天',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setDate(start.getDate() - 1)
      start.setHours(0, 0, 0, 0)
      end.setDate(end.getDate() - 1)
      end.setHours(23, 59, 59, 999)
      return [start, end]
    }
  },
  {
    text: '本周',
    value: () => {
      const end = new Date()
      const start = new Date()
      const day = start.getDay()
      const diff = start.getDate() - day + (day === 0 ? -6 : 1)
      start.setDate(diff)
      start.setHours(0, 0, 0, 0)
      end.setHours(23, 59, 59, 999)
      return [start, end]
    }
  },
  {
    text: '本月',
    value: () => {
      const end = new Date()
      const start = new Date()
      start.setDate(1)
      start.setHours(0, 0, 0, 0)
      end.setHours(23, 59, 59, 999)
      return [start, end]
    }
  }
]

// 处理包含操作符的值添加
const handleInValueAdd = () => {
  // 触发更新事件
  emit('update:condition', { ...props.condition })
}

// 处理Enter键事件
const handleInEnter = () => {
  // 清空输入框的值
  if (inSelectRef.value) {
    // 获取select组件内部的输入框并清空
    const input = inSelectRef.value.$el.querySelector('.el-select__input')
    if (input) {
      input.value = ''
    }
  }
}

// 生成字段标签（字段名/备注）
const getColumnLabel = (column: Column): string => {
  if (column.comment && column.comment.trim()) {
    return `${column.name} / ${column.comment}`
  }
  return column.name
}

// 处理时间选择器变化
const handleDateTimeChange = () => {
  // 触发更新事件
  emit('update:condition', { ...props.condition })
}
</script>

<style scoped>
.filter-condition {
  display: inline-block;
  min-height: 32px;
  padding-bottom: 2px;
  white-space: normal;
  width: 100%;
}

.condition-content {
  position: relative;
}

.condition-select {
  width: 100%;
}

.condition-select :deep(.el-input__wrapper) {
  border-radius: 6px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.condition-select :deep(.el-input__wrapper:hover) {
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.15);
}

.condition-input {
  width: 100%;
}

.condition-input :deep(.el-input__wrapper) {
  border-radius: 6px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.condition-input :deep(.el-input__wrapper:hover) {
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.15);
}

.range-input {
  display: flex;
  align-items: center;
  gap: 8px;
}

.range-input-item {
  flex: 1;
}

.range-input-item :deep(.el-input__wrapper) {
  border-radius: 6px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.range-input-item :deep(.el-input__wrapper:hover) {
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.15);
}

.range-separator {
  color: #909399;
  font-weight: 500;
  padding: 0 4px;
  white-space: nowrap;
}

.datetime-input {
  width: 100%;
}

.datetime-picker {
  width: 100%;
}

.datetime-picker :deep(.el-input__wrapper) {
  border-radius: 6px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.datetime-picker :deep(.el-input__wrapper:hover) {
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.15);
}

/* 响应式设计 */
@media (max-width: 768px) {
  .range-input {
    flex-direction: column;
    gap: 8px;
  }
  
  .range-separator {
    text-align: center;
  }
}
</style> 