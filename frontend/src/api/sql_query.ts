import type { QueryRequest, QueryResponse } from '@/types/sql'
import { request, sdk } from '@elasticview/plugin-sdk'

export function executeQuery(data: QueryRequest) {
  return request({
    url: '/api/sql/query',
    method: 'post',
    data: {
      ...data,
      dataSourceId: sdk.GetSelectEsConnID()
    }
  })
}

export function exportData(data: QueryRequest) {
  return request({
    url: '/api/sql/export',
    method: 'post',
    data: {
      ...data,
      dataSourceId: sdk.GetSelectEsConnID()
    },
    responseType: 'blob'
  })
}

export function getTableColumns(database: string, table: string) {
  const dataSourceId = sdk.GetSelectEsConnID()
  console.log('getTableColumns - dataSourceId:', dataSourceId) // 调试日志
  console.log('getTableColumns - database:', database) // 调试日志
  console.log('getTableColumns - table:', table) // 调试日志
  
  // 构建URL参数
  const params = new URLSearchParams({
    database: database,
    table: table,
    dataSourceId: dataSourceId.toString()
  })
  
  console.log('getTableColumns - URL params:', params.toString()) // 调试日志
  
  return request({
    url: `/api/sql/columns?${params.toString()}`,
    method: 'get'
  })
}

export function getDatabases() {
  return request({
    url: '/api/sql/databases',
    method: 'post',
    data: {
      dataSourceId: sdk.GetSelectEsConnID()
    }
  })
}

export function getTables(database: string) {
  return request({
    url: '/api/sql/tables',
    method: 'post',
    data: {
      databaseName: database,
      dataSourceId: sdk.GetSelectEsConnID()
    }
  })
}

export function executeUpdate(data: { database: string; table: string; sql: string; params: any[] }) {
  return request({
    url: '/api/sql/update',
    method: 'post',
    data: {
      ...data,
      dataSourceId: sdk.GetSelectEsConnID()
    }
  })
}

export function previewSql(data: QueryRequest) {
  return request({
    url: '/api/sql/preview',
    method: 'post',
    data: {
      ...data,
      dataSourceId: sdk.GetSelectEsConnID()
    }
  })
}

export function previewUpdateSql(data: { database: string; table: string; column: string; newValue: any; id: any }) {
  return request({
    url: '/api/sql/preview-update',
    method: 'post',
    data: {
      ...data,
      dataSourceId: sdk.GetSelectEsConnID()
    }
  })
} 