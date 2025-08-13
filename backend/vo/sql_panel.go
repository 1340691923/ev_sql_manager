package vo

// Database 数据库信息
type Database struct {
	Name string `json:"name"`
}

// Table 表信息
type Table struct {
	Name    string `json:"name"`
	Comment string `json:"comment"`
}

// Column 字段信息
type Column struct {
	Name         string `json:"name"`
	DataType     string `json:"dataType"`
	IsNullable   string `json:"isNullable"`
	DefaultValue string `json:"defaultValue"`
	Comment      string `json:"comment"`
}

// QueryResult 查询结果
type QueryResult struct {
	Columns []string        `json:"columns"`
	Data    [][]interface{} `json:"data"`
	Count   int             `json:"count"`
}

// ExecuteResult 执行结果
type ExecuteResult struct {
	RowsAffected int64 `json:"rowsAffected"`
}
