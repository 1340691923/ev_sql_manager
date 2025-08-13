import { request } from '@elasticview/plugin-sdk'

// 数据库信息
export interface Database {
  name: string
}

// 表信息
export interface Table {
  name: string
  comment: string
}

// 字段信息
export interface Column {
  name: string
  dataType: string
  isNullable: string
  key: string
  defaultValue: string
  comment: string
}

// 查询结果
export interface QueryResult {
  columns: string[]
  data: any[][]
  count: number
}

// 执行结果
export interface ExecuteResult {
  rowsAffected: number
}

// 获取数据库列表
export function getDatabases(dataSourceId: number) {
  return request<Database[]>({
    url: '/api/sql/databases',
    method: 'POST',
    data: { dataSourceId }
  })
}

// 获取表列表
export function getTables(dataSourceId: number, databaseName: string) {
  return request<Table[]>({
    url: '/api/sql/tables',
    method: 'POST',
    data: { dataSourceId, databaseName }
  })
}

// 获取表的列信息
export function getColumns(dataSourceId: number, databaseName: string, tableName: string) {
  return request<Column[]>({
    url: '/api/sql/columns',
    method: 'POST',
    data: { dataSourceId, databaseName, tableName }
  })
}

// 获取表的索引信息
export function getIndexes(dataSourceId: number, databaseName: string, tableName: string) {
  return request<any[]>({
    url: '/api/sql/indexes',
    method: 'POST',
    data: { dataSourceId, databaseName, tableName }
  })
}

// 执行SQL
export function executeSql(dataSourceId: number, databaseName: string, sql: string, params: any[] = []) {
  return request<QueryResult | ExecuteResult>({
    url: '/api/sql/execute',
    method: 'POST',
    data: { dataSourceId, databaseName, sql, params }
  })
}

// 导出表结构
export function exportTableStructure(dataSourceId: number, database: string, table: string) {
  return request({
    url: `/api/sql/export/structure?database=${database}&table=${table}&ds_id=${dataSourceId}`,
    method: 'get',
    responseType: 'blob',
  })
}

// 导出表数据
export function exportTableData(dataSourceId: number, database: string, table: string) {
  return request({
    url: `/api/sql/export/data?database=${database}&table=${table}&ds_id=${dataSourceId}`,
    method: 'get',
    responseType: 'blob',
  })
}

// 导出表数据为CSV格式
export function exportTableDataCSV(dataSourceId: number, database: string, table: string) {
  return request({
    url: `/api/sql/export/csv?database=${database}&table=${table}&ds_id=${dataSourceId}`,
    method: 'get',
    responseType: 'blob',
  })
}

// 导出数据库表结构
export function exportDatabaseStructure(dataSourceId: number, database: string) {
    return request({
        url: `/api/sql/export/database/structure?database=${database}&ds_id=${dataSourceId}`,
        method: 'get',
        responseType: 'blob',
    })
}

// 删除表
export function deleteTable(dataSourceId: number, database: string, table: string) {
  return request({
    url: '/api/sql/delete-table',
    method: 'POST',
    data: { dataSourceId, database, table }
  })
}

// 清空表
export function truncateTable(dataSourceId: number, database: string, table: string) {
  return request({
    url: '/api/sql/truncate-table',
    method: 'POST',
    data: { dataSourceId, database, table }
  })
}

// 复制表结构
export function copyTableStructure(dataSourceId: number, database: string, table: string, newTable: string) {
  return request({
    url: '/api/sql/copy-table-structure',
    method: 'POST',
    data: { dataSourceId, database, table, newTable }
  })
}

// 复制表结构与数据
export function copyTableStructureAndData(dataSourceId: number, database: string, table: string, newTable: string) {
  return request({
    url: '/api/sql/copy-table-structure-and-data',
    method: 'POST',
    data: { dataSourceId, database, table, newTable }
  })
}

// 获取表信息（建表语句）
export function getTableInfo(dataSourceId: number, database: string, table: string) {
  return request({
    url: '/api/sql/table-info',
    method: 'POST',
    data: { dataSourceId, database, table }
  })
}
