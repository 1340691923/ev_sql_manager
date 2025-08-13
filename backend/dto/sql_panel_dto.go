package dto

// GetDatabasesReq 获取数据库列表请求
type GetDatabasesReq struct {
	DataSourceId int `json:"dataSourceId" binding:"required"`
}

// GetTablesReq 获取表列表请求
type GetTablesReq struct {
	DataSourceId int    `json:"dataSourceId" binding:"required"`
	DatabaseName string `json:"databaseName" binding:"required"`
}

// GetColumnsReq 获取字段列表请求
type GetColumnsReq struct {
	DataSourceId int    `json:"dataSourceId" binding:"required"`
	DatabaseName string `json:"databaseName" binding:"required"`
	TableName    string `json:"tableName" binding:"required"`
}

// ExecuteSqlReq 执行SQL请求
type ExecuteSqlReq struct {
	DataSourceId int           `json:"dataSourceId" binding:"required"`
	DatabaseName string        `json:"databaseName" binding:"required"`
	Sql          string        `json:"sql" binding:"required"`
	Params       []interface{} `json:"params"`
}
