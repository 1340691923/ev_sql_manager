# Vue组件卸载错误修复

## 错误描述

```
chunk-ZMRK3E62.js?v=0f090dd7:6357 Uncaught (in promise) TypeError: Cannot read properties of null (reading 'type')
    at unmountComponent (chunk-ZMRK3E62.js?v=0f090dd7:6357:18)
    at unmount (chunk-ZMRK3E62.js?v=0f090dd7:6264:7)
    at unmountChildren (chunk-ZMRK3E62.js?v=0f090dd7:6389:7)
    at unmount (chunk-ZMRK3E62.js?v=0f090dd7:6288:9)
    at unmountChildren (chunk-ZMRK3E62.js?v=0f090dd7:6389:7)
    at unmount (chunk-ZMRK3E62.js?v=0f090dd7:6288:9)
    at unmountComponent (chunk-ZMRK3E62.js?v=0f090dd7:6369:7)
    at unmount (chunk-ZMRK3E62.js?v=0f090dd7:6264:7)
    at patch (chunk-ZMRK3E62.js?v=0f090dd7:5072:7)
    at patchKeyedChildren (chunk-ZMRK3E62.js?v=0f090dd7:6139:11)
```

## 错误原因分析

这个错误是Vue组件在卸载过程中出现的，主要原因包括：

1. **异步操作未完成**: 组件卸载时还有异步操作（如API请求、定时器等）在进行
2. **响应式数据访问**: 组件卸载后仍然尝试访问已经销毁的响应式数据
3. **事件监听器未清理**: 组件卸载时还有事件监听器没有正确清理
4. **状态管理问题**: 组件状态在卸载过程中被意外修改

## 修复方案

### 1. 添加安全检查

在所有可能访问响应式数据的地方添加null检查：

```javascript
// 修复前
deletingRows.value.delete(idValue)

// 修复后
if (deletingRows.value) {
  deletingRows.value.delete(idValue)
}
```

### 2. 组件卸载清理

使用`onUnmounted`钩子函数清理组件状态：

```javascript
onUnmounted(() => {
  // 清理所有状态
  if (selectedRows.value) {
    selectedRows.value = []
  }
  if (deletingRows.value) {
    deletingRows.value.clear()
  }
  // ... 其他清理逻辑
})
```

### 3. 异步操作保护

在异步操作中添加组件挂载状态检查：

```javascript
const isMounted = ref(true)

onUnmounted(() => {
  isMounted.value = false
})

// 在异步操作中检查
if (isMounted.value) {
  // 执行操作
}
```

## 具体修复内容

### SqlResult组件修复

1. **删除操作保护**
   ```javascript
   // 添加安全检查
   if (deletingRows.value) {
     deletingRows.value.delete(idValue)
   }
   ```

2. **批量删除保护**
   ```javascript
   // 添加安全检查
   if (!selectedRows.value || selectedRows.value.length === 0) {
     ElMessage.warning('请先选择要删除的记录')
     return
   }
   ```

3. **选择变化保护**
   ```javascript
   // 添加安全检查
   if (selectedRows.value !== undefined) {
     selectedRows.value = selection || []
   }
   ```

4. **新增操作保护**
   ```javascript
   // 添加安全检查
   if (!props.result || !addForm.value) {
     return
   }
   ```

5. **组件卸载清理**
   ```javascript
   onUnmounted(() => {
     // 清理所有状态
     if (selectedRows.value) {
       selectedRows.value = []
     }
     if (deletingRows.value) {
       deletingRows.value.clear()
     }
     // ... 其他清理逻辑
   })
   ```

### SqlQueryBuilder组件修复

1. **组件卸载清理**
   ```javascript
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
   ```

## 预防措施

### 1. 响应式数据访问

始终在访问响应式数据前检查其是否存在：

```javascript
// 好的做法
if (someRef.value) {
  someRef.value.someProperty = newValue
}

// 避免的做法
someRef.value.someProperty = newValue
```

### 2. 异步操作管理

在异步操作中检查组件是否仍然挂载：

```javascript
const isMounted = ref(true)

onUnmounted(() => {
  isMounted.value = false
})

const handleAsyncOperation = async () => {
  try {
    const result = await someAsyncOperation()
    if (isMounted.value) {
      // 只有在组件仍然挂载时才更新状态
      updateState(result)
    }
  } catch (error) {
    if (isMounted.value) {
      handleError(error)
    }
  }
}
```

### 3. 事件监听器清理

确保在组件卸载时清理所有事件监听器：

```javascript
const eventListeners = []

onMounted(() => {
  const listener = () => { /* 处理事件 */ }
  window.addEventListener('resize', listener)
  eventListeners.push({ element: window, event: 'resize', listener })
})

onUnmounted(() => {
  eventListeners.forEach(({ element, event, listener }) => {
    element.removeEventListener(event, listener)
  })
})
```

### 4. 定时器清理

清理所有定时器：

```javascript
const timers = []

onMounted(() => {
  const timer = setInterval(() => {
    // 定时器逻辑
  }, 1000)
  timers.push(timer)
})

onUnmounted(() => {
  timers.forEach(timer => clearInterval(timer))
})
```

## 测试验证

### 测试场景

1. **快速切换页面**: 在组件加载过程中快速切换到其他页面
2. **网络请求中断**: 在网络请求过程中切换页面
3. **长时间操作**: 执行长时间操作时切换页面
4. **并发操作**: 同时执行多个操作时切换页面

### 验证方法

1. **控制台检查**: 确保没有错误信息
2. **内存泄漏检查**: 使用浏览器开发工具检查内存使用
3. **功能测试**: 确保功能仍然正常工作
4. **性能测试**: 确保性能没有明显下降

## 最佳实践

1. **始终使用onUnmounted**: 在组件卸载时清理所有资源
2. **添加安全检查**: 在访问响应式数据前检查其存在性
3. **管理异步操作**: 确保异步操作在组件卸载时被正确取消
4. **使用TypeScript**: 利用类型检查避免空值访问
5. **错误边界**: 使用错误边界捕获和处理错误

## 相关文件

- `frontend/src/components/SqlResult.vue` - 主要修复文件
- `frontend/src/components/SqlQueryBuilder.vue` - 次要修复文件
- `frontend/ERROR_FIX.md` - 本文档 