import { request } from '@elasticview/plugin-sdk'

// 通用API响应接口
export interface ApiResponse<T = any> {
  code: number
  msg: string
  data: T
}

// MySQL监控指标响应接口
export interface MySQLMetricsResponse {
  connectionMetrics: {
    activeConnections: number
    maxConnections: number
    totalConnections: number
    threadsConnected: number
    threadsRunning: number
    threadsCreated: number
    abortedConnects: number
  }
  queryMetrics: {
    queriesPerSecond: number
    totalQueries: number
    slowQueries: number
    queriesNoIndex: number
    queryCacheHitRate: number
  }
  innodbMetrics: {
    bufferPoolHitRate: number
    bufferPoolDirtyPages: number
    rowsRead: number
    rowsWritten: number
    rowLockTimeAvg: number
    deadlockCount: number
    redoLogBytes: number
  }
  systemMetrics: {
    cpuUsage: number
    memoryUsage: number
    bufferPoolSize: number
    tempTableMemory: number
    dataFileSize: number
    logFileSize: number
  }
  replicationMetrics: {
    replicationLag: number
    slaveIORunning: boolean
    slaveSQLRunning: boolean
  }
  networkMetrics: {
    bytesReceived: number
    bytesSent: number
  }
}

// MySQL监控指标请求接口
export interface MySQLMetricsRequest {
  dataSourceId: number
}

// 获取MySQL监控指标
export function getMySQLMetrics(dataSourceId: number) {
  return request<ApiResponse<MySQLMetricsResponse>>({
    url: '/api/mysql/metrics',
    method: 'POST',
    data: { dataSourceId }
  })
} 