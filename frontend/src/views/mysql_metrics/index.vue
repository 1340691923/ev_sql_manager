<!-- MySQL指标监控页面 -->
<template>
  <div class="mysql-metrics" :class="themeClass">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-content">
        <div class="title-section">
          <el-icon class="title-icon"><Monitor /></el-icon>
          <h1 class="page-title">MySQL 性能监控</h1>
        </div>
        <div class="header-actions">
          <el-switch
            v-model="autoRefresh"
            :size="componentSize"
            active-text="自动刷新"
            inactive-text="手动刷新"
            @change="handleAutoRefreshChange"
          />
          <div class="refresh-info">
            <div class="last-refresh-time" v-if="lastUpdateTime">
              最后刷新: {{ formatTime(lastUpdateTime) }}
            </div>
            <div class="auto-refresh-status" v-if="autoRefresh">
              <el-tag type="success" :size="componentSize">
                自动刷新中 ({{ autoRefreshCountdown }}s)
              </el-tag>
            </div>
          </div>
          <el-button
            type="primary"
            :size="componentSize"
            @click="refreshMetrics"
            :loading="loading"
            :disabled="loading"
            :icon="Refresh"
          >
            {{ loading ? '刷新中...' : '刷新' }}
          </el-button>
        </div>
      </div>
    </div>

    <!-- 概览卡片 -->
    <div class="overview-cards">
      <el-row :gutter="20">
        <template v-if="!loading && hasData">
          <el-col :span="6">
            <el-card class="metric-card connection-card" shadow="hover">
              <div class="card-content">
                <div class="metric-icon">
                  <el-icon><Link /></el-icon>
                </div>
                <div class="metric-info">
                  <div class="metric-value">{{ metrics.connectionMetrics?.activeConnections || 0 }}</div>
                  <div class="metric-label">活跃连接</div>
                </div>
              </div>
            </el-card>
          </el-col>
          <el-col :span="6">
            <el-card class="metric-card query-card" shadow="hover">
              <div class="card-content">
                <div class="metric-icon">
                  <el-icon><Histogram /></el-icon>
                </div>
                <div class="metric-info">
                  <div class="metric-value">{{ (metrics.queryMetrics?.queriesPerSecond || 0).toFixed(2) }}</div>
                  <div class="metric-label">QPS</div>
                </div>
              </div>
            </el-card>
          </el-col>
          <el-col :span="6">
            <el-card class="metric-card innodb-card" shadow="hover">
              <div class="card-content">
                <div class="metric-icon">
                  <el-icon><PieChart /></el-icon>
                </div>
                <div class="metric-info">
                  <div class="metric-value">{{ (metrics.innodbMetrics?.bufferPoolHitRate || 0).toFixed(1) }}%</div>
                  <div class="metric-label">缓冲池命中率</div>
                </div>
              </div>
            </el-card>
          </el-col>
          <el-col :span="6">
            <el-card class="metric-card replication-card" shadow="hover">
              <div class="card-content">
                <div class="metric-icon">
                  <el-icon><Share /></el-icon>
                </div>
                <div class="metric-info">
                  <div class="metric-value">{{ metrics.replicationMetrics?.replicationLag || 0 }}s</div>
                  <div class="metric-label">主从延迟</div>
                </div>
              </div>
            </el-card>
          </el-col>
        </template>

        <!-- 骨架屏 - 概览卡片 -->
        <template v-else-if="loading">
          <el-col :span="6" v-for="i in 4" :key="`skeleton-${i}`">
            <el-card class="metric-card skeleton-card" shadow="hover">
              <div class="card-content">
                <el-skeleton-item variant="circle" style="width: 48px; height: 48px;" />
                <div class="metric-info">
                  <el-skeleton-item variant="h3" style="width: 60px; height: 28px;" />
                  <el-skeleton-item variant="text" style="width: 80px; height: 16px; margin-top: 8px;" />
                </div>
              </div>
            </el-card>
          </el-col>
        </template>
      </el-row>
    </div>

    <!-- 详细指标 -->
    <el-card class="metrics-card" shadow="never">
      <template #header>
        <div class="card-header">
          <span class="header-title">
            <el-icon><Document /></el-icon>
            详细指标
          </span>
          <div class="last-update" v-if="lastUpdateTime && !loading">
            最后更新: {{ formatTime(lastUpdateTime) }}
          </div>
        </div>
      </template>

      <!-- 内容区域 -->
      <template v-if="loading">
        <!-- 骨架屏 - 详细指标 -->
        <div class="skeleton-details">
          <el-skeleton :rows="6" animated />
          <el-skeleton :rows="4" animated style="margin-top: 20px;" />
          <el-skeleton :rows="5" animated style="margin-top: 20px;" />
        </div>
      </template>

      <!-- 连接指标 -->
      <el-collapse v-else v-model="activeNames" class="metrics-collapse">
        <el-collapse-item title="连接与线程" name="1">
          <template #title>
            <div class="collapse-title">
              <el-icon><Link /></el-icon>
              <span>连接与线程</span>
            </div>
          </template>
          <el-descriptions :column="3" border class="metric-descriptions">
            <el-descriptions-item label="当前活跃连接数">
              <span class="metric-value-text">{{ metrics.connectionMetrics?.activeConnections || 0 }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="最大连接数">
              <span class="metric-value-text">{{ metrics.connectionMetrics?.maxConnections || 0 }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="历史连接总数">
              <span class="metric-value-text">{{ metrics.connectionMetrics?.totalConnections || 0 }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="当前线程数">
              <span class="metric-value-text">{{ metrics.connectionMetrics?.threadsConnected || 0 }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="活跃线程数">
              <span class="metric-value-text">{{ metrics.connectionMetrics?.threadsRunning || 0 }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="已创建线程数">
              <span class="metric-value-text">{{ metrics.connectionMetrics?.threadsCreated || 0 }}</span>
            </el-descriptions-item>
          </el-descriptions>
        </el-collapse-item>

        <!-- 查询性能 -->
        <el-collapse-item title="查询性能" name="2">
          <template #title>
            <div class="collapse-title">
              <el-icon><Histogram /></el-icon>
              <span>查询性能</span>
            </div>
          </template>
          <el-descriptions :column="3" border class="metric-descriptions">
            <el-descriptions-item label="每秒查询量">
              <span class="metric-value-text">{{ (metrics.queryMetrics?.queriesPerSecond || 0).toFixed(2) }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="总查询数">
              <span class="metric-value-text">{{ metrics.queryMetrics?.totalQueries || 0 }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="慢查询数">
              <span class="metric-value-text">{{ metrics.queryMetrics?.slowQueries || 0 }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="未使用索引查询数">
              <span class="metric-value-text">{{ metrics.queryMetrics?.queriesNoIndex || 0 }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="查询缓存命中率">
              <span class="metric-value-text">{{ (metrics.queryMetrics?.queryCacheHitRate || 0).toFixed(2) }}%</span>
            </el-descriptions-item>
          </el-descriptions>
        </el-collapse-item>

        <!-- InnoDB指标 -->
        <el-collapse-item title="InnoDB性能" name="3">
          <template #title>
            <div class="collapse-title">
              <el-icon><PieChart /></el-icon>
              <span>InnoDB性能</span>
            </div>
          </template>
          <el-descriptions :column="3" border class="metric-descriptions">
            <el-descriptions-item label="缓冲池命中率">
              <span class="metric-value-text">{{ (metrics.innodbMetrics?.bufferPoolHitRate || 0).toFixed(2) }}%</span>
            </el-descriptions-item>
            <el-descriptions-item label="脏页比例">
              <span class="metric-value-text">{{ (metrics.innodbMetrics?.bufferPoolDirtyPages || 0).toFixed(2) }}%</span>
            </el-descriptions-item>
            <el-descriptions-item label="读取行数">
              <span class="metric-value-text">{{ metrics.innodbMetrics?.rowsRead || 0 }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="写入行数">
              <span class="metric-value-text">{{ metrics.innodbMetrics?.rowsWritten || 0 }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="死锁次数">
              <span class="metric-value-text">{{ metrics.innodbMetrics?.deadlockCount || 0 }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="重做日志写入量">
              <span class="metric-value-text">{{ formatBytes(metrics.innodbMetrics?.redoLogBytes || 0) }}</span>
            </el-descriptions-item>
          </el-descriptions>
        </el-collapse-item>

        <!-- 系统资源 -->
        <el-collapse-item title="系统资源" name="4">
          <template #title>
            <div class="collapse-title">
              <el-icon><Cpu /></el-icon>
              <span>系统资源</span>
            </div>
          </template>
          <el-descriptions :column="3" border class="metric-descriptions">
            <el-descriptions-item label="Buffer Pool大小">
              <span class="metric-value-text">{{ formatBytes(metrics.systemMetrics?.bufferPoolSize || 0) }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="临时表内存">
              <span class="metric-value-text">{{ formatBytes(metrics.systemMetrics?.tempTableMemory || 0) }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="数据文件大小">
              <span class="metric-value-text">{{ formatBytes(metrics.systemMetrics?.dataFileSize || 0) }}</span>
            </el-descriptions-item>
          </el-descriptions>
        </el-collapse-item>

        <!-- 主从复制 -->
        <el-collapse-item title="主从复制" name="5">
          <template #title>
            <div class="collapse-title">
              <el-icon><Share /></el-icon>
              <span>主从复制</span>
            </div>
          </template>
          <el-descriptions :column="3" border class="metric-descriptions">
            <el-descriptions-item label="主从延迟">
              <span class="metric-value-text">{{ metrics.replicationMetrics?.replicationLag || 0 }}秒</span>
            </el-descriptions-item>
            <el-descriptions-item label="IO线程状态">
                          <el-tag :type="metrics.replicationMetrics?.slaveIORunning ? 'success' : 'danger'" :size="componentSize">
                {{ metrics.replicationMetrics?.slaveIORunning ? '运行中' : '停止' }}
              </el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="SQL线程状态">
                          <el-tag :type="metrics.replicationMetrics?.slaveSQLRunning ? 'success' : 'danger'" :size="componentSize">
                {{ metrics.replicationMetrics?.slaveSQLRunning ? '运行中' : '停止' }}
              </el-tag>
            </el-descriptions-item>
          </el-descriptions>
        </el-collapse-item>

        <!-- 网络流量 -->
        <el-collapse-item title="网络流量" name="6">
          <template #title>
            <div class="collapse-title">
              <el-icon><Download /></el-icon>
              <span>网络流量</span>
            </div>
          </template>
          <el-descriptions :column="2" border class="metric-descriptions">
            <el-descriptions-item label="接收流量">
              <span class="metric-value-text">{{ formatBytes(metrics.networkMetrics?.bytesReceived || 0) }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="发送流量">
              <span class="metric-value-text">{{ formatBytes(metrics.networkMetrics?.bytesSent || 0) }}</span>
            </el-descriptions-item>
          </el-descriptions>
        </el-collapse-item>
      </el-collapse>
    </el-card>
  </div>
</template>

<script lang="ts">
import { defineComponent, ref, onMounted, onUnmounted, computed } from 'vue'
import { getMySQLMetrics, type MySQLMetricsResponse, type ApiResponse } from '@/api/mysql_metrics'
import { sdk } from '@elasticview/plugin-sdk'
import { ElMessage } from 'element-plus'
import {
  Monitor,
  Refresh,
  Link,
  Histogram,
  PieChart,
  Share,
  Document,
  Cpu,
  Download
} from '@element-plus/icons-vue'
import { ElSkeleton, ElSkeletonItem } from 'element-plus'

export default defineComponent({
  name: 'MySQLMetrics',
  components: {
    Monitor,
    Refresh,
    Link,
    Histogram,
    PieChart,
    Share,
    Document,
    Cpu,
    Download,
    ElSkeleton,
    ElSkeletonItem
  },
  setup() {
    // 获取SDK尺寸枚举
    const SizeEnum = sdk.getSizeEnum()

    // 主题适配
    const isDark = computed(() => sdk.isDarkTheme())
    const themeClass = computed(() => ({
      'dark-theme': isDark.value,
      'light-theme': !isDark.value
    }))

    // 尺寸适配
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

    const metrics = ref<MySQLMetricsResponse>({} as MySQLMetricsResponse)
    const activeNames = ref(['1', '2', '3', '4', '5', '6'])
    const loading = ref(false)
    const autoRefresh = ref(false)
    const lastUpdateTime = ref<Date | null>(null)
    const refreshInterval = ref<number | null>(null)
    const dataSourceId = ref<number | null>(null)
    const timeUpdateInterval = ref<number | null>(null)
    const isComponentMounted = ref(true)

    // 计算是否有数据
    const hasData = computed(() => {
      return Object.keys(metrics.value).length > 0
    })

    // 强制更新时间显示（用于响应式更新）
    const forceUpdate = ref(0)

    // 自动刷新倒计时
    const autoRefreshCountdown = ref(0)

    const refreshMetrics = async () => {
      const currentDataSourceId = sdk.GetSelectEsConnID()

      if (!currentDataSourceId) {
        ElMessage.error('请先选择数据源')
        return
      }

      dataSourceId.value = currentDataSourceId
      loading.value = true

      // 设置超时保护，防止loading状态卡住
      const timeoutId = setTimeout(() => {
        if (loading.value && isComponentMounted.value) {
          loading.value = false
          ElMessage.warning('请求超时，请重试')
        }
      }, 30000) // 30秒超时

      try {
        const response = await getMySQLMetrics(currentDataSourceId)

        clearTimeout(timeoutId)

        // 检查组件是否仍然挂载
        if (!isComponentMounted.value) {
          return
        }


        // 检查响应中的业务状态码
        if (response.code !== 0) {
          // 业务错误，显示错误信息
          const errorMessage = response.msg || '获取MySQL指标失败'
          ElMessage.error(errorMessage)
          return
        }

        metrics.value = response.data
        lastUpdateTime.value = new Date()
        ElMessage.success('指标获取成功')
      } catch (error) {
        clearTimeout(timeoutId)

        // 检查组件是否仍然挂载
        if (!isComponentMounted.value) {
          return
        }

        console.error('获取MySQL指标失败:', error)

        // 显示具体的错误信息（网络错误等）
        let errorMessage = '获取MySQL指标失败'
        if (error && typeof error === 'object') {
          // 处理axios错误响应
          if ('response' in error && error.response) {
            const response = error.response
            if (response.data && response.data.msg) {
              // 后端返回的错误消息在msg字段中
              errorMessage = response.data.msg
            } else if (response.data && response.data.message) {
              errorMessage = response.data.message
            } else if (response.status) {
              errorMessage = `获取MySQL指标失败: HTTP ${response.status}`
            }
          }
          // 处理网络错误
          else if ('message' in error && error.message) {
            errorMessage = `获取MySQL指标失败: ${error.message}`
          }
        }

        ElMessage.error(errorMessage)
      } finally {
        if (isComponentMounted.value) {
          loading.value = false
        }
      }
    }

    const handleAutoRefreshChange = (value: boolean) => {
      if (value) {
        // 开启自动刷新
        autoRefreshCountdown.value = 10 // 10秒倒计时

        refreshInterval.value = window.setInterval(async () => {
          // 检查数据源ID是否仍然有效
          const currentDataSourceId = sdk.GetSelectEsConnID()
          if (!currentDataSourceId) {
            // 如果数据源ID无效，关闭自动刷新
            autoRefresh.value = false
            if (refreshInterval.value) {
              clearInterval(refreshInterval.value)
              refreshInterval.value = null
            }
            ElMessage.warning('数据源已断开，自动刷新已停止')
            return
          }

          // 如果数据源ID发生变化，更新显示
          if (dataSourceId.value !== currentDataSourceId) {
            dataSourceId.value = currentDataSourceId
          }

          await refreshMetrics()
          autoRefreshCountdown.value = 10 // 重置倒计时
        }, 10000) // 10秒

        // 启动倒计时定时器
        const countdownInterval = setInterval(() => {
          if (autoRefresh.value && autoRefreshCountdown.value > 0) {
            autoRefreshCountdown.value--
          } else {
            clearInterval(countdownInterval)
          }
        }, 1000)

        ElMessage.success('已开启自动刷新（每10秒）')
      } else {
        // 关闭自动刷新
        if (refreshInterval.value) {
          clearInterval(refreshInterval.value)
          refreshInterval.value = null
        }
        autoRefreshCountdown.value = 0
        ElMessage.info('已关闭自动刷新')
      }
    }

    const formatBytes = (bytes: number) => {
      if (bytes === 0) return '0 B'
      const k = 1024
      const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
      const i = Math.floor(Math.log(bytes) / Math.log(k))
      return (bytes / Math.pow(k, i)).toFixed(2) + ' ' + sizes[i]
    }

    const formatTime = (date: Date) => {
      // 使用 forceUpdate 来触发响应式更新
      forceUpdate.value

      return date.toLocaleTimeString('zh-CN', {
        hour12: false,
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit'
      })
    }

    onMounted(() => {
      isComponentMounted.value = true
      refreshMetrics()

      // 启动时间更新定时器（每分钟更新一次）
      timeUpdateInterval.value = window.setInterval(() => {
        if (isComponentMounted.value) {
          forceUpdate.value++
        }
      }, 60000) // 每分钟更新一次
    })

    onUnmounted(() => {
      isComponentMounted.value = false

      // 清理定时器
      if (refreshInterval.value) {
        clearInterval(refreshInterval.value)
        refreshInterval.value = null
      }
      if (timeUpdateInterval.value) {
        clearInterval(timeUpdateInterval.value)
        timeUpdateInterval.value = null
      }

      // 重置状态
      loading.value = false
      autoRefresh.value = false
      autoRefreshCountdown.value = 0
    })

    return {
      metrics,
      activeNames,
      loading,
      autoRefresh,
      lastUpdateTime,
      dataSourceId,
      hasData,
      refreshMetrics,
      handleAutoRefreshChange,
      formatBytes,
      formatTime,
      autoRefreshCountdown,
      isDark,
      themeClass,
      componentSize
    }
  }
})
</script>

<style scoped>
.mysql-metrics {
  padding: 20px;
  min-height: 100vh;
  transition: all 0.3s ease;
}

/* 浅色主题 */
.light-theme {
  background: #f5f7fa;
}

/* 深色主题 */
.dark-theme {
  background: #1a1a1a;
  color: #ffffff;
}

.page-header {
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 20px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.light-theme .page-header {
  background: white;
}

.dark-theme .page-header {
  background: #2d2d2d;
  border: 1px solid #4d4d4d;
}

.header-content {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.title-section {
  display: flex;
  align-items: center;
  gap: 12px;
}

.title-icon {
  font-size: 24px;
  color: #409eff;
}

.page-title {
  margin: 0;
  font-size: 24px;
  font-weight: 600;
  transition: color 0.3s ease;
}

.light-theme .page-title {
  color: #303133;
}

.dark-theme .page-title {
  color: #ffffff;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 16px;
}

.refresh-info {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  min-width: 120px;
}

.last-refresh-time {
  font-size: 12px;
  white-space: nowrap;
  transition: color 0.3s ease;
}

.light-theme .last-refresh-time {
  color: #909399;
}

.dark-theme .last-refresh-time {
  color: #a0a0a0;
}

.auto-refresh-status {
  display: flex;
  align-items: center;
  gap: 4px;
}

.auto-refresh-status .el-tag {
  font-size: 11px;
  padding: 2px 6px;
}

.overview-cards {
  margin-bottom: 20px;
}

.metric-card {
  border-radius: 8px;
  transition: all 0.3s ease;
}

.metric-card:hover {
  transform: translateY(-2px);
}

.dark-theme .metric-card {
  background: #2d2d2d;
  border: 1px solid #4d4d4d;
}

.dark-theme .metric-card:hover {
  border-color: #666666;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.3);
}

.card-content {
  display: flex;
  align-items: center;
  gap: 16px;
}

.metric-icon {
  width: 48px;
  height: 48px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
}

.connection-card .metric-icon {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
}

.query-card .metric-icon {
  background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
  color: white;
}

.innodb-card .metric-icon {
  background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
  color: white;
}

.replication-card .metric-icon {
  background: linear-gradient(135deg, #43e97b 0%, #38f9d7 100%);
  color: white;
}

.metric-info {
  flex: 1;
}

.metric-value {
  font-size: 28px;
  font-weight: 700;
  line-height: 1;
  transition: color 0.3s ease;
}

.light-theme .metric-value {
  color: #303133;
}

.dark-theme .metric-value {
  color: #ffffff;
}

.metric-label {
  font-size: 14px;
  margin-top: 4px;
  transition: color 0.3s ease;
}

.light-theme .metric-label {
  color: #909399;
}

.dark-theme .metric-label {
  color: #a0a0a0;
}

.metrics-card {
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.dark-theme .metrics-card {
  background: #2d2d2d;
  border: 1px solid #4d4d4d;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
  font-weight: 600;
  transition: color 0.3s ease;
}

.light-theme .header-title {
  color: #303133;
}

.dark-theme .header-title {
  color: #ffffff;
}

.last-update {
  font-size: 12px;
  transition: color 0.3s ease;
}

.light-theme .last-update {
  color: #909399;
}

.dark-theme .last-update {
  color: #a0a0a0;
}

.metrics-collapse {
  border: none;
}

.collapse-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 500;
}

.metric-descriptions {
  margin: 16px 0;
  transition: all 0.3s ease;
}

.dark-theme .metric-descriptions {
  border-color: #4d4d4d;
}

.dark-theme :deep(.el-descriptions__body) {
  background-color: #2d2d2d;
}

.dark-theme :deep(.el-descriptions__table) {
  border-color: #4d4d4d;
}

.dark-theme :deep(.el-descriptions__cell) {
  border-color: #4d4d4d;
}

.metric-value-text {
  font-weight: 600;
  color: #409eff;
  transition: color 0.3s ease;
}

.dark-theme .metric-value-text {
  color: #66b3ff;
}

:deep(.el-collapse-item__header) {
  font-size: 16px;
  font-weight: 600;
  transition: all 0.3s ease;
}

.light-theme :deep(.el-collapse-item__header) {
  color: #303133;
  border-bottom: 1px solid #ebeef5;
}

.dark-theme :deep(.el-collapse-item__header) {
  color: #ffffff;
  border-bottom: 1px solid #4d4d4d;
}

:deep(.el-collapse-item__content) {
  padding: 20px;
}

:deep(.el-descriptions__label) {
  width: 140px;
  font-weight: 500;
  transition: color 0.3s ease;
}

.light-theme :deep(.el-descriptions__label) {
  color: #606266;
}

.dark-theme :deep(.el-descriptions__label) {
  color: #a0a0a0;
}

:deep(.el-descriptions__content) {
  font-weight: 500;
  transition: color 0.3s ease;
}

.light-theme :deep(.el-descriptions__content) {
  color: #303133;
}

.dark-theme :deep(.el-descriptions__content) {
  color: #ffffff;
}

:deep(.el-switch__label) {
  font-size: 14px;
  transition: color 0.3s ease;
}

.light-theme :deep(.el-switch__label) {
  color: #606266;
}

.dark-theme :deep(.el-switch__label) {
  color: #a0a0a0;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .mysql-metrics {
    padding: 10px;
  }

  .header-content {
    flex-direction: column;
    gap: 16px;
    align-items: flex-start;
  }

  .overview-cards .el-col {
    margin-bottom: 16px;
  }
}

/* 表格样式优化 */
:deep(.el-table) {
  border-radius: 8px;
  overflow: hidden;
  transition: all 0.3s ease;
}

.light-theme :deep(.el-table th) {
  background-color: #fafafa;
  color: #606266;
}

.dark-theme :deep(.el-table th) {
  background-color: #3d3d3d;
  color: #a0a0a0;
}

:deep(.el-table th) {
  font-weight: 600;
}

:deep(.el-table td) {
  padding: 8px 0;
  transition: color 0.3s ease;
}

.light-theme :deep(.el-table td) {
  color: #303133;
}

.dark-theme :deep(.el-table td) {
  color: #ffffff;
}

.light-theme :deep(.el-table--striped .el-table__body tr.el-table__row--striped td) {
  background-color: #fafafa;
}

.dark-theme :deep(.el-table--striped .el-table__body tr.el-table__row--striped td) {
  background-color: #3d3d3d;
}

/* 骨架屏样式 */
.skeleton-card {
  transition: all 0.3s ease;
}

.skeleton-card .card-content {
  display: flex;
  align-items: center;
  gap: 16px;
}

.skeleton-card .metric-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.skeleton-details {
  padding: 20px;
}

.skeleton-details :deep(.el-skeleton__item) {
  background: linear-gradient(90deg, #f2f2f2 25%, #e6e6e6 37%, #f2f2f2 63%);
  background-size: 400% 100%;
  animation: skeleton-loading 1.4s ease infinite;
}

.dark-theme .skeleton-details :deep(.el-skeleton__item) {
  background: linear-gradient(90deg, #3d3d3d 25%, #4d4d4d 37%, #3d3d3d 63%);
  background-size: 400% 100%;
  animation: skeleton-loading 1.4s ease infinite;
}

@keyframes skeleton-loading {
  0% {
    background-position: 100% 50%;
  }
  100% {
    background-position: 0 50%;
  }
}

/* 骨架屏卡片动画 */
.skeleton-card :deep(.el-skeleton__item) {
  background: linear-gradient(90deg, #f2f2f2 25%, #e6e6e6 37%, #f2f2f2 63%);
  background-size: 400% 100%;
  animation: skeleton-loading 1.4s ease infinite;
}

.dark-theme .skeleton-card :deep(.el-skeleton__item) {
  background: linear-gradient(90deg, #3d3d3d 25%, #4d4d4d 37%, #3d3d3d 63%);
  background-size: 400% 100%;
  animation: skeleton-loading 1.4s ease infinite;
}
</style>
