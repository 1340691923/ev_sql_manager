<!-- 条件组组件 -->
<template>
  <div class="filter-group" :class="{ 'is-nested': isNested }">
    <div class="relation-editor">
      <!-- 逻辑关系指示器 -->
      <div class="relation-relation">
        <em class="relation-relation-line" />
        <div
          v-if="group.filts && group.filts.length > 1 && group.filterType === 'COMPOUND'"
          class="relation-relation-value"
          :data-relation="group.relation"
          @click="toggleRelation"
          title="点击切换且/或"
        >
          {{ group.relation }}
        </div>
      </div>

      <!-- 主要内容区域 -->
      <div class="relation-main">
        <div v-for="(item, index) in group.filts" :key="'row-' + index" class="relation-row">
          <template v-if="item.filterType === 'SIMPLE'">
            <div class="action-row">
              <div class="action-left">
                <FilterCondition
                  :condition="item"
                  :columns="columns"
                  @update:condition="updateCondition(index, $event)"
                />
              </div>
              <div class="action-right">
                <el-button-group>
                  <el-button
                    type="text"
                    class="action-btn convert-btn"
                    @click="convertToNested(index)"
                    title="转为二级条件"
                  >
                    <el-icon><FolderAdd /></el-icon>
                  </el-button>
                  <el-button
                    type="text"
                    class="action-btn remove-btn"
                    @click="removeCondition(index)"
                    title="删除条件"
                  >
                    <el-icon><Delete /></el-icon>
                  </el-button>
                </el-button-group>
              </div>
            </div>
          </template>
          <template v-else>
            <!-- 第二层：只允许SIMPLE -->
            <div class="nested-relation-editor">
              <div class="relation-relation">
                <div class="relation-relation-sub">◆</div>
                <em class="relation-relation-line-sub" />
                <div
                  class="relation-relation-value"
                  :data-relation="item.relation"
                  @click="toggleNestedRelation(index)"
                  title="点击切换且/或"
                >
                  {{ item.relation }}
                </div>
              </div>
              <div class="relation-main">
                <div v-for="(sub, subIdx) in item.filts" :key="'sub-' + subIdx" class="action-row">
                  <div class="action-left">
                    <FilterCondition
                      :condition="sub"
                      :columns="columns"
                      @update:condition="updateNestedCondition(index, subIdx, $event)"
                    />
                  </div>
                  <div class="action-right">
                    <el-button-group>
                      <el-button
                        type="text"
                        class="action-btn add-condition-btn"
                        @click="addNestedCondition(index)"
                        title="增加条件"
                      >
                        <el-icon><Filter /></el-icon>
                      </el-button>
                      <el-button
                        type="text"
                        class="action-btn remove-btn"
                        @click="removeNestedItem(index, subIdx)"
                        title="删除条件"
                      >
                        <el-icon><Delete /></el-icon>
                      </el-button>
                    </el-button-group>
                  </div>
                </div>
              </div>
            </div>
          </template>
        </div>
        <!-- 第一层增加条件按钮 -->
        <div class="global-add-condition">
          <el-button
            type="text"
            class="footadd-btn"
            @click="addCondition"
          >
            <el-icon><Filter /></el-icon>
            <span>增加条件</span>
          </el-button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Delete, Filter, FolderAdd } from '@element-plus/icons-vue'
import FilterCondition from './FilterCondition.vue'
import type { Column } from '../types/sql'

const props = defineProps({
  group: {
    type: Object,
    required: true
  },
  columns: {
    type: Array,
    required: true
  },
  isNested: Boolean,
  level: {
    type: Number,
    default: 1
  }
})

const emit = defineEmits([
  'remove',
  'update:group'
])

const addCondition = () => {
  if (props.group.filterType === 'SIMPLE') {
    emit('update:group', {
      filterType: 'COMPOUND',
      relation: '且',
      filts: [
        { ...props.group },
        {
          filterType: 'SIMPLE',
          columnName: '',
          comparator: 'eq',
          ftv: ''
        }
      ]
    })
  } else if (props.group.filterType === 'COMPOUND') {
    emit('update:group', {
      ...props.group,
      filts: [
        ...props.group.filts,
        {
          filterType: 'SIMPLE',
          columnName: '',
          comparator: 'eq',
          ftv: ''
        }
      ]
    })
  }
}

const addNestedCondition = (index: number) => {
  console.log('addNestedCondition called with index:', index)
  console.log('props.group.filts:', props.group.filts)
  console.log('props.group.filts[index]:', props.group.filts[index])

  const newFilts = [...props.group.filts]
  const currentItem = newFilts[index]

  // 确保当前项是COMPOUND类型且有filts数组
  if (currentItem.filterType === 'COMPOUND' && Array.isArray(currentItem.filts)) {
    newFilts[index] = {
      ...currentItem,
      filts: [
        ...currentItem.filts,
        {
          filterType: 'SIMPLE',
          columnName: '',
          comparator: 'eq',
          ftv: ''
        }
      ]
    }

    console.log('Updated filts:', newFilts)

    emit('update:group', {
      ...props.group,
      filts: newFilts
    })
  } else {
    console.error('Invalid item type or missing filts array:', currentItem)
  }
}

const removeCondition = (index: number) => {
  const newFilts = [...props.group.filts]
  newFilts.splice(index, 1)
  emit('update:group', {
    ...props.group,
    filts: newFilts
  })
}

const removeNestedItem = (index: number, subIdx: number) => {
  const newFilts = [...props.group.filts]
  const currentCompound = newFilts[index]

  // 移除指定条件
  const remainingFilts = currentCompound.filts.filter((_: any, i: number) => i !== subIdx)

  // 如果只剩一个条件，转换为SIMPLE
  if (remainingFilts.length === 1) {
    newFilts[index] = {
      filterType: 'SIMPLE',
      columnName: remainingFilts[0].columnName,
      comparator: remainingFilts[0].comparator,
      ftv: remainingFilts[0].ftv
    }
  } else {
    // 否则保持COMPOUND，更新filts
    newFilts[index] = {
      ...currentCompound,
      filts: remainingFilts
    }
  }

  emit('update:group', {
    ...props.group,
    filts: newFilts
  })
}

const updateCondition = (index: number, condition: any) => {
  const newFilts = [...props.group.filts]
  newFilts[index] = condition
  emit('update:group', {
    ...props.group,
    filts: newFilts
  })
}

const updateNestedCondition = (index: number, subIdx: number, condition: any) => {
  const newFilts = [...props.group.filts]
  newFilts[index] = {
    ...newFilts[index],
    filts: newFilts[index].filts.map((item: any, i: number) => i === subIdx ? condition : item)
  }
  emit('update:group', {
    ...props.group,
    filts: newFilts
  })
}

const toggleRelation = () => {
  emit('update:group', {
    ...props.group,
    relation: props.group.relation === '且' ? '或' : '且'
  })
}

const toggleNestedRelation = (index: number) => {
  const newFilts = [...props.group.filts]
  newFilts[index] = {
    ...newFilts[index],
    relation: newFilts[index].relation === '且' ? '或' : '且'
  }
  emit('update:group', {
    ...props.group,
    filts: newFilts
  })
}

const convertToNested = (index: number) => {
  const currentItem = props.group.filts[index]
  const newFilts = [...props.group.filts]

  // 将当前SIMPLE条件转换为COMPOUND
  newFilts[index] = {
    filterType: 'COMPOUND',
    relation: '且',
    filts: [
      {
        filterType: 'SIMPLE',
        columnName: currentItem.columnName,
        comparator: currentItem.comparator,
        ftv: currentItem.ftv
      },
      {
        filterType: 'SIMPLE',
        columnName: '',
        comparator: 'eq',
        ftv: ''
      }
    ]
  }

  emit('update:group', {
    ...props.group,
    filts: newFilts
  })
}

const convertNestedToNested = (index: number, subIdx: number) => {
  const currentItem = props.group.filts[index].filts[subIdx]
  const newFilts = [...props.group.filts]

  // 将当前SIMPLE条件转换为COMPOUND
  newFilts[index] = {
    ...newFilts[index],
    filts: [
      ...newFilts[index].filts.filter((_: any, i: number) => i !== subIdx),
      {
        filterType: 'COMPOUND',
        relation: '且',
        filts: [
          {
            filterType: 'SIMPLE',
            columnName: currentItem.columnName,
            comparator: currentItem.comparator,
            ftv: currentItem.ftv
          },
          {
            filterType: 'SIMPLE',
            columnName: '',
            comparator: 'eq',
            ftv: ''
          }
        ]
      }
    ]
  }

  emit('update:group', {
    ...props.group,
    filts: newFilts
  })
}
</script>

<style scoped>
.filter-group {
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 16px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.05);
  transition: all 0.3s ease;
  overflow: visible;
}

.filter-group:hover {
  box-shadow: 0 4px 8px rgba(0, 0, 0, 0.1);
  border-color: #c0c4cc;
}

.is-nested {
  margin-left: 24px;
  border-left: 4px solid #409eff;
  background: #f8f9fa;
}

.relation-editor {
  position: relative;
  display: flex;
  width: 100%;
  overflow: visible;
}

.relation-relation {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-start;
  width: 24px;
  margin-right: 4px;
}

.relation-relation-line {
  position: absolute;
  top: 0;
  left: 12px;
  width: 1px;
  height: 100%;
  background-color: #d9dfe6;
  transition: all 0.3s ease;
}

.relation-relation-value {
  position: absolute;
  top: 50%;
  left: 0;
  width: 24px;
  height: 24px;
  margin-top: -12px;
  color: #3d90ff;
  font-size: 12px;
  line-height: 22px;
  text-align: center;
  background-color: #fff;
  border: 1px solid #d9dfe6;
  border-radius: 2px;
  cursor: pointer;
  transition: all 0.3s ease;
  z-index: 10;
}

.relation-relation-value[data-relation="或"] {
  color: #e6a23c;
  border-color: #e6a23c;
}

.relation-relation:hover .relation-relation-line {
  background-color: #3d90ff;
}

.relation-relation:hover .relation-relation-value {
  background-color: #3d90ff;
  color: white;
  border-color: #3d90ff;
}

.relation-relation:hover .relation-relation-value[data-relation="或"] {
  background-color: #e6a23c;
  color: white;
  border-color: #e6a23c;
}

.relation-main {
  flex-grow: 1;
  flex-shrink: 1;
  flex-basis: 0%;
  position: relative;
  overflow: visible;
}

.relation-row {
  min-height: 40px;
  margin-top: 4px;
  padding: 0 4px 0 8px;
  transition: all 0.3s ease;
  position: relative;
  overflow: visible;
}

.relation-row .action-row {
  align-items: center;
  justify-content: flex-start;
}

.filter-condition-wrapper {
  padding: 0;
}

.action-row {

  position: relative;
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  min-height: 32px;
  padding: 2px 4px;
  border-radius: 6px;
  border: 1px solid #e4e7ed;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
  transition: all 0.3s ease;
}

.action-row:hover {
  box-shadow: 0 0 3px 0 #1890ff;
  border-color: #1890ff;
}

.action-left {
  display: flex;
  align-items: center;
  flex: 1;
}

.action-right {
  display: flex;
  align-items: center;
}

.action-btn {
  width: 32px;
  height: 32px;
  padding: 0;
  border-radius: 4px;
  transition: all 0.3s ease;
  color: #67729d;
}

.action-btn:hover {
  color: orangered;
}

.add-condition-btn {
  color: #ffb300;
}

.add-condition-btn:hover {
  background: rgba(255, 179, 0, 0.1);
  color: #ff9800;
}

.add-group-btn {
  color: #67c23a;
}

.add-group-btn:hover {
  background: rgba(103, 194, 58, 0.1);
}

.remove-btn {
  color: #f56c6c;
}

.remove-btn:hover {
  background: rgba(245, 108, 108, 0.1);
}

.nested-relation-editor {
  display: flex;
  gap: 12px;
  padding: 0;
  position: relative;
  overflow: visible;
}

.relation-relation-sub {
  position: relative;
  top: -7px;
  left: 0.5px;
  z-index: 100;
  color: #a3acc5;
  font-size: 11px;
}

.relation-relation-line-sub {
  position: absolute;
  top: 13px;
  left: 12px;
  width: 1px;
  height: calc(100% - 10px);
  background-color: #d9dfe6;
  transition: all 0.3s ease;
}

.relation-relation:hover .relation-relation-line-sub {
  background-color: #3d90ff;
}

.relation-relation:hover .relation-relation-sub {
  color: #3d90ff;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .relation-editor {
    flex-direction: column;
    gap: 12px;
  }

  .relation-relation {
    min-width: auto;
    flex-direction: row;
    justify-content: center;
    width: 100%;
  }

  .relation-relation-line {
    width: 100%;
    height: 2px;
    margin: 0 8px;
    top: 50%;
    left: 0;
  }

  .relation-relation-value {
    position: relative;
    top: auto;
    left: auto;
    margin-top: 0;
  }

  .is-nested {
    margin-left: 16px;
  }

  .action-row {
    flex-direction: column;
    align-items: stretch;
  }

  .action-right {
    justify-content: center;
    margin-top: 8px;
  }
}

.global-add-condition {
  margin-top: 12px;
  padding-left: 8px;
  text-align: left;
}
.footadd-btn {
  color: #ffb300;
  font-weight: bold;
  font-size: 15px;
  display: flex;
  align-items: center;
  gap: 4px;
  transition: color 0.2s;
}
.footadd-btn:hover {
  color: #ff9800;
}
</style>
