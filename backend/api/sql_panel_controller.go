package api

import (
	"context"
	"errors"
	"ev-plugin/backend/dto"
	"ev-plugin/backend/vo"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"ev-plugin/backend/my_error"
	"ev-plugin/backend/response"

	"github.com/1340691923/eve-plugin-sdk-go/ev_api"
	"github.com/1340691923/eve-plugin-sdk-go/util"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
)

// SqlPanelController SQL面板控制器
type SqlPanelController struct {
	*BaseController
}

// NewSqlPanelController 创建一个新的SQL面板控制器
func NewSqlPanelController(base *BaseController) *SqlPanelController {
	return &SqlPanelController{
		BaseController: base,
	}
}

// GetDatabases 获取数据库列表
func (c *SqlPanelController) GetDatabases(ctx *gin.Context) {
	var req dto.GetDatabasesReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Error(ctx, err)
		return
	}

	api := ev_api.NewEvWrapApi(req.DataSourceId, util.GetEvUserID(ctx))

	// 查询所有数据库
	_, result, err := api.MysqlSelectSql(ctx, "information_schema",
		"SELECT SCHEMA_NAME as database_name FROM SCHEMATA WHERE SCHEMA_NAME NOT IN ('information_schema', 'mysql', 'performance_schema', 'sys') ORDER BY SCHEMA_NAME")

	if err != nil {
		c.Error(ctx, err)
		return
	}

	var databases []vo.Database
	for _, row := range result {
		if len(row) > 0 {
			databases = append(databases, vo.Database{
				Name: cast.ToString(row["database_name"]),
			})
		}
	}

	c.Success(ctx, "获取数据库列表成功", databases)
}

// GetTables 获取表列表
func (c *SqlPanelController) GetTables(ctx *gin.Context) {
	var req dto.GetTablesReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Error(ctx, err)
		return
	}

	api := ev_api.NewEvWrapApi(req.DataSourceId, util.GetEvUserID(ctx))

	// 查询指定数据库的所有表
	_, result, err := api.MysqlSelectSql(ctx, "information_schema",
		"SELECT TABLE_NAME as table_name, TABLE_COMMENT as table_comment FROM TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME", req.DatabaseName)

	if err != nil {
		c.Error(ctx, err)
		return
	}

	var tables []vo.Table
	for _, row := range result {
		if len(row) >= 2 {
			tables = append(tables, vo.Table{
				Name:    cast.ToString(row["table_name"]),
				Comment: cast.ToString(row["table_comment"]),
			})
		}
	}

	c.Success(ctx, "获取表列表成功", tables)
}

// GetColumns 获取表的列信息
func (c *SqlPanelController) GetColumns(ctx *gin.Context) {
	var req struct {
		DataSourceId int    `json:"dataSourceId" binding:"required"`
		DatabaseName string `json:"databaseName" binding:"required"`
		TableName    string `json:"tableName" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Error(ctx, err)
		return
	}

	// 获取数据源
	api := ev_api.NewEvWrapApi(req.DataSourceId, util.GetEvUserID(ctx))
	if api == nil {
		c.Error(ctx, errors.New("数据源不存在"))
		return
	}

	// 构建查询SQL
	sql := `SELECT 
		COLUMN_NAME as name,
		COLUMN_TYPE as dataType,
		IS_NULLABLE as isNullable,
		COLUMN_KEY as 'key',
		COLUMN_DEFAULT as defaultValue,
		COLUMN_COMMENT as comment
	FROM INFORMATION_SCHEMA.COLUMNS 
	WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?
	ORDER BY ORDINAL_POSITION`

	// 执行查询
	_, result, err := api.MysqlSelectSql(ctx, "information_schema", sql, req.DatabaseName, req.TableName)
	if err != nil {
		c.Error(ctx, err)
		return
	}

	c.Success(ctx, "获取表结构成功", result)
}

// GetIndexes 获取表的索引信息
func (c *SqlPanelController) GetIndexes(ctx *gin.Context) {
	var req struct {
		DataSourceId int    `json:"dataSourceId" binding:"required"`
		DatabaseName string `json:"databaseName" binding:"required"`
		TableName    string `json:"tableName" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Error(ctx, err)
		return
	}

	// 获取数据源
	api := ev_api.NewEvWrapApi(req.DataSourceId, util.GetEvUserID(ctx))
	if api == nil {
		c.Error(ctx, errors.New("数据源不存在"))
		return
	}

	// 构建查询SQL - 获取索引信息
	sql := `SELECT 
		INDEX_NAME as name,
		COLUMN_NAME as columnName,
		NON_UNIQUE as nonUnique,
		SEQ_IN_INDEX as seqInIndex,
		COLLATION as collation,
		CARDINALITY as cardinality,
		SUB_PART as subPart,
		PACKED as packed,
		NULLABLE as nullable,
		INDEX_TYPE as indexType,
		COMMENT as comment
	FROM INFORMATION_SCHEMA.STATISTICS 
	WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?
	ORDER BY INDEX_NAME, SEQ_IN_INDEX`

	// 执行查询
	_, result, err := api.MysqlSelectSql(ctx, "information_schema", sql, req.DatabaseName, req.TableName)
	if err != nil {
		c.Error(ctx, err)
		return
	}

	// 处理索引数据，将多行数据合并为索引对象
	indexMap := make(map[string]map[string]interface{})
	for _, row := range result {
		indexName := cast.ToString(row["name"])
		columnName := cast.ToString(row["columnName"])

		if indexMap[indexName] == nil {
			indexMap[indexName] = map[string]interface{}{
				"name":      indexName,
				"columns":   []string{},
				"nonUnique": cast.ToInt(row["nonUnique"]) == 1,
				"indexType": cast.ToString(row["indexType"]),
				"comment":   cast.ToString(row["comment"]),
			}
		}

		// 添加列名到索引
		columns := indexMap[indexName]["columns"].([]string)
		columns = append(columns, columnName)
		indexMap[indexName]["columns"] = columns
	}

	// 转换为数组
	var indexes []map[string]interface{}
	for _, index := range indexMap {
		indexes = append(indexes, index)
	}

	c.Success(ctx, "获取索引信息成功", indexes)
}

// ExecuteSql 执行SQL
func (c *SqlPanelController) ExecuteSql(ctx *gin.Context) {
	var req dto.ExecuteSqlReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Error(ctx, err)
		return
	}

	// 创建一个带超时的上下文
	timeoutCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	api := ev_api.NewEvWrapApi(req.DataSourceId, util.GetEvUserID(ctx))

	// 判断SQL类型
	sqlType := c.getSqlType(req.Sql)

	if sqlType == "SELECT" {
		// 查询操作
		columns, data, err := api.MysqlSelectSql(timeoutCtx, req.DatabaseName, req.Sql, req.Params...)
		if err != nil {
			if err == context.DeadlineExceeded {
				c.Error(ctx, errors.New("SQL执行超时（超过30秒）"))
				return
			}
			c.Error(ctx, err)
			return
		}

		// 将结果转换为二维数组
		var rows [][]interface{}
		for _, row := range data {
			var rowData []interface{}
			for _, col := range columns {
				rowData = append(rowData, cast.ToString(row[col]))
			}
			rows = append(rows, rowData)
		}

		c.Success(ctx, "查询执行成功", vo.QueryResult{
			Columns: columns,
			Data:    rows,
			Count:   len(rows),
		})
	} else {
		// 执行更新
		// 对于CREATE DATABASE语句，使用mysql数据库作为默认数据库
		databaseName := req.DatabaseName
		if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(req.Sql)), "CREATE DATABASE") {
			databaseName = "mysql"
		}

		rowsAffected, err := api.MysqlExecSql(timeoutCtx, databaseName, req.Sql, req.Params...)
		if err != nil {
			if err == context.DeadlineExceeded {
				c.Error(ctx, errors.New("SQL执行超时（超过30秒）"))
				return
			}
			c.Error(ctx, err)
			return
		}

		c.Success(ctx, "执行成功", vo.ExecuteResult{
			RowsAffected: rowsAffected,
		})
	}
}

// getSqlType 获取SQL类型
func (c *SqlPanelController) getSqlType(sql string) string {
	sql = strings.TrimSpace(sql)
	upperSQL := strings.ToUpper(sql)

	// 查询类SQL关键字
	queryKeywords := []string{
		"SELECT",
		"SHOW",
		"DESCRIBE",
		"DESC",
		"EXPLAIN",
	}

	// 检查是否是SHOW CREATE TABLE语句
	if strings.HasPrefix(upperSQL, "SHOW CREATE TABLE") {
		return "SELECT"
	}

	// 检查其他查询关键字
	for _, keyword := range queryKeywords {
		if strings.HasPrefix(upperSQL, keyword) {
			return "SELECT"
		}
	}

	return "OTHER"
}

// ExportTableStructure 导出表结构
func (c *SqlPanelController) ExportTableStructure(ctx *gin.Context) {
	queryParams := ctx.Request.URL.Query()
	database := queryParams.Get("database")
	table := queryParams.Get("table")
	dsId := cast.ToInt(queryParams.Get("ds_id"))

	if database == "" || table == "" {
		c.Error(ctx, my_error.NewError("数据库名和表名不能为空", response.ERROR))
		return
	}

	// 使用SDK执行SQL
	sql := fmt.Sprintf("SHOW CREATE TABLE `%s`.`%s`", database, table)
	api := ev_api.NewEvWrapApi(dsId, util.GetEvUserID(ctx))
	_, result, err := api.MysqlSelectSql(ctx.Request.Context(), database, sql)
	if err != nil {
		c.Error(ctx, err)
		return
	}

	if len(result) == 0 {
		c.Error(ctx, my_error.NewError("获取表结构失败", response.ERROR))
		return
	}

	// 从结果中获取建表语句
	createTable := result[0]["Create Table"].(string)

	// 设置响应头
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s_structure.sql", table))
	ctx.Header("Content-Type", "application/sql")

	// 写入SQL文件内容
	ctx.String(http.StatusOK, "-- %s 表结构\n-- 创建时间：%s\n\n%s;\n",
		table,
		time.Now().Format("2006-01-02 15:04:05"),
		createTable)
}

// ExportTableData 导出表数据
func (c *SqlPanelController) ExportTableData(ctx *gin.Context) {
	queryParams := ctx.Request.URL.Query()
	log.Println("ExportTableData - queryParams:", queryParams)
	database := queryParams.Get("database")
	table := queryParams.Get("table")
	dsId := cast.ToInt(queryParams.Get("ds_id"))

	log.Printf("ExportTableData - database: %s, table: %s, dsId: %d", database, table, dsId)

	if database == "" || table == "" {
		log.Println("ExportTableData - 数据库名或表名为空")
		c.Error(ctx, my_error.NewError("数据库名和表名不能为空", response.ERROR))
		return
	}

	api := ev_api.NewEvWrapApi(dsId, util.GetEvUserID(ctx))
	if api == nil {
		log.Println("ExportTableData - 创建API实例失败")
		c.Error(ctx, my_error.NewError("创建API实例失败", response.ERROR))
		return
	}

	// 查询所有数据
	dataSQL := fmt.Sprintf("SELECT * FROM `%s`.`%s`", database, table)
	log.Printf("ExportTableData - 执行SQL: %s", dataSQL)

	columnNames, dataResult, err := api.MysqlSelectSql(ctx.Request.Context(), database, dataSQL)
	if err != nil {
		log.Printf("ExportTableData - 查询数据失败: %v", err)
		c.Error(ctx, err)
		return
	}

	log.Printf("ExportTableData - 查询成功，列数: %d, 数据行数: %d", len(columnNames), len(dataResult))

	// 如果数据量太大，给出警告
	if len(dataResult) > 10000 {
		log.Printf("ExportTableData - 警告：数据量较大 (%d 行)，可能需要较长时间", len(dataResult))
	}

	// 设置响应头
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s_data.sql", table))
	ctx.Header("Content-Type", "application/sql")
	ctx.Header("Access-Control-Allow-Origin", "*")
	ctx.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	ctx.Header("Access-Control-Allow-Headers", "Content-Type")

	log.Printf("ExportTableData - 设置响应头完成，开始写入数据")

	// 写入文件头
	ctx.String(http.StatusOK, "-- %s 表数据导出\n-- 创建时间：%s\n\n",
		table,
		time.Now().Format("2006-01-02 15:04:05"))

	log.Printf("ExportTableData - 文件头写入完成")

	// 写入INSERT语句
	batchSize := 100
	totalBatches := (len(dataResult) + batchSize - 1) / batchSize
	log.Printf("ExportTableData - 开始写入数据，总批次数: %d", totalBatches)

	for i := 0; i < len(dataResult); i += batchSize {
		end := i + batchSize
		if end > len(dataResult) {
			end = len(dataResult)
		}

		batchNum := (i / batchSize) + 1
		log.Printf("ExportTableData - 处理第 %d/%d 批，数据范围: %d-%d", batchNum, totalBatches, i, end-1)

		// 处理列名，确保正确格式
		formattedColumnNames := make([]string, len(columnNames))
		for k, colName := range columnNames {
			// 去掉列名的反引号并重新添加
			cleanColName := strings.Trim(colName, "`")
			formattedColumnNames[k] = fmt.Sprintf("`%s`", cleanColName)
		}

		// 写入INSERT语句头部
		insertHeader := fmt.Sprintf("INSERT INTO `%s` (%s) VALUES\n",
			table,
			strings.Join(formattedColumnNames, ", "))
		ctx.Writer.WriteString(insertHeader)

		// 写入数据
		for j, row := range dataResult[i:end] {
			if j > 0 {
				ctx.Writer.WriteString(",\n")
			}

			valueStrings := make([]string, len(columnNames))
			for k, colName := range columnNames {
				// 去掉列名的反引号
				cleanColName := strings.Trim(colName, "`")
				val := row[cleanColName]
				if val == nil {
					valueStrings[k] = "NULL"
				} else {
					switch v := val.(type) {
					case string:
						valueStrings[k] = fmt.Sprintf("'%s'", strings.ReplaceAll(v, "'", "\\'"))
					case time.Time:
						valueStrings[k] = fmt.Sprintf("'%s'", v.Format("2006-01-02 15:04:05"))
					default:
						valueStrings[k] = fmt.Sprintf("'%v'", v)
					}
				}
			}

			ctx.Writer.WriteString(fmt.Sprintf("(%s)", strings.Join(valueStrings, ", ")))
		}

		// 写入分号结束当前批次
		ctx.Writer.WriteString(";\n\n")
		log.Printf("ExportTableData - 第 %d 批数据写入完成", batchNum)
	}

	log.Printf("ExportTableData - 所有数据写入完成")
}

// ExportTableDataCSV 导出表数据为CSV格式
func (c *SqlPanelController) ExportTableDataCSV(ctx *gin.Context) {
	queryParams := ctx.Request.URL.Query()
	log.Println("queryParams", queryParams)
	database := queryParams.Get("database")
	table := queryParams.Get("table")
	dsId := cast.ToInt(queryParams.Get("ds_id"))
	if database == "" || table == "" {
		c.Error(ctx, my_error.NewError("数据库名和表名不能为空", response.ERROR))
		return
	}

	api := ev_api.NewEvWrapApi(dsId, util.GetEvUserID(ctx))

	// 查询所有数据
	dataSQL := fmt.Sprintf("SELECT * FROM `%s`.`%s`", database, table)
	columnNames, dataResult, err := api.MysqlSelectSql(ctx.Request.Context(), database, dataSQL)
	if err != nil {
		c.Error(ctx, err)
		return
	}

	// 设置响应头
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s.csv", table))
	ctx.Header("Content-Type", "text/csv")

	// 写入CSV头部（列名）
	ctx.Writer.WriteString(strings.Join(columnNames, ",") + "\n")

	// 写入数据行
	for _, row := range dataResult {
		values := make([]string, len(columnNames))
		for i, colName := range columnNames {
			val := row[colName]
			if val == nil {
				values[i] = ""
			} else {
				// 处理特殊字符
				switch v := val.(type) {
				case string:
					// 如果字符串包含逗号、引号或换行符，需要用引号包裹并处理引号
					if strings.ContainsAny(v, ",\"\n") {
						values[i] = fmt.Sprintf("\"%s\"", strings.ReplaceAll(v, "\"", "\"\""))
					} else {
						values[i] = v
					}
				case time.Time:
					values[i] = v.Format("2006-01-02 15:04:05")
				default:
					values[i] = fmt.Sprintf("%v", v)
				}
			}
		}
		ctx.Writer.WriteString(strings.Join(values, ",") + "\n")
	}
}

// ExportDatabaseStructure 导出整个数据库的表结构
func (c *SqlPanelController) ExportDatabaseStructure(ctx *gin.Context) {
	queryParams := ctx.Request.URL.Query()
	database := queryParams.Get("database")
	dsId := cast.ToInt(queryParams.Get("ds_id"))

	if database == "" {
		c.Error(ctx, my_error.NewError("数据库名不能为空", response.ERROR))
		return
	}

	api := ev_api.NewEvWrapApi(dsId, util.GetEvUserID(ctx))

	// 获取所有表名
	tablesSQL := fmt.Sprintf("SHOW TABLES FROM `%s`", database)
	_, tables, err := api.MysqlSelectSql(ctx.Request.Context(), database, tablesSQL)
	if err != nil {
		c.Error(ctx, err)
		return
	}

	// 设置响应头
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s_database_structure.sql", database))
	ctx.Header("Content-Type", "application/sql")

	// 写入文件头
	ctx.Writer.WriteString(fmt.Sprintf("-- %s 数据库表结构\n", database))
	ctx.Writer.WriteString(fmt.Sprintf("-- 导出时间：%s\n\n", time.Now().Format("2006-01-02 15:04:05")))

	// 遍历所有表，获取并写入建表语句
	for _, table := range tables {
		// 获取表名
		var tableName string
		for _, v := range table {
			tableName = fmt.Sprintf("%v", v)
			break
		}

		// 获取建表语句
		createTableSQL := fmt.Sprintf("SHOW CREATE TABLE `%s`.`%s`", database, tableName)
		_, result, err := api.MysqlSelectSql(ctx.Request.Context(), database, createTableSQL)
		if err != nil {
			c.Error(ctx, err)
			return
		}

		if len(result) > 0 {
			// 写入表结构
			ctx.Writer.WriteString(fmt.Sprintf("\n-- %s 表结构\n", tableName))
			createTable := result[0]["Create Table"].(string)
			ctx.Writer.WriteString(createTable + ";\n\n")
		}
	}
}

// DeleteTable 删除表
func (c *SqlPanelController) DeleteTable(ctx *gin.Context) {
	var req struct {
		DataSourceId int    `json:"dataSourceId" binding:"required"`
		Database     string `json:"database" binding:"required"`
		Table        string `json:"table" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Error(ctx, err)
		return
	}

	api := ev_api.NewEvWrapApi(req.DataSourceId, util.GetEvUserID(ctx))
	if api == nil {
		c.Error(ctx, my_error.NewError("数据源不存在", response.ERROR))
		return
	}

	// 执行删除表操作
	sql := fmt.Sprintf("DROP TABLE `%s`.`%s`", req.Database, req.Table)
	_, err := api.MysqlExecSql(ctx.Request.Context(), req.Database, sql)
	if err != nil {
		c.Error(ctx, err)
		return
	}

	c.Success(ctx, "表删除成功", nil)
}

// TruncateTable 清空表
func (c *SqlPanelController) TruncateTable(ctx *gin.Context) {
	var req struct {
		DataSourceId int    `json:"dataSourceId" binding:"required"`
		Database     string `json:"database" binding:"required"`
		Table        string `json:"table" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Error(ctx, err)
		return
	}

	api := ev_api.NewEvWrapApi(req.DataSourceId, util.GetEvUserID(ctx))
	if api == nil {
		c.Error(ctx, my_error.NewError("数据源不存在", response.ERROR))
		return
	}

	// 执行清空表操作
	sql := fmt.Sprintf("TRUNCATE TABLE `%s`.`%s`", req.Database, req.Table)
	_, err := api.MysqlExecSql(ctx.Request.Context(), req.Database, sql)
	if err != nil {
		c.Error(ctx, err)
		return
	}

	c.Success(ctx, "表清空成功", nil)
}

// CopyTableStructure 复制表结构
func (c *SqlPanelController) CopyTableStructure(ctx *gin.Context) {
	var req struct {
		DataSourceId int    `json:"dataSourceId" binding:"required"`
		Database     string `json:"database" binding:"required"`
		Table        string `json:"table" binding:"required"`
		NewTable     string `json:"newTable" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Error(ctx, err)
		return
	}

	api := ev_api.NewEvWrapApi(req.DataSourceId, util.GetEvUserID(ctx))
	if api == nil {
		c.Error(ctx, my_error.NewError("数据源不存在", response.ERROR))
		return
	}

	// 复制表结构
	sql := fmt.Sprintf("CREATE TABLE `%s`.`%s` LIKE `%s`.`%s`",
		req.Database, req.NewTable, req.Database, req.Table)
	_, err := api.MysqlExecSql(ctx.Request.Context(), req.Database, sql)
	if err != nil {
		c.Error(ctx, err)
		return
	}

	c.Success(ctx, "表结构复制成功", nil)
}

// CopyTableStructureAndData 复制表结构与数据
func (c *SqlPanelController) CopyTableStructureAndData(ctx *gin.Context) {
	var req struct {
		DataSourceId int    `json:"dataSourceId" binding:"required"`
		Database     string `json:"database" binding:"required"`
		Table        string `json:"table" binding:"required"`
		NewTable     string `json:"newTable" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Error(ctx, err)
		return
	}

	api := ev_api.NewEvWrapApi(req.DataSourceId, util.GetEvUserID(ctx))
	if api == nil {
		c.Error(ctx, my_error.NewError("数据源不存在", response.ERROR))
		return
	}

	// 复制表结构和数据
	sql := fmt.Sprintf("CREATE TABLE `%s`.`%s` AS SELECT * FROM `%s`.`%s`",
		req.Database, req.NewTable, req.Database, req.Table)
	_, err := api.MysqlExecSql(ctx.Request.Context(), req.Database, sql)
	if err != nil {
		c.Error(ctx, err)
		return
	}

	c.Success(ctx, "表结构与数据复制成功", nil)
}

// GetTableInfo 获取表信息（建表语句）
func (c *SqlPanelController) GetTableInfo(ctx *gin.Context) {
	var req struct {
		DataSourceId int    `json:"dataSourceId" binding:"required"`
		Database     string `json:"database" binding:"required"`
		Table        string `json:"table" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		c.Error(ctx, err)
		return
	}

	api := ev_api.NewEvWrapApi(req.DataSourceId, util.GetEvUserID(ctx))
	if api == nil {
		c.Error(ctx, my_error.NewError("数据源不存在", response.ERROR))
		return
	}

	// 获取建表语句
	sql := fmt.Sprintf("SHOW CREATE TABLE `%s`.`%s`", req.Database, req.Table)
	_, result, err := api.MysqlSelectSql(ctx.Request.Context(), req.Database, sql)
	if err != nil {
		c.Error(ctx, err)
		return
	}

	if len(result) == 0 {
		c.Error(ctx, my_error.NewError("获取表信息失败", response.ERROR))
		return
	}

	// 从结果中获取建表语句
	createTable := result[0]["Create Table"].(string)

	c.Success(ctx, "获取表信息成功", map[string]interface{}{
		"createTable": createTable,
		"table":       req.Table,
		"database":    req.Database,
	})
}
