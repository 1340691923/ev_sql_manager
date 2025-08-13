// SQL相关类型定义
export interface Column {
  name: string
  type: string
  fullType?: string
  comment?: string
  isNullable?: string
  defaultValue?: string
  columnKey?: string
  extra?: string
}

export interface Filter {
  filterType: 'SIMPLE' | 'COMPOUND'
  columnName?: string
  comparator?: string
  ftv?: any
  relation?: string
  filts?: Filter[]
}

export interface AnalysisFilter {
  relation: string
  filts: Filter[]
}

export interface SortCondition {
  column: string
  order: 'asc' | 'desc'
}

export interface QueryRequest {
  database: string
  table: string
  dataSourceId?: number
  filter: AnalysisFilter
  sorts?: SortCondition[]
  page?: number
  pageSize?: number
}

export interface QueryResponse {
  total: number
  data: any[]
  columns: Column[]
} 