# 树形组件点击问题修复

## 问题描述

在可视化查询界面中，点击数据库节点后没有请求对应的表接口，导致无法显示表列表。

## 问题原因

1. **懒加载配置问题**: 树组件设置了 `:expand-on-click-node="false"`，导致点击节点时不会自动展开
2. **事件处理不完整**: `handleNodeClick` 函数只处理了选择状态，没有触发懒加载逻辑

## 修复方案

### 1. 修改树组件配置

将 `:expand-on-click-node="false"` 改为 `:expand-on-click-node="true"`，使点击节点时自动展开。

```vue
<el-tree
  :expand-on-click-node="true"  <!-- 修改这里 -->
  :lazy="true"
  :load="loadNode"
  @node-click="handleNodeClick"
>
```

### 2. 简化事件处理函数

由于树组件现在会自动处理展开逻辑，`handleNodeClick` 函数只需要处理选择状态：

```javascript
// 处理树节点点击
const handleNodeClick = (data: any, node: any) => {
  if (data.type === 'database') {
    selectedDatabase.value = data.label;
    selectedTable.value = '';
    columns.value = [];
    return;
  }
  
  if (data.type === 'table') {
    selectedDatabase.value = data.databaseName;
    selectedTable.value = data.label;
    return;
  }
};
```

## 修复效果

### 修复前
- 点击数据库节点不会展开
- 需要手动点击展开图标才能加载表数据
- 用户体验不佳

### 修复后
- 点击数据库节点自动展开并加载表数据
- 点击表节点自动展开并加载字段数据
- 用户体验流畅

## 工作流程

1. **点击数据库节点**
   - 树组件自动展开节点
   - 触发 `loadNode` 函数加载表数据
   - 设置 `selectedDatabase` 状态

2. **点击表节点**
   - 树组件自动展开节点
   - 触发 `loadNode` 函数加载字段数据
   - 设置 `selectedDatabase` 和 `selectedTable` 状态

3. **懒加载机制**
   - 使用缓存避免重复请求
   - 支持加载状态显示
   - 错误处理和重试机制

## 技术细节

### 懒加载配置
```javascript
// 树组件配置
:lazy="true"                    // 启用懒加载
:load="loadNode"               // 指定加载函数
:expand-on-click-node="true"   // 点击时自动展开
```

### 缓存机制
```javascript
// 缓存表数据
const tableCache = ref<Map<string, any[]>>(new Map())
const loadingCache = ref<Set<string>>(new Set())

// 缓存键格式
const cacheKey = `${dataSourceId}_${databaseName}`
```

### 加载状态
```javascript
// 设置加载状态
node.data.loading = true
loadingCache.value.add(cacheKey)

// 清除加载状态
node.data.loading = false
loadingCache.value.delete(cacheKey)
```

## 测试验证

### 测试步骤
1. 打开可视化查询界面
2. 点击任意数据库节点
3. 验证是否自动展开并显示表列表
4. 点击任意表节点
5. 验证是否自动展开并显示字段列表

### 预期结果
- 数据库节点点击后立即展开并显示表
- 表节点点击后立即展开并显示字段
- 加载过程中显示加载图标
- 缓存机制避免重复请求

## 注意事项

1. **数据源选择**: 确保已选择数据源，否则会显示警告
2. **网络连接**: 确保网络连接正常，否则加载会失败
3. **权限控制**: 确保用户有访问数据库和表的权限
4. **缓存清理**: 刷新时会清空缓存，重新加载数据

## 相关文件

- `frontend/src/views/sql_query/index.vue` - 主要修改文件
- `frontend/src/api/sql_query.ts` - API接口文件
- `frontend/src/components/SqlQueryBuilder.vue` - 查询构建器组件 